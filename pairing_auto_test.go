package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestAutomaticPairing(t *testing.T) {
	s := &State{}
	s.Set(Snapshot{Status: "live", Data: &Data{Identity: "test"}})
	calls := 0
	approve := false
	h := handlerWithConsent(s, true, func(origin, lang string) bool { calls++; return approve })
	call := func(method, path, origin, token string, headers map[string]string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://"+host+path, nil)
		r.Header.Set("Origin", origin)
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		for k, v := range headers {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	pair := func(origin string) *httptest.ResponseRecorder {
		return call("POST", "/api/v1/pair?lang=fr", origin, "", map[string]string{"X-BB2-Pair": "1"})
	}
	if pair("https://evil.example").Code != 403 || pair("").Code != 403 || call("POST", "/api/v1/pair", docsOrigin, "", nil).Code != 403 || calls != 0 {
		t.Fatal("unauthorized request reached consent")
	}
	w := call("OPTIONS", "/api/v1/pair", docsOrigin, "", map[string]string{"Access-Control-Request-Method": "POST", "Access-Control-Request-Headers": "x-bb2-pair", "Access-Control-Request-Private-Network": "true"})
	if w.Code != 204 || w.Header().Get("Access-Control-Allow-Private-Network") != "true" || calls != 0 {
		t.Fatal("preflight")
	}
	if pair(docsOrigin).Code != 403 || calls != 1 {
		t.Fatal("denial")
	}
	if call("GET", "/api/v1/live", docsOrigin, "", nil).Code != 401 {
		t.Fatal("data without consent")
	}
	approve = true
	w = pair("http://127.0.0.1:8000")
	var data map[string]string
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &data) != nil || len(data["token"]) != 64 {
		t.Fatal("approval")
	}
	token := data["token"]
	if call("GET", "/api/v1/live", docsOrigin, token, nil).Code != 200 {
		t.Fatal("live")
	}
	if call("DELETE", "/api/v1/unpair", docsOrigin, "bad", nil).Code != 401 || call("GET", "/api/v1/live", docsOrigin, token, nil).Code != 200 {
		t.Fatal("unauthorized revoke")
	}
	if call("DELETE", "/api/v1/unpair", docsOrigin, token, nil).Code != 204 || call("GET", "/api/v1/live", docsOrigin, token, nil).Code != 401 {
		t.Fatal("revoke")
	}
	h = handlerWithConsent(s, false, func(string, string) bool { t.Fatal("preview not allowed"); return false })
	if pair("http://127.0.0.1:8000").Code != 403 {
		t.Fatal("preview restriction")
	}
}
func TestPendingAndCancelledPairing(t *testing.T) {
	s := &State{}
	entered := make(chan struct{})
	release := make(chan struct{})
	h := handlerWithConsent(s, false, func(string, string) bool { close(entered); <-release; return true })
	r := httptest.NewRequest("POST", "http://"+host+"/api/v1/pair", nil)
	r.Header.Set("Origin", docsOrigin)
	r.Header.Set("X-BB2-Pair", "1")
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	w := httptest.NewRecorder()
	done := make(chan struct{})
	go func() { h.ServeHTTP(w, r.WithContext(ctx)); close(done) }()
	<-entered
	r2 := httptest.NewRequest("POST", "http://"+host+"/api/v1/pair", nil)
	r2.Header = r.Header.Clone()
	w2 := httptest.NewRecorder()
	h.ServeHTTP(w2, r2)
	if w2.Code != 409 {
		t.Fatal("concurrent consent")
	}
	cancel()
	close(release)
	<-done
	if w.Body.Len() != 0 {
		t.Fatal("cancelled request issued token")
	}
}
