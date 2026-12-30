// Package httpkit supplies the services' HTTP limits, errors, logging and shutdown.
package httpkit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const MaxBody = 2 << 20

func ConfigureLogging(service string) {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)).With("service", service))
}

func Error(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": code, "message": message})
}

// Decode accepts one JSON object. Reject unknown fields and trailing values.
func Decode[T any](r *http.Request, dst *T) error {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	var value *T
	if err := d.Decode(&value); err != nil {
		return err
	}
	if value == nil || d.Decode(&struct{}{}) != io.EOF {
		return errors.New("expected one object")
	}
	*dst = *value
	return nil
}

type recorder struct {
	http.ResponseWriter
	status int
}

func (w *recorder) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
		w.ResponseWriter.WriteHeader(status)
	}
}
func (w *recorder) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(p)
}

func Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(out http.ResponseWriter, r *http.Request) {
		start := time.Now()
		w := &recorder{ResponseWriter: out}
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("handler panic", "type", fmt.Sprintf("%T", rec))
				if w.status == 0 {
					Error(w, 500, "internal_error", "Request failed")
				}
			}
			status := w.status
			if status == 0 {
				status = 200
			}
			// Raw paths may include quiz session identifiers.
			slog.Info("request", "method", r.Method, "status", status, "duration_ms", time.Since(start).Milliseconds())
		}()
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.URL.Path == "/health" && r.Method != "OPTIONS" && !Method(w, r, "GET") {
			return
		}
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.WriteHeader(204)
			return
		}
		// Finish bounded reads before acquiring application or database locks.
		if r.Body != nil && r.Body != http.NoBody {
			data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBody))
			if err != nil {
				var tooLarge *http.MaxBytesError
				if errors.As(err, &tooLarge) {
					Error(w, 413, "body_too_large", "Request exceeds 2 MiB")
				} else {
					Error(w, 400, "invalid_body", "Cannot read request")
				}
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(data))
		}
		next.ServeHTTP(w, r)
	})
}

func Method(w http.ResponseWriter, r *http.Request, allowed ...string) bool {
	for _, m := range allowed {
		if r.Method == m || (m == "GET" && r.Method == "HEAD") {
			return true
		}
	}
	w.Header().Set("Allow", strings.Join(allowed, ", "))
	Error(w, 405, "method_not_allowed", "Method not allowed")
	return false
}

func Server(addr string, h http.Handler) *http.Server {
	return &http.Server{Addr: addr, Handler: Handler(h), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 64 << 10}
}

func Serve(addr string, h http.Handler) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	server := Server(addr, h)
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	slog.Info("serving", "address", addr)
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
	}
	stop()
	slog.Info("draining requests")
	drain, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := server.Shutdown(drain); err != nil {
		server.Close()
		return err
	}
	if err := <-done; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	slog.Info("shutdown complete")
	return nil
}

func Allow(h http.HandlerFunc, methods ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if Method(w, r, methods...) {
			h(w, r)
		}
	}
}
