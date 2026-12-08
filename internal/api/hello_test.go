package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHelloHandler(t *testing.T) {
	handler := NewHelloHandler()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()

	handler.Hello(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	expectedContentType := "application/json; charset=utf-8"
	if got := rr.Header().Get("Content-Type"); got != expectedContentType {
		t.Errorf("expected Content-Type %q, got %q", expectedContentType, got)
	}

	var resp map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse JSON response: %v", err)
	}

	expectedMsg := "Hello, World!"
	if resp["message"] != expectedMsg {
		t.Errorf("expected message %q, got %q", expectedMsg, resp["message"])
	}
}
