// Copyright 2026 The MathWorks, Inc.

package filewatcher

import (
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/facades/osfacade"
	"github.com/matlab/matlab-mcp-server/internal/testutils"
	mocks "github.com/matlab/matlab-mcp-server/mocks/adaptors/filewatcher"
	osfacademocks "github.com/matlab/matlab-mcp-server/mocks/facades/osfacade"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestPollingWatcherFactory_New_ReturnsWatcher(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	expectedFilePath := filepath.Join("some", "file.json")

	factory := newPollingWatcherFactory(10*time.Millisecond, mockOSLayer, mockLoggerFactory)
	defer factory.Shutdown()

	// Act
	w := factory.New(expectedFilePath)

	// Assert
	require.NotNil(t, w)
}

func TestPollingWatcher_Start_CallbackOnChange(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockFileInfo := &osfacademocks.MockFileInfo{}
	defer mockFileInfo.AssertExpectations(t)

	expectedFilePath := filepath.Join("some", "file.json")
	initialTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var modTimeNanos atomic.Int64
	modTimeNanos.Store(initialTime.UnixNano())

	mockOSLayer.EXPECT().
		Stat(expectedFilePath).
		Return(mockFileInfo, nil)

	mockFileInfo.EXPECT().
		ModTime().
		RunAndReturn(func() time.Time {
			return time.Unix(0, modTimeNanos.Load()).UTC()
		})

	factory := newPollingWatcherFactory(10*time.Millisecond, mockOSLayer, mockLoggerFactory)
	defer factory.Shutdown()

	var callCount atomic.Int32
	w := factory.New(expectedFilePath)

	// Act
	stop := w.Start(func() {
		callCount.Add(1)
	})
	defer stop()

	// Assert: no callback on first tick, the mtime is seeded at Start.
	time.Sleep(50 * time.Millisecond)
	assert.Equal(t, int32(0), callCount.Load())

	modTimeNanos.Store(initialTime.Add(1 * time.Second).UnixNano())
	require.Eventually(t, func() bool {
		return callCount.Load() >= 1
	}, 200*time.Millisecond, 5*time.Millisecond)

	modTimeNanos.Store(initialTime.Add(2 * time.Second).UnixNano())
	require.Eventually(t, func() bool {
		return callCount.Load() >= 2
	}, 200*time.Millisecond, 5*time.Millisecond)
}

func TestPollingWatcher_Stop_NoMoreCallbacks(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockFileInfo := &osfacademocks.MockFileInfo{}
	defer mockFileInfo.AssertExpectations(t)

	expectedFilePath := filepath.Join("some", "file.json")
	initialTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var modTimeNanos atomic.Int64
	modTimeNanos.Store(initialTime.UnixNano())

	mockOSLayer.EXPECT().
		Stat(expectedFilePath).
		Return(mockFileInfo, nil)

	mockFileInfo.EXPECT().
		ModTime().
		RunAndReturn(func() time.Time {
			return time.Unix(0, modTimeNanos.Load()).UTC()
		})

	factory := newPollingWatcherFactory(10*time.Millisecond, mockOSLayer, mockLoggerFactory)
	defer factory.Shutdown()

	var callCount atomic.Int32
	w := factory.New(expectedFilePath)
	stop := w.Start(func() {
		callCount.Add(1)
	})

	modTimeNanos.Store(initialTime.Add(1 * time.Second).UnixNano())
	require.Eventually(t, func() bool {
		return callCount.Load() >= 1
	}, 200*time.Millisecond, 5*time.Millisecond)

	// Act
	stop()
	countAfterStop := callCount.Load()
	modTimeNanos.Store(initialTime.Add(5 * time.Second).UnixNano())
	time.Sleep(50 * time.Millisecond)

	// Assert
	assert.Equal(t, countAfterStop, callCount.Load())
}

func TestPollingWatcher_CallbackOnStatError(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockFileInfo := &osfacademocks.MockFileInfo{}
	defer mockFileInfo.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedFilePath := filepath.Join("some", "file.json")
	expectedError := assert.AnError
	initialTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var statFailing atomic.Bool

	mockOSLayer.EXPECT().
		Stat(expectedFilePath).
		RunAndReturn(func(string) (osfacade.FileInfo, error) {
			if statFailing.Load() {
				return nil, expectedError
			}
			return mockFileInfo, nil
		})

	mockFileInfo.EXPECT().
		ModTime().
		Return(initialTime)

	mockLoggerFactory.EXPECT().
		GetGlobalLogger().
		Return(mockLogger, nil).
		Once()

	factory := newPollingWatcherFactory(10*time.Millisecond, mockOSLayer, mockLoggerFactory)
	defer factory.Shutdown()

	var callCount atomic.Int32
	w := factory.New(expectedFilePath)
	stop := w.Start(func() {
		callCount.Add(1)
	})
	defer stop()

	// No callback initially, the mtime is unchanged.
	time.Sleep(30 * time.Millisecond)
	require.Equal(t, int32(0), callCount.Load())

	// Act: simulate file deletion, the stat error fires the callback.
	statFailing.Store(true)
	require.Eventually(t, func() bool {
		return callCount.Load() >= 1
	}, 200*time.Millisecond, 5*time.Millisecond)

	// Assert
	assert.Contains(t, mockLogger.DebugLogs(), "Stat failed; reporting a change to the callback")
}

func TestPollingWatcher_InitialStatFailure_FiresOnFirstTick(t *testing.T) {
	// If the file doesn't exist at Start time, the initial mtime is zero.
	// The first tick that successfully stats the file will see a change and fire.

	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedFilePath := filepath.Join("some", "file.json")
	expectedError := assert.AnError

	mockOSLayer.EXPECT().
		Stat(expectedFilePath).
		Return(nil, expectedError)

	// One log for the failed initial stat, one for the first failing tick.
	mockLoggerFactory.EXPECT().
		GetGlobalLogger().
		Return(mockLogger, nil).
		Twice()

	factory := newPollingWatcherFactory(10*time.Millisecond, mockOSLayer, mockLoggerFactory)
	defer factory.Shutdown()

	var callCount atomic.Int32
	w := factory.New(expectedFilePath)

	// Act
	stop := w.Start(func() {
		callCount.Add(1)
	})
	defer stop()

	// Assert: stat keeps failing, the callback fires once the first tick sees the file as changed.
	require.Eventually(t, func() bool {
		return callCount.Load() >= 1
	}, 200*time.Millisecond, 5*time.Millisecond)
}

func TestPollingWatcherFactory_MultipleWatchers(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockFileInfo := &osfacademocks.MockFileInfo{}
	defer mockFileInfo.AssertExpectations(t)

	expectedFilePath1 := filepath.Join("some", "file1.json")
	expectedFilePath2 := filepath.Join("some", "file2.json")
	initialTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var modTimeNanos atomic.Int64
	modTimeNanos.Store(initialTime.UnixNano())

	mockOSLayer.EXPECT().
		Stat(expectedFilePath1).
		Return(mockFileInfo, nil)

	mockOSLayer.EXPECT().
		Stat(expectedFilePath2).
		Return(mockFileInfo, nil)

	mockFileInfo.EXPECT().
		ModTime().
		RunAndReturn(func() time.Time {
			return time.Unix(0, modTimeNanos.Load()).UTC()
		})

	factory := newPollingWatcherFactory(10*time.Millisecond, mockOSLayer, mockLoggerFactory)
	defer factory.Shutdown()

	var count1, count2 atomic.Int32

	w1 := factory.New(expectedFilePath1)
	stop1 := w1.Start(func() { count1.Add(1) })
	defer stop1()

	w2 := factory.New(expectedFilePath2)
	stop2 := w2.Start(func() { count2.Add(1) })
	defer stop2()

	// Act
	modTimeNanos.Store(initialTime.Add(1 * time.Second).UnixNano())

	// Assert
	require.Eventually(t, func() bool {
		return count1.Load() >= 1 && count2.Load() >= 1
	}, 200*time.Millisecond, 5*time.Millisecond)
}

func TestPollingWatcherFactory_NoCallbackWhenMtimeUnchanged(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockFileInfo := &osfacademocks.MockFileInfo{}
	defer mockFileInfo.AssertExpectations(t)

	expectedFilePath := filepath.Join("some", "file.json")
	initialTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	mockOSLayer.EXPECT().
		Stat(expectedFilePath).
		Return(mockFileInfo, nil)

	mockFileInfo.EXPECT().
		ModTime().
		Return(initialTime)

	factory := newPollingWatcherFactory(10*time.Millisecond, mockOSLayer, mockLoggerFactory)
	defer factory.Shutdown()

	var callCount atomic.Int32
	w := factory.New(expectedFilePath)

	// Act
	stop := w.Start(func() {
		callCount.Add(1)
	})
	defer stop()

	// Wait several ticks, the mtime is unchanged so the callback never fires.
	time.Sleep(50 * time.Millisecond)

	// Assert
	assert.Equal(t, int32(0), callCount.Load())
}

func TestPollingWatcher_StartAfterShutdown_NeverCallsBack(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockFileInfo := &osfacademocks.MockFileInfo{}
	defer mockFileInfo.AssertExpectations(t)

	expectedFilePath := filepath.Join("some", "file.json")
	initialTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	// Start stats once for the initial mtime. The watcher is inert after Shutdown, so any
	// further poll would hit an exhausted expectation and fail the test.
	mockOSLayer.EXPECT().
		Stat(expectedFilePath).
		Return(mockFileInfo, nil).
		Once()

	mockFileInfo.EXPECT().
		ModTime().
		Return(initialTime).
		Once()

	factory := newPollingWatcherFactory(10*time.Millisecond, mockOSLayer, mockLoggerFactory)
	factory.Shutdown()

	var callCount atomic.Int32

	// Act
	stop := factory.New(expectedFilePath).Start(func() {
		callCount.Add(1)
	})
	defer stop()
	time.Sleep(50 * time.Millisecond)

	// Assert
	assert.Equal(t, int32(0), callCount.Load())
}

func TestNew_RegistersShutdownWithLifecycleSignaler(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockLifecycleSignaler := &mocks.MockLifecycleSignaler{}
	defer mockLifecycleSignaler.AssertExpectations(t)

	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockFileInfo := &osfacademocks.MockFileInfo{}
	defer mockFileInfo.AssertExpectations(t)

	expectedFilePath := filepath.Join("some", "file.json")
	initialTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	var shutdownFunction func() error
	mockLifecycleSignaler.EXPECT().
		AddShutdownFunction(mock.Anything).
		Run(func(shutdownFcn func() error) {
			shutdownFunction = shutdownFcn
		}).
		Once()

	// The default poll interval is far longer than this test, so only Start stats the file.
	mockOSLayer.EXPECT().
		Stat(expectedFilePath).
		Return(mockFileInfo, nil).
		Once()

	mockFileInfo.EXPECT().
		ModTime().
		Return(initialTime).
		Once()

	factory := New(mockOSLayer, mockLifecycleSignaler, mockLoggerFactory)
	require.NotNil(t, shutdownFunction)

	var callCount atomic.Int32
	factory.New(expectedFilePath).Start(func() {
		callCount.Add(1)
	})

	// Act
	require.NoError(t, shutdownFunction())
	time.Sleep(50 * time.Millisecond)

	// Assert: the shutdown hook stopped the poller, so no change is delivered.
	assert.Equal(t, int32(0), callCount.Load())
}

func TestPollingWatcherFactory_Shutdown_IsIdempotent(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	factory := newPollingWatcherFactory(10*time.Millisecond, mockOSLayer, mockLoggerFactory)

	// Act
	factory.Shutdown()

	// Assert
	assert.NotPanics(t, factory.Shutdown)
}

func TestPollingWatcher_MissingFileFiresOnceUntilItReturns(t *testing.T) {
	// Arrange
	mockOSLayer := &mocks.MockOSLayer{}
	defer mockOSLayer.AssertExpectations(t)

	mockLoggerFactory := &mocks.MockLoggerFactory{}
	defer mockLoggerFactory.AssertExpectations(t)

	mockFileInfo := &osfacademocks.MockFileInfo{}
	defer mockFileInfo.AssertExpectations(t)

	mockLogger := testutils.NewInspectableLogger()

	expectedFilePath := filepath.Join("some", "file.json")
	expectedError := assert.AnError
	initialTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var statFailing atomic.Bool

	mockOSLayer.EXPECT().
		Stat(expectedFilePath).
		RunAndReturn(func(string) (osfacade.FileInfo, error) {
			if statFailing.Load() {
				return nil, expectedError
			}
			return mockFileInfo, nil
		})

	mockFileInfo.EXPECT().
		ModTime().
		Return(initialTime)

	// Only the single transition to missing logs.
	mockLoggerFactory.EXPECT().
		GetGlobalLogger().
		Return(mockLogger, nil).
		Once()

	factory := newPollingWatcherFactory(5*time.Millisecond, mockOSLayer, mockLoggerFactory)
	defer factory.Shutdown()

	var callCount atomic.Int32
	stop := factory.New(expectedFilePath).Start(func() {
		callCount.Add(1)
	})
	defer stop()

	// Act: the file goes missing and stays missing across many ticks.
	statFailing.Store(true)
	require.Eventually(t, func() bool {
		return callCount.Load() >= 1
	}, 200*time.Millisecond, 5*time.Millisecond)
	time.Sleep(100 * time.Millisecond)

	// Assert: one report for the transition, not one per tick.
	require.Equal(t, int32(1), callCount.Load())

	// Act: the file comes back, which is a transition and is reported.
	statFailing.Store(false)

	// Assert
	require.Eventually(t, func() bool {
		return callCount.Load() >= 2
	}, 200*time.Millisecond, 5*time.Millisecond)
}
