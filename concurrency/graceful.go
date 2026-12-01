package concurrency

import (
	"context"
	"errors"
	"os/signal"
	"syscall"
	"time"
)

// Copy from https://github.com/NTHU-LSALAB/NTHU-Distributed-System/blob/fe7ef4e110874817ee092ab9776fa0500d0cc44f/pkg/runkit/graceful.go#L22

var (
	ErrGracefullyTimeout = errors.New("gracefully shutdown timeout")
)

type GracefulConfig struct {
	Timeout time.Duration
}

func GracefulRun(runFunc func(context.Context) error, config *GracefulConfig) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Buffered so runFunc's goroutine can still exit after a shutdown timeout.
	done := make(chan error, 1)
	go func() {
		done <- runFunc(ctx)
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		// Restore default signal handling so a second signal kills the process.
		stop()
		if config == nil {
			return <-done
		}

		select {
		case err := <-done:
			// gracefully shutdown
			return err
		case <-time.After(config.Timeout):
			// timeout shutdown
			return ErrGracefullyTimeout
		}

	}
}
