// Copyright 2026 The MathWorks, Inc.

package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/adaptors/matlabmanager/matlabsessionclient/connectionclient"
	"github.com/matlab/matlab-mcp-server/tests/testutils/mockmatlab/mockruntime"
)

const captureEvalFunction = "matlab_mcp.mcpEval"

type capturedOutputEntry struct {
	Type    string                `json:"type"`
	Content capturedOutputContent `json:"content"`
}

type capturedOutputContent struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

func startConnectorServer(ctx context.Context, sessionDir, basePath, apiKey string, tlsCfg *tls.Config, recorder *mockruntime.EventRecorder) error {
	ctx, cancelExit := context.WithCancel(ctx)
	defer cancelExit()

	mux := http.NewServeMux()
	routePrefix := strings.TrimSuffix(basePath, "/")
	userpathDir := filepath.Join(sessionDir, "userpath")
	mux.HandleFunc(routePrefix+"/messageservice/json/secure", makeHandler(apiKey, handleEval(cancelExit, recorder, userpathDir)))
	mux.HandleFunc(routePrefix+"/messageservice/json/state", makeHandler(apiKey, handleState))

	listener, err := tls.Listen("tcp", "127.0.0.1:0", tlsCfg)
	if err != nil {
		return fmt.Errorf("failed to start TLS listener: %w", err)
	}

	_, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		closeListenerWithLog(listener)
		return fmt.Errorf("failed to parse listener address: %w", err)
	}

	portFile := filepath.Join(sessionDir, "connector.securePort")
	if err := os.WriteFile(portFile, []byte(port), 0o600); err != nil { //nolint:gosec // path is built from the mock session directory
		closeListenerWithLog(listener)
		return fmt.Errorf("failed to write port file: %w", err)
	}

	server := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			log.Printf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	return server.Shutdown(context.Background())
}

func makeHandler(apiKey string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "unsupported content type", http.StatusUnsupportedMediaType)
			return
		}
		if r.Header.Get("mwapikey") != apiKey {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func handleEval(cancelExit context.CancelFunc, recorder *mockruntime.EventRecorder, userpathDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "failed to read body", http.StatusInternalServerError)
			return
		}

		var request connectionclient.ConnectorPayload
		if err := json.Unmarshal(body, &request); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		var response connectionclient.ConnectorPayload

		if len(request.Messages.Eval) > 0 {
			code := request.Messages.Eval[0].Code
			recorder.RecordEval(code)
			response = connectionclient.ConnectorPayload{
				Messages: connectionclient.ConnectorMessage{
					EvalResponse: []connectionclient.EvalResponseMessage{
						{
							IsError:     false,
							ResponseStr: code,
						},
					},
				},
			}
			if mockruntime.ShouldExitFromEvalCode(code) {
				recorder.RecordExitRequested()
				defer cancelExit()
			}
		}

		if len(request.Messages.FEval) > 0 {
			feval := request.Messages.FEval[0]
			evaluatedCode := ""
			if feval.Function == captureEvalFunction && len(feval.Arguments) == 1 {
				evaluatedCode = feval.Arguments[0]
			}
			recorder.RecordFeval(feval.Function, evaluatedCode)
			response = connectionclient.ConnectorPayload{
				Messages: connectionclient.ConnectorMessage{
					FevalResponse: []connectionclient.FevalResponseMessage{
						{
							IsError:       false,
							MessageFaults: nil,
							Results:       fevalResults(userpathDir, feval.Function, feval.Arguments),
						},
					},
				},
			}
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.Printf("failed to encode response: %v", err)
		}
	}
}

func fevalResults(userpathDir, function string, arguments []string) []interface{} {
	switch function {
	case "ispc":
		return []interface{}{runtime.GOOS == "windows"}
	case "isfile", "isfolder":
		if len(arguments) == 1 {
			info, err := os.Stat(arguments[0])
			if err == nil {
				return []interface{}{info.IsDir() == (function == "isfolder")}
			}
		}
		return []interface{}{false}
	case "userpath":
		return []interface{}{userpathDir}
	case "mkdir":
		return []interface{}{len(arguments) == 1 && os.MkdirAll(arguments[0], 0o750) == nil}
	case captureEvalFunction:
		if len(arguments) != 1 {
			return []interface{}{""}
		}
		capturedOutput, err := json.Marshal([]capturedOutputEntry{
			{
				Type: "stream",
				Content: capturedOutputContent{
					Name: "stdout",
					Text: arguments[0],
				},
			},
		})
		if err != nil {
			log.Printf("failed to encode captured output: %v", err)
			return []interface{}{""}
		}
		return []interface{}{string(capturedOutput)}
	default:
		// The userpath installer replies with the folder it installed into, its first argument.
		if strings.HasPrefix(function, "installMCPFunctions_") && len(arguments) > 0 {
			return []interface{}{arguments[0]}
		}
		return []interface{}{function}
	}
}

func closeListenerWithLog(listener net.Listener) {
	if err := listener.Close(); err != nil {
		log.Printf("failed to close listener: %v", err)
	}
}

func handleState(w http.ResponseWriter, _ *http.Request) {
	response := connectionclient.ConnectorPayload{
		Messages: connectionclient.ConnectorMessage{
			PingResponse: []connectionclient.PingResponseMessage{
				{
					MessageFaults: nil,
				},
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("failed to encode response: %v", err)
	}
}
