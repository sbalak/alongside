package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sbalak/alongside/backend/internal/http/response"
)

func TestHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	Health(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body response.Envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Error != nil {
		t.Fatalf("error = %#v, want nil", body.Error)
	}
	data, ok := body.Data.(map[string]any)
	if !ok {
		t.Fatalf("data type = %T", body.Data)
	}
	if data["status"] != "ok" {
		t.Fatalf("status field = %v, want ok", data["status"])
	}
}

func TestHealthRejectsOtherMethods(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/health", nil)
	rec := httptest.NewRecorder()

	Health(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}

func TestReadyWithoutDatabase(t *testing.T) {
	handler := Ready(false, nil)
	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()

	handler(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
	var body response.Envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	data, ok := body.Data.(map[string]any)
	if !ok {
		t.Fatalf("data type = %T", body.Data)
	}
	if data["status"] != "not_ready" {
		t.Fatalf("status field = %v", data["status"])
	}
	if data["database"] != "not_configured" {
		t.Fatalf("database = %v, want not_configured", data["database"])
	}
	if data["database"] == "ok" || data["database"] == "connected" {
		t.Fatal("readiness claimed a database connection")
	}
}

type failPing struct{}

func (failPing) PingContext(context.Context) error {
	return context.DeadlineExceeded
}

func TestReadyUnavailableWhenPingFails(t *testing.T) {
	handler := Ready(true, failPing{})
	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()

	handler(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
	var body response.Envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	data := body.Data.(map[string]any)
	if data["database"] != "unavailable" {
		t.Fatalf("database = %v, want unavailable", data["database"])
	}
}

type okPing struct{}

func (okPing) PingContext(context.Context) error { return nil }

func TestReadyWhenDatabaseResponds(t *testing.T) {
	handler := Ready(true, okPing{})
	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()

	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body response.Envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	data := body.Data.(map[string]any)
	if data["database"] != "connected" || data["status"] != "ready" {
		t.Fatalf("data = %#v", data)
	}
}
