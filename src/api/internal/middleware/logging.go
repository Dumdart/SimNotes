package middleware

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/Dumdart/SimNotes/src/api/api"
	"github.com/go-chi/chi"
	chimiddleware "github.com/go-chi/chi/middleware"
	"github.com/sirupsen/logrus"
)

func LogRequests(logger *logrus.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			started := time.Now()
			response := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)
			entry := logger.WithFields(logrus.Fields{
				"request_id": rand.Text(),
				"method":     r.Method,
			})
			entry.Debug("request started")

			defer func() {
				route := "unmatched"
				if rc := chi.RouteContext(r.Context()); rc != nil {
					if pattern := rc.RoutePattern(); pattern != "" {
						route = pattern
					}
				}
				entry := entry.WithField("route", route)
				panicValue := recover()
				if panicValue != nil && panicValue != http.ErrAbortHandler {
					entry.WithFields(logrus.Fields{
						"panic_type": fmt.Sprintf("%T", panicValue),
						"stack":      string(debug.Stack()),
					}).Error("request handler panicked")
					if response.Status() == 0 {
						api.InternalErrorHandler(response)
						panicValue = nil
					}
				}

				status := response.Status()
				if status == 0 && panicValue == nil {
					status = http.StatusOK
				}
				entry = entry.WithFields(logrus.Fields{
					"status":      status,
					"bytes":       response.BytesWritten(),
					"duration_ms": time.Since(started).Seconds() * 1000,
				})
				switch {
				case panicValue != nil:
					entry.Warn("request aborted")
					// An incomplete response must still be aborted by net/http.
					panic(http.ErrAbortHandler)
				case status >= 500:
					entry.Error("request completed")
				case status >= 400:
					entry.Warn("request completed")
				default:
					entry.Info("request completed")
				}
			}()
			next.ServeHTTP(response, r)
		})
	}
}
