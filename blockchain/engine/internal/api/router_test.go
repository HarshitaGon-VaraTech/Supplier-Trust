package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"testing"
)

func TestRouter(t *testing.T) {
	router := NewRouter("test-token", func(ctx context.Context) error {
		return nil
	})
	for _, tc := range []struct {
		method, path, token string
		status              int
	}{
		{"GET", "/health", "test-token", 200},
		{"GET", "/health", "", 401},
		{"POST", "/health", "test-token", 405},
		{"GET", "/missing", "test-token", 404},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		if tc.token != "" {
			req.Header.Set("Authorization", "Bearer "+tc.token)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != tc.status {
			t.Errorf("%s %s: got %d, want %d", tc.method, tc.path, rec.Code, tc.status)
		}
		if tc.status == 200 {
			var body struct {
				Status string `json:"status"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Status != "ok" {
				t.Fatal("invalid health response")
			}
		}
	}
}

func TestReady(t *testing.T) {
	for _, tc := range []struct {
		err    error
		token  string
		status int
		body   string
	}{
		{nil, "test-token", 200, "ready"},
		{errors.New("daemon unavailable"), "test-token", 503, "not_ready"},
		{nil, "", 401, ""},
	} {
		router := NewRouter("test-token", func(context.Context) error { return tc.err })
		req := httptest.NewRequest("GET", "/ready", nil)
		if tc.token != "" {
			req.Header.Set("Authorization", "Bearer "+tc.token)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != tc.status {
			t.Fatalf("got %d, want %d", rec.Code, tc.status)
		}
		if tc.body != "" {
			var body struct {
				Status string `json:"status"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Status != tc.body {
				t.Fatal("unexpected readiness response")
			}
		}
	}
}
