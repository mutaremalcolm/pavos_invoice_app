package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mutaremalcolm/pavos_invoice_app/backend/internal/platform/apiresponse"
)

// fakePinger is a test double for the pinger interface.
type fakePinger struct {
	err      error
	called   int
	gotCtx   context.Context
	pingFunc func(ctx context.Context) error
}

func (f *fakePinger) Ping(ctx context.Context) error {
	f.called++
	f.gotCtx = ctx
	if f.pingFunc != nil {
		return f.pingFunc(ctx)
	}
	return f.err
}

// decodeBody decodes the recorder's body into a map and fails the test on error.
func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]string {
	t.Helper()

	var got map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response body %q: %v", rec.Body.String(), err)
	}
	return got
}

func assertJSONResponse(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, want map[string]string) {
	t.Helper()

	if rec.Code != wantStatus {
		t.Errorf("status = %d, want %d", rec.Code, wantStatus)
	}

	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want %q", ct, "application/json")
	}

	got := decodeBody(t, rec)
	if len(got) != len(want) {
		t.Errorf("body = %v, want %v", got, want)
		return
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("body[%q] = %q, want %q (full body: %v)", k, got[k], v, got)
		}
	}
}

func assertErrorResponse(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantCode, wantMessage, wantRequestID string) {
	t.Helper()

	if rec.Code != wantStatus {
		t.Errorf("status = %d, want %d", rec.Code, wantStatus)
	}

	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want %q", ct, "application/json")
	}

	var got apiresponse.ErrorResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode error response body %q: %v", rec.Body.String(), err)
	}

	if got.Error.Code != wantCode {
		t.Errorf("error.code = %q, want %q", got.Error.Code, wantCode)
	}
	if got.Error.Message != wantMessage {
		t.Errorf("error.message = %q, want %q", got.Error.Message, wantMessage)
	}
	if got.Error.RequestID != wantRequestID {
		t.Errorf("error.request_id = %q, want %q", got.Error.RequestID, wantRequestID)
	}
}

func TestWriteJSON(t *testing.T) {
	rec := httptest.NewRecorder()

	writeJSON(rec, http.StatusTeapot, map[string]string{"hello": "world"})

	assertJSONResponse(t, rec, http.StatusTeapot, map[string]string{"hello": "world"})
}

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	healthHandler(rec, req)

	assertJSONResponse(t, rec, http.StatusOK, map[string]string{"status": "ok"})
}

func TestReadyHandler(t *testing.T) {
	db := &fakePinger{err: nil}
	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()

	readyHandler(db).ServeHTTP(rec, req)

	assertJSONResponse(t, rec, http.StatusOK, map[string]string{
		"status":   "ready",
		"database": "available",
	})

	if db.called != 1 {
		t.Errorf("Ping called %d times, want 1", db.called)
	}
}

func TestReadyHandler_DatabaseUnavailable(t *testing.T) {
	db := &fakePinger{err: errors.New("connection refused")}
	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()

	readyHandler(db).ServeHTTP(rec, req)

	assertErrorResponse(
		t,
		rec,
		http.StatusServiceUnavailable,
		"SERVICE_UNAVAILABLE",
		"Database is unavailable.",
		"",
	)

	if db.called != 1 {
		t.Errorf("Ping called %d times, want 1", db.called)
	}
}

func TestReadyHandler_UsesRequestContext(t *testing.T) {
	type ctxKey struct{}

	db := &fakePinger{}
	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	req = req.WithContext(context.WithValue(req.Context(), ctxKey{}, "sentinel"))
	rec := httptest.NewRecorder()

	readyHandler(db).ServeHTTP(rec, req)

	if db.gotCtx == nil {
		t.Fatal("Ping was not called with a context")
	}
	if got := db.gotCtx.Value(ctxKey{}); got != "sentinel" {
		t.Errorf("Ping context value = %v, want %q; handler did not pass the request context", got, "sentinel")
	}
}

