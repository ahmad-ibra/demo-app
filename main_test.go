package main

import (
	"net/http/httptest"
	"testing"
)

func TestInfo(t *testing.T) {
	r := httptest.NewRequest("GET", "/info?version=ignored", nil)
	w := httptest.NewRecorder()
	serveHTTP(w, r)

	if w.Code != 200 {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if got := w.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	if got, want := w.Body.String(), `{"name":"demo-app","version":"dev"}`; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestRejectedRequests(t *testing.T) {
	for _, tt := range []struct {
		method, path string
		status       int
		allow        string
	}{
		{"GET", "/", 404, ""},
		{"GET", "/info/", 404, ""},
		{"POST", "/other", 404, ""},
		{"POST", "/info", 405, "GET"},
		{"HEAD", "/info", 405, "GET"},
	} {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			serveHTTP(w, httptest.NewRequest(tt.method, tt.path, nil))
			if w.Code != tt.status {
				t.Errorf("status = %d, want %d", w.Code, tt.status)
			}
			if got := w.Header().Get("Allow"); got != tt.allow {
				t.Errorf("Allow = %q, want %q", got, tt.allow)
			}
		})
	}
}
