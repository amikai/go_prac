package httpex

import (
	"log/slog"
	"net/http"
	"time"
)

type MiddlewareFunc func(http.Handler) http.Handler

type statusRecorder struct {
	http.ResponseWriter
	Status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.Status = status
	r.ResponseWriter.WriteHeader(status)
}

// Unwrap lets http.ResponseController reach the underlying writer.
func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

func RequestLogMiddleware(logger *slog.Logger) MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			start := time.Now()
			path := r.URL.Path
			query := r.URL.RawQuery
			// A handler that never calls WriteHeader responds with 200.
			recorder := &statusRecorder{ResponseWriter: w, Status: http.StatusOK}
			next.ServeHTTP(recorder, r)

			latency := time.Since(start)
			logger.Info(path, slog.Int("status", recorder.Status), slog.String("method", r.Method), slog.String("path", path), slog.String("query", query),
				slog.String("ip", r.RemoteAddr), slog.String("user-agent", r.UserAgent()), slog.Duration("latency", latency))
		})
	}
}