func TestReadyHandler_CancelledRequestContext(t *testing.T) {
	// A pinger that honours its context, like pgxpool does.
	db := &fakePinger{
		pingFunc: func(ctx context.Context) error { return ctx.Err() },
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	req := httptest.NewRequest(http.MethodGet, "/ready", nil).WithContext(ctx)
	rec := httptest.NewRecorder()

	readyHandler(db).ServeHTTP(rec, req)

	assertErrorResponse(
		t,
		rec,
		http.StatusServiceUnavailable,
		"SERVICE_UNAVAILABLE",
		"Database is unavailable.",
		"",
	)
}

func TestHealthHandler_DoesNotDependOnDatabase(t *testing.T) {
	// /health should succeed even when the database is down.
	db := &fakePinger{err: errors.New("db down")}
	router := newRouter(db)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assertJSONResponse(t, rec, http.StatusOK, map[string]string{"status": "ok"})

	if db.called != 0 {
		t.Errorf("Ping called %d times by /health, want 0", db.called)
	}
}

func TestRequestIDHeader(t *testing.T) {
	router := newRouter(&fakePinger{})

	t.Run("echoes client-provided request ID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		req.Header.Set("X-Request-ID", "client-req-001")
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if got := rec.Header().Get("X-Request-ID"); got != "client-req-001" {
			t.Errorf("X-Request-ID header = %q, want %q", got, "client-req-001")
		}
	})

	t.Run("generates request ID when omitted", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if got := rec.Header().Get("X-Request-ID"); got == "" {
			t.Error("expected generated X-Request-ID header, got empty string")
		}
	})
}

func TestRoutes(t *testing.T) {
	router := newRouter(&fakePinger{})

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
	}{
		{"GET /health", http.MethodGet, "/health", http.StatusOK},
		{"GET /ready", http.MethodGet, "/ready", http.StatusOK},
		{"POST /health not allowed", http.MethodPost, "/health", http.StatusMethodNotAllowed},
		{"POST /ready not allowed", http.MethodPost, "/ready", http.StatusMethodNotAllowed},
		{"unknown route", http.MethodGet, "/nope", http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("%s %s: status = %d, want %d", tt.method, tt.path, rec.Code, tt.wantStatus)
			}
		})
	}
}

func TestRoutes_ReadyReflectsDatabaseState(t *testing.T) {
	// End-to-end through the real router and middleware stack.
	router := newRouter(&fakePinger{err: errors.New("connection refused")})

	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	req.Header.Set("X-Request-ID", "test-ready-789")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assertErrorResponse(
		t,
		rec,
		http.StatusServiceUnavailable,
		"SERVICE_UNAVAILABLE",
		"Database is unavailable.",
		"test-ready-789",
	)
}

func TestWriteError(t *testing.T) {
	rec := httptest.NewRecorder()

	writeError(rec, http.StatusUnprocessableEntity, "VALIDATION_ERROR",
		"The request contains invalid fields.", "abc-123",
		apiresponse.ErrorDetail{Field: "email", Message: "Must be a valid email address."},
	)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}

	want := `{"error":{"code":"VALIDATION_ERROR","message":"The request contains invalid fields.","details":[{"field":"email","message":"Must be a valid email address."}],"request_id":"abc-123"}}`
	if got := strings.TrimSpace(rec.Body.String()); got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestAPIV1Root(t *testing.T) {
	router := newRouter(&fakePinger{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assertJSONResponse(t, rec, http.StatusOK, map[string]string{
		"message": "pavos invoice api",
		"version": "v1",
	})
}

func TestNotFound_UsesErrorEnvelope(t *testing.T) {
	router := newRouter(&fakePinger{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/does-not-exist", nil)
	req.Header.Set("X-Request-ID", "test-request-123")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assertErrorResponse(
		t,
		rec,
		http.StatusNotFound,
		"NOT_FOUND",
		"The requested resource was not found.",
		"test-request-123",
	)
}

func TestMethodNotAllowed_UsesErrorEnvelope(t *testing.T) {
	router := newRouter(&fakePinger{})

	req := httptest.NewRequest(http.MethodPost, "/health", nil)
	req.Header.Set("X-Request-ID", "test-request-456")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assertErrorResponse(
		t,
		rec,
		http.StatusMethodNotAllowed,
		"METHOD_NOT_ALLOWED",
		"The request method is not allowed for this resource.",
		"test-request-456",
	)
}
