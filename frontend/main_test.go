package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestProxy(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/menu" || r.Header.Get("Authorization") != "Bearer demo" || r.Header.Get("Origin") != "" {
			t.Errorf("unexpected request: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"productos":[]}`)
	}))
	defer backend.Close()
	target, _ := url.Parse(backend.URL)
	h := handler(target)
	r := httptest.NewRequest("GET", "http://localhost:5173/api/v1/menu", nil)
	r.Header.Set("Authorization", "Bearer demo")
	r.Header.Set("Origin", "http://localhost:5173")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "productos") {
		t.Fatal(w.Code, w.Body.String())
	}
	r = httptest.NewRequest("POST", "http://localhost:5173/api/v1/menu", nil)
	r.Header.Set("Origin", "http://example.com")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "http://localhost:5173/", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "ValleOS") {
		t.Fatal(w.Code)
	}
}
