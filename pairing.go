package main

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
)

// A GitHub Pages origin includes all repositories under this account. The
// explicit, per-launch token is therefore mandatory, even for this origin.
const docsOrigin = "https://b4yaa.github.io"

type Pairing struct {
	mu      sync.RWMutex
	token   string
	preview bool
	consent func(string, string) bool
	pending bool
}

func (p *Pairing) local(w http.ResponseWriter, r *http.Request) {
	// Only an explicit local same-origin POST can issue or revoke a token.
	if r.Method != "POST" || r.Header.Get("Origin") != "http://"+r.Host || r.Header.Get("X-BB2-Pair") != "1" {
		http.Error(w, "Forbidden", 403)
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if r.URL.Query().Get("revoke") == "1" {
		p.token = ""
	} else {
		p.token = session() + session()
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	json.NewEncoder(w).Encode(map[string]string{"token": p.token})
}
func (p *Pairing) remote(s *State, w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin != docsOrigin && !(p.preview && origin == "http://127.0.0.1:8000") {
		http.Error(w, "Forbidden", 403)
		return
	}
	w.Header().Set("Access-Control-Allow-Origin", origin)
	w.Header().Set("Vary", "Origin")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	method := "GET"
	if r.URL.Path == "/api/v1/unpair" {
		method = "DELETE"
	}
	if r.Method == "OPTIONS" {
		if r.Header.Get("Access-Control-Request-Method") != method || !strings.EqualFold(strings.TrimSpace(r.Header.Get("Access-Control-Request-Headers")), "authorization") {
			http.Error(w, "Forbidden", 403)
			return
		}
		w.Header().Set("Access-Control-Allow-Methods", method)
		w.Header().Set("Access-Control-Allow-Headers", "Authorization")
		if r.Header.Get("Access-Control-Request-Private-Network") == "true" {
			w.Header().Set("Access-Control-Allow-Private-Network", "true")
		}
		w.WriteHeader(204)
		return
	}
	if r.Method != method {
		http.Error(w, "Method not allowed", 405)
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.token == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+p.token)) != 1 {
		http.Error(w, "Unauthorized", 401)
		return
	}
	if method == "DELETE" {
		p.token = ""
		w.WriteHeader(204)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.Get())
}

// Browser-origin pairing requires native user consent; CORS alone is not consent.
func (p *Pairing) automatic(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin != docsOrigin && !(p.preview && origin == "http://127.0.0.1:8000") {
		http.Error(w, "Forbidden", 403)
		return
	}
	w.Header().Set("Access-Control-Allow-Origin", origin)
	w.Header().Set("Vary", "Origin")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.Method == "OPTIONS" {
		if r.Header.Get("Access-Control-Request-Method") != "POST" || !strings.EqualFold(strings.TrimSpace(r.Header.Get("Access-Control-Request-Headers")), "x-bb2-pair") {
			http.Error(w, "Forbidden", 403)
			return
		}
		w.Header().Set("Access-Control-Allow-Methods", "POST")
		w.Header().Set("Access-Control-Allow-Headers", "X-BB2-Pair")
		if r.Header.Get("Access-Control-Request-Private-Network") == "true" {
			w.Header().Set("Access-Control-Allow-Private-Network", "true")
		}
		w.WriteHeader(204)
		return
	}
	if r.Method != "POST" || r.Header.Get("X-BB2-Pair") != "1" {
		http.Error(w, "Forbidden", 403)
		return
	}
	p.mu.Lock()
	if p.pending {
		p.mu.Unlock()
		http.Error(w, "Pairing pending", 409)
		return
	}
	p.pending = true
	p.mu.Unlock()
	defer func() { p.mu.Lock(); p.pending = false; p.mu.Unlock() }()
	// Never hold the token lock while waiting for the user.
	if p.consent == nil || !p.consent(origin, r.URL.Query().Get("lang")) {
		http.Error(w, "Consent declined", 403)
		return
	}
	if r.Context().Err() != nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.token = session() + session()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": p.token})
}
