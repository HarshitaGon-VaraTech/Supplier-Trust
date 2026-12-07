package api

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestRouter(t *testing.T) {
	router := NewRouter("test-token")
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
