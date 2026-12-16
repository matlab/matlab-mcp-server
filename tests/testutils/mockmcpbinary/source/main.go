// Copyright 2026 The MathWorks, Inc.

package main

import (
	"encoding/json"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type Invocation struct {
	Args        []string `json:"args"`
	Env         []string `json:"env"`
	ContextTags string   `json:"contextTags"`
	Signal      string   `json:"signal,omitempty"`
}

func main() {
	outputFile := os.Getenv("MOCK_MCPBINARY_OUTPUT_FILE")
	if outputFile == "" {
		return
	}

	// Subscribe before recording the start, because a test sends the signal as
	// soon as it sees the start recorded.
	var signals chan os.Signal
	if os.Getenv("MOCK_MCPBINARY_WAIT_FOR_SIGNAL") != "" {
		signals = make(chan os.Signal, 1)
		signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	}

	if err := record(outputFile, ""); err != nil {
		os.Exit(1)
	}

	if os.Getenv("MOCK_MCPBINARY_ECHO_STDIN") != "" {
		if _, err := io.Copy(os.Stdout, os.Stdin); err != nil {
			os.Exit(1)
		}
		return
	}

	if signals != nil {
		sig := <-signals
		if err := record(outputFile, sig.String()); err != nil {
			os.Exit(1)
		}
		signal.Reset(sig)
		self, err := os.FindProcess(os.Getpid())
		if err != nil {
			os.Exit(1)
		}
		if err := self.Signal(sig); err != nil {
			os.Exit(1)
		}
		// Reached only if the re-raised signal did not end the process.
		time.Sleep(5 * time.Second)
		os.Exit(1)
	}

	if exitCode := os.Getenv("MOCK_MCPBINARY_EXIT_CODE"); exitCode != "" {
		code, err := strconv.Atoi(exitCode)
		if err != nil {
			os.Exit(1)
		}
		os.Exit(code)
	}
}

func record(outputFile string, receivedSignal string) error {
	var env []string
	for _, e := range os.Environ() {
		if strings.HasPrefix(e, "__MATLAB_MCP_SERVER_MCPB_") {
			env = append(env, e)
		}
	}

	inv := Invocation{
		Args:        os.Args[1:],
		Env:         env,
		ContextTags: os.Getenv("MW_CONTEXT_TAGS"),
		Signal:      receivedSignal,
	}

	data, err := json.Marshal(inv)
	if err != nil {
		return err
	}
	data = append(data, '\n')

	f, err := os.OpenFile(outputFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	_, err = f.Write(data)
	return err
}
