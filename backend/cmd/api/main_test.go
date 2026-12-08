package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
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
	tests := []struct {
		name       string
		pingErr    error
		wantStatus int
		wantBody   map[string]string
	}{
		{
			name:       "database available",
			pingErr:    nil,
			wantStatus: http.StatusOK,
			wantBody: map[string]string{
				"status":   "ready",
				"database": "available",
			},
		},
		{
			name:       "database unavailable",
			pingErr:    errors.New("connection refused"),
			wantStatus: http.StatusServiceUnavailable,
			wantBody: map[string]string{
				"status":   "not_ready",
				"database": "unavailable",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &fakePinger{err: tt.pingErr}
			req := httptest.NewRequest(http.MethodGet, "/ready", nil)
			rec := httptest.NewRecorder()

			readyHandler(db).ServeHTTP(rec, req)

			assertJSONResponse(t, rec, tt.wantStatus, tt.wantBody)

			if db.called != 1 {
				t.Errorf("Ping called %d times, want 1", db.called)
			}
		})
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

	assertJSONResponse(t, rec, http.StatusServiceUnavailable, map[string]string{
		"status":   "not_ready",
		"database": "unavailable",
	})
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
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assertJSONResponse(t, rec, http.StatusServiceUnavailable, map[string]string{
		"status":   "not_ready",
		"database": "unavailable",
	})
}
