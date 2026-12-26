package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ask sends a request; an empty body makes it a GET.
func send(t *testing.T, s http.Handler, path, body string, change func(*http.Request)) (int, string) {
	t.Helper()
	method := http.MethodGet
	if body != "" {
		method = http.MethodPost
	}
	r := httptest.NewRequest(method, "http://127.0.0.1:8776"+path, strings.NewReader(body))
	if change != nil {
		change(r)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

func answers(t *testing.T, path, body string, code int, want ...string) {
	t.Helper()
	got, text := send(t, New(Options{Version: "v1"}), path, body, nil)
	if got != code {
		t.Errorf("%s %s: %d %.300s", path, body, got, text)
	}
	for _, s := range want {
		if !strings.Contains(text, s) {
			t.Errorf("%s %s: no %s in %.600s", path, body, s, text)
		}
	}
}

func TestLook(t *testing.T) {
	answers(t, "/api/look", `{"pattern":"(?<x>a+)b","text":"caab"}`, 200, `"names":["","x"]`, `"kind":"start"`, `"says":["start at position 0"`, `"straight":{"from":1,"to":4`, `"text":"aab"`)
	answers(t, "/api/look", `{"pattern":"a(b","text":""}`, 422, `"at":1`, "never closed")
	answers(t, "/api/look", `{"pattern":"a","text":"b","from":5}`, 422, "inside of the text")
	answers(t, "/api/look", `{`, 400, "cannot be read")
	answers(t, "/api/look", `{"text":"`+strings.Repeat("a", maxBody)+`"}`, 413)
	answers(t, "/api/look", `{"pattern":"`+strings.Repeat("a", maxPattern+1)+`"}`, 422, "too long for the panel")
}

func TestOther(t *testing.T) {
	answers(t, "/api/meta", "", 200, `"version":"v1"`, "KW101", `"id":"rust"`, `"reads"`)
	answers(t, "/api/library", "", 200, "ipv4")
	answers(t, "/api/check", `{"pattern":"^(a+)+$"}`, 200, `"verdict":"explodes"`, "KW101", `"straight":[`)
	answers(t, "/api/port", `{"pattern":"(?<a>b)"}`, 200, "(?P\\u003ca\\u003eb)")
	answers(t, "/api/replace", `{"pattern":"a","text":"banana","with":"[$&]"}`, 200, "b[a]n[a]n[a]", `"count":3`)
	answers(t, "/api/replace", `{"pattern":"a","text":"a","with":"$1"}`, 422, "no group 1")
	answers(t, "/api/compare", `{"pattern":"a|ab","other":"ab|a","text":"xab"}`, 200, `"text":"xab"`)
	answers(t, "/api/compare", `{"pattern":"a","other":"("}`, 422, "second pattern")
	answers(t, "/api/test", `{"tests":[{"name":"n","pattern":"a","match":["b"]}]}`, 200, "should match")
	answers(t, "/api/test", `{"tests":[]}`, 422, "1 to 1000")
	answers(t, "/healthz", "", 200, "ok")
	answers(t, "/", "", 200, "knotwork")
}

func TestGuard(t *testing.T) {
	open, locked := New(Options{}), New(Options{Token: "secret"})
	for _, x := range []struct {
		name   string
		s      http.Handler
		code   int
		change func(*http.Request)
	}{
		{"loopback", open, 200, nil},
		{"other name", open, 403, func(r *http.Request) { r.Host = "panel.example.com" }},
		{"other site", open, 403, func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }},
		{"no token", locked, 401, nil},
		{"wrong token", locked, 401, func(r *http.Request) { r.Header.Set("Authorization", "Bearer nope") }},
		{"token", locked, 200, func(r *http.Request) { r.Header.Set("Authorization", "Bearer secret"); r.Host = "panel.example.com" }},
	} {
		if code, body := send(t, x.s, "/api/port", `{"pattern":"a"}`, x.change); code != x.code || !json.Valid([]byte(body)) {
			t.Errorf("%s: %d %s", x.name, code, body)
		}
	}
	if code, _ := send(t, locked, "/api/meta?token=secret", "", nil); code != 200 {
		t.Error("the token in the address")
	}
}

func TestHeaders(t *testing.T) {
	w := httptest.NewRecorder()
	New(Options{}).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", http.NoBody))
	if h := w.Header(); !strings.Contains(h.Get("Content-Security-Policy"), "default-src 'self'") || h.Get("X-Frame-Options") != "DENY" {
		t.Errorf("%v", h)
	}
}
