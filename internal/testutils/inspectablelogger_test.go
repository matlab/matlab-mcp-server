// Copyright 2026 The MathWorks, Inc.

package testutils_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/matlab/matlab-mcp-server/internal/testutils"
)

func TestInspectableLogger_FormatWhileLogging_IsRaceFree(t *testing.T) {
	// Arrange
	logger := testutils.NewInspectableLogger()

	// Act: one goroutine logs while another formats the logger with %v, as a mock framework does.
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := range 200 {
			logger.With("i", i).Debug(fmt.Sprintf("message %d", i))
		}
	}()
	go func() {
		defer wg.Done()
		for range 200 {
			_ = fmt.Sprintf("%v", logger)
		}
	}()
	wg.Wait()

	// Assert
	if got := len(logger.DebugLogs()); got != 200 {
		t.Fatalf("expected 200 debug logs, got %d", got)
	}
}
