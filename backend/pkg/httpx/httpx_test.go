package httpx

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"

	"log/slog"
)

func TestReadinessCheckControlsReadyEndpoint(t *testing.T) {
	engine := NewServer("test", slog.Default(), func(context.Context) error {
		return errors.New("dependency unavailable")
	})
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, httptest.NewRequest("GET", "/readyz", nil))
	if response.Code != 503 {
		t.Fatalf("ready status = %d, want %d", response.Code, 503)
	}

	ready := NewServer("test", slog.Default(), func(context.Context) error { return nil })
	response = httptest.NewRecorder()
	ready.ServeHTTP(response, httptest.NewRequest("GET", "/readyz", nil))
	if response.Code != 200 {
		t.Fatalf("ready status = %d, want %d", response.Code, 200)
	}
}
