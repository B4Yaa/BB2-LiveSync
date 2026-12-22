package main

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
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
	revoked chan struct{}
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
		p.replaceToken("")
	} else {
		p.replaceToken(session() + session())
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	json.NewEncoder(w).Encode(map[string]string{"token": p.token})
}
func (p *Pairing) replaceToken(token string) {
	if p.revoked != nil {
		close(p.revoked)
	}
	p.revoked = make(chan struct{})
	p.token = token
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
	watch := method == "GET" && r.URL.Query().Get("watch") == "1"
	if r.Method == "OPTIONS" {
		headers := strings.ToLower(strings.ReplaceAll(r.Header.Get("Access-Control-Request-Headers"), " ", ""))
		if r.Header.Get("Access-Control-Request-Method") != method || (headers != "authorization" && !(watch && (headers == "authorization,if-none-match" || headers == "if-none-match,authorization"))) {
			http.Error(w, "Forbidden", 403)
			return
		}
		w.Header().Set("Access-Control-Allow-Methods", method)
		w.Header().Set("Access-Control-Allow-Headers", "Authorization")
		if watch {
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, If-None-Match")
			w.Header().Set("Access-Control-Max-Age", "600")
		}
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
	authorized := func() bool {
		return p.token != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+p.token)) == 1
	}
	p.mu.Lock()
	if !authorized() {
		p.mu.Unlock()
		http.Error(w, "Unauthorized", 401)
		return
	}
	if method == "DELETE" {
		p.replaceToken("")
		p.mu.Unlock()
		w.WriteHeader(204)
		return
	}
	revoked := p.revoked
	p.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	if !watch {
		json.NewEncoder(w).Encode(s.Get())
		return
	}

	// Subscribe and check the revision under the same lock. No pairing or
	// state lock is held during the wait or a slow browser write.
	s.requestWatch()
	since, _ := strconv.ParseUint(strings.Trim(r.Header.Get("If-None-Match"), "\""), 10, 64)
	s.mu.RLock()
	changed := s.changed
	wait := since != 0 && since == s.revision && s.current().Status != "stale"
	s.mu.RUnlock()
	if wait {
		select {
		case <-r.Context().Done():
			return
		case <-revoked:
			http.Error(w, "Unauthorized", 401)
			return
		case <-changed:
		case <-time.After(12 * time.Second):
		}
	}
	p.mu.RLock()
	ok := authorized()
	p.mu.RUnlock()
	if !ok {
		http.Error(w, "Unauthorized", 401)
		return
	}
	s.mu.RLock()
	x, rev, boxesAt, progressAt := s.current(), s.revision, s.boxesAt, s.progressAt
	s.mu.RUnlock()
	if x.Status == "stale" {
		json.NewEncoder(w).Encode(x)
		return
	}
	if rev == since && rev != 0 {
		w.WriteHeader(204)
		return
	}
	// Only a client holding the matching immutable PC can reuse it.
	reuse := since != 0 && since >= boxesAt && since < rev && x.Data != nil
	if reuse && since >= progressAt {
		json.NewEncoder(w).Encode(map[string]any{
			"revision": rev, "status": x.Status, "session": x.Session, "seq": x.Seq,
			"update": map[string]any{"position": x.Position, "misc": x.Misc, "money": x.Money, "playSeconds": x.PlaySeconds, "battle": x.Battle},
		})
		return
	}
	if reuse {
		d := *x.Data
		d.Boxes = nil
		x.Data = &d
	}
	json.NewEncoder(w).Encode(struct {
		Snapshot
		Revision   uint64 `json:"revision"`
		ReuseBoxes bool   `json:"reuseBoxes,omitempty"`
	}{x, rev, reuse})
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
	p.replaceToken(session() + session())
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": p.token})
}
