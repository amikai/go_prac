package concurrency

import (
	"context"
	"errors"
	"log"
	"net/http"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// interrupt sends SIGINT to the test process. Call it only inside runFunc:
// GracefulRun registers its signal handler before calling runFunc, and once
// GracefulRun returns the handler is gone and SIGINT would kill the test.
func interrupt(t *testing.T) {
	t.Helper()
	require.NoError(t, syscall.Kill(syscall.Getpid(), syscall.SIGINT))
}

func TestGracefulRunReturnEarly(t *testing.T) {
	errCause := errors.New("cause")
	err := GracefulRun(func(ctx context.Context) error {
		return errCause
	}, nil)
	assert.Equal(t, err, errCause)
}

func TestGracefulSignal(t *testing.T) {
	err := GracefulRun(func(ctx context.Context) error {
		interrupt(t)
		<-ctx.Done()
		return nil
	}, nil)
	assert.NoError(t, err)
}

func TestGracefullyShutdownTimeout(t *testing.T) {
	err := GracefulRun(func(ctx context.Context) error {
		interrupt(t)
		<-ctx.Done()
		return nil
	}, &GracefulConfig{Timeout: 200 * time.Millisecond})
	assert.NoError(t, err)
}

func TestGracefullyShutdownToolLong(t *testing.T) {
	err := GracefulRun(func(ctx context.Context) error {
		interrupt(t)
		<-ctx.Done()
		time.Sleep(300 * time.Millisecond)
		return nil
	}, &GracefulConfig{Timeout: 200 * time.Millisecond})
	assert.ErrorIs(t, err, ErrGracefullyTimeout)
}

func TestHttpGracefullyShutdown(t *testing.T) {
	err := GracefulRun(func(ctx context.Context) error {
		srv := http.Server{
			Addr: ":0",
		}

		go func() {
			if err := srv.ListenAndServe(); err != http.ErrServerClosed {
				log.Fatal(err)
			}
		}()
		interrupt(t)
		<-ctx.Done()
		return srv.Shutdown(context.Background())
	}, nil)
	assert.NoError(t, err)
}
