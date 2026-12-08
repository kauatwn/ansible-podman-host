package api

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLoggingMiddleware_CapturesExplicitStatus(t *testing.T) {
	var logBuf bytes.Buffer
	prevLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logBuf, nil)))
	defer slog.SetDefault(prevLogger)

	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusCreated)
	})

	handler := LoggingMiddleware(next)
	req := httptest.NewRequest(http.MethodPost, "/test-path", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if !called {
		t.Fatal("expected next handler to be called")
	}
	if rr.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rr.Code)
	}

	var logEntry map[string]any
	if err := json.Unmarshal(logBuf.Bytes(), &logEntry); err != nil {
		t.Fatalf("failed to parse structured JSON log: %v", err)
	}

	if logEntry["method"] != http.MethodPost {
		t.Errorf("expected method %q, got %v", http.MethodPost, logEntry["method"])
	}
	if logEntry["path"] != "/test-path" {
		t.Errorf("expected path %q, got %v", "/test-path", logEntry["path"])
	}
	if status, ok := logEntry["status"].(float64); !ok || int(status) != http.StatusCreated {
		t.Errorf("expected logged status %d, got %v", http.StatusCreated, logEntry["status"])
	}
}

func TestLoggingMiddleware_DefaultsToOKOnImplicitWrite(t *testing.T) {
	var logBuf bytes.Buffer
	prevLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logBuf, nil)))
	defer slog.SetDefault(prevLogger)

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})

	handler := LoggingMiddleware(next)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	var logEntry map[string]any
	if err := json.Unmarshal(logBuf.Bytes(), &logEntry); err != nil {
		t.Fatalf("failed to parse structured JSON log: %v", err)
	}

	if status, ok := logEntry["status"].(float64); !ok || int(status) != http.StatusOK {
		t.Errorf("expected logged status %d, got %v", http.StatusOK, logEntry["status"])
	}
}
