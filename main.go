package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed assets/*
var assets embed.FS

const host = "127.0.0.1:8765"

type Snapshot struct {
	Status      string `json:"status"`
	Session     string `json:"session,omitempty"`
	Seq         int    `json:"seq,omitempty"`
	Emulator    string `json:"emulator,omitempty"`
	Message     string `json:"message,omitempty"`
	ResetReason string `json:"resetReason,omitempty"`
	*Data
}
type State struct {
	mu sync.RWMutex
	x  Snapshot
	at time.Time
}

func (s *State) Set(x Snapshot) { s.mu.Lock(); defer s.mu.Unlock(); s.x = x; s.at = time.Now() }
func (s *State) Get() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.x.Status == "live" && time.Since(s.at) > 20*time.Second {
		return Snapshot{Status: "stale", Message: "Aucune lecture recente"}
	}
	return s.x
}
func session() string {
	var b [16]byte
	if _, e := rand.Read(b[:]); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b[:])
}
func stable(a, b *Data) bool {
	// Play time can tick between reads; all other exposed data must agree.
	x, y := *a, *b
	x.PlaySeconds = 0
	y.PlaySeconds = 0
	return reflect.DeepEqual(x, y)
}
func lostBits(a, b string, start, end int) bool {
	x, _ := hex.DecodeString(a)
	y, _ := hex.DecodeString(b)
	for i := start; i < end && i/8 < len(x) && i/8 < len(y); i++ {
		m := byte(1 << (i % 8))
		if x[i/8]&m != 0 && y[i/8]&m == 0 {
			return true
		}
	}
	return false
}
func resetReason(a, b *Data) string {
	if a == nil {
		return ""
	}
	if a.Identity != b.Identity || a.Gender != b.Gender {
		return "Changement de dresseur"
	}
	if a.ContextKey != b.ContextKey || a.Layout != b.Layout {
		return "Contexte de jeu change"
	}
	if a.UnovaMask&^b.UnovaMask != 0 || a.JohtoMask&^b.JohtoMask != 0 || a.FirstLeague && !b.FirstLeague || a.JohtoLeague && !b.JohtoLeague || a.BoxesUnlocked > b.BoxesUnlocked && b.BoxesUnlocked != 0 {
		return "Jalons revenus en arriere"
	}
	for i := range a.VanillaDex {
		if i < len(b.VanillaDex) && lostBits(a.VanillaDex[i], b.VanillaDex[i], 0, 649) {
			return "Registre Pokédex standard revenu en arriere"
		}
	}
	tmCount := 24
	if a.Layout == layout110 {
		tmCount = 99
	}
	if lostBits(a.ExtraTM, b.ExtraTM, 0, tmCount) {
		return "CT revenues en arriere"
	}
	for i := range a.SeenDex {
		if i < len(b.SeenDex) && lostBits(a.SeenDex[i], b.SeenDex[i], 0, 1232) {
			return "Registre Pokédex revenu en arriere"
		}
	}
	if a.PlayValid && b.PlayValid && a.PlaySeconds > b.PlaySeconds+2 {
		return "Temps de jeu revenu en arriere"
	}
	if lostBits(a.Dex, b.Dex, 1, 1232) || lostBits(a.Standard, b.Standard, 0x35e*8+1521, 0x35e*8+2792) || lostBits(a.RegionalWork, b.RegionalWork, 3097, 4368) {
		return "Progression revenue en arriere (save state possible)"
	}
	return ""
}
func selectProcesses(ps []ProcInfo, pid uint) []ProcInfo {
	if pid == 0 {
		return ps
	}
	var selected []ProcInfo
	for _, i := range ps {
		if uint(i.PID) == pid {
			selected = append(selected, i)
		}
	}
	return selected
}
func worker(ctx context.Context, s *State, pid uint, logger *log.Logger) {
	var p *Process
	var addr uintptr
	var prev *Data
	sid := session()
	seq := 0
	reason := ""
	last := ""
	report := func(m string) {
		if m != last {
			logger.Print(m)
			last = m
		}
	}
	defer func() {
		if p != nil {
			p.Close()
		}
	}()
	reset := func(why string) { sid = session(); seq = 0; prev = nil; reason = why }
	fail := func(m string) { report(m); s.Set(Snapshot{Status: "waiting", Message: m}) }
	for ctx.Err() == nil {
		delay := 5 * time.Second
		func() {
			if p != nil && !p.Alive() {
				p.Close()
				p = nil
				addr = 0
				reset("Emulateur redemarre")
			}
			// Recheck the process list every cycle, not only on first attach.
			ps, e := processes()
			if e != nil {
				fail(e.Error())
				return
			}
			ps = selectProcesses(ps, pid)
			if len(ps) != 1 {
				if p != nil {
					p.Close()
					p = nil
					addr = 0
					reset("Selection de processus changee")
				}
				fail(fmt.Sprintf("Ouvrir une seule instance de melonDS, DeSmuME ou SoulDew (mode natif DS) (%d detectee(s))", len(ps)))
				return
			}
			if p != nil && p.Info.PID != ps[0].PID {
				p.Close()
				p = nil
				addr = 0
				reset("Emulateur change")
			}
			if p == nil {
				p, e = attach(ps[0])
				if e != nil {
					fail(e.Error())
					return
				}
				report(fmt.Sprintf("Processus %s PID %d ouvert en lecture seule", p.Info.Name, p.Info.PID))
				reset("Nouvelle connexion")
			}
			if addr == 0 {
				var e error
				addr, e = locate(p)
				if e != nil {
					fail(e.Error())
					delay = 10 * time.Second
					return
				}
				report(fmt.Sprintf("RAM candidate 0x%X", addr))
				reset("RAM localisee")
			}
			a, e := p.Read(addr, size)
			if e != nil {
				addr = 0
				reset("Lecture interrompue")
				fail(e.Error())
				return
			}
			da, e := decode(a)
			if e != nil {
				addr = 0
				reset("Contexte de jeu change")
				fail(e.Error())
				return
			}
			b, e := p.Read(addr, size)
			if e != nil {
				addr = 0
				reset("Lecture interrompue")
				fail(e.Error())
				return
			}
			db, e := decode(b)
			if e != nil {
				addr = 0
				reset("Contexte de jeu change")
				fail(e.Error())
				return
			}
			if !stable(da, db) {
				report("Lecture en transition, nouvel essai")
				s.Set(Snapshot{Status: "waiting", Message: "Lecture en transition"})
				delay = time.Second
				return
			}
			if why := resetReason(prev, db); why != "" {
				reset(why)
				report(why)
			}
			prev = db
			seq++
			s.Set(Snapshot{Status: "live", Session: sid, Seq: seq, Emulator: p.Info.Name, ResetReason: reason, Data: db})
			report(fmt.Sprintf("CONNECTE : %s PID %d RAM 0x%X (lecture seule)", p.Info.Name, p.Info.PID, addr))
		}()
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}
func handler(s *State, preview ...bool) http.Handler {
	return handlerWithConsent(s, len(preview) > 0 && preview[0], nativeConsent)
}
func handlerWithConsent(s *State, preview bool, consent func(string, string) bool) http.Handler {
	pairing := &Pairing{preview: preview, consent: consent}
	allow := map[string]string{"/": "index.html", "/index.html": "index.html", "/app.js": "app.js", "/profile-save-reader.js": "profile-save-reader.js", "/story-guide-browser.js": "story-guide-browser.js", "/item-auto.js": "item-auto.js", "/known.json": "known.json", "/bridge-client.js": "bridge-client.js"}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host && r.Host != "localhost:8765" {
			http.Error(w, "Forbidden", 403)
			return
		}
		if r.URL.Path == "/api/v1/pair" {
			pairing.automatic(w, r)
			return
		}
		if r.URL.Path == "/api/v1/live" || r.URL.Path == "/api/v1/unpair" {
			pairing.remote(s, w, r)
			return
		}
		if r.Header.Get("Sec-Fetch-Site") == "cross-site" || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+r.Host) {
			http.Error(w, "Forbidden", 403)
			return
		}
		if r.URL.Path == "/api/pair" {
			pairing.local(w, r)
			return
		}
		if r.Method != "GET" {
			http.Error(w, "Method not allowed", 405)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
		if r.URL.Path == "/api/live" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(s.Get())
			return
		}
		f, ok := allow[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		b, e := assets.ReadFile("assets/" + f)
		if e != nil {
			http.NotFound(w, r)
			return
		}
		mime := map[string]string{".html": "text/html", ".js": "text/javascript", ".json": "application/json"}
		w.Header().Set("Content-Type", mime[filepath.Ext(f)]+"; charset=utf-8")
		w.Write(b)
	})
}
func main() {
	pid := flag.Uint("pid", 0, "PID specifique si plusieurs emulateurs")
	replay := flag.String("replay", "", "Capture RAM locale pour test hors emulateur")
	noBrowser := flag.Bool("no-browser", false, "Ne pas ouvrir le navigateur (comportement par defaut)")
	openBrowser := flag.Bool("open-browser", false, "Ouvrir le diagnostic local")
	dump := flag.String("decode", "", "Decoder une capture RAM en JSON et quitter")
	capture := flag.Bool("capture", false, "Exporter explicitement une capture RAM locale de recherche")
	preview := flag.Bool("preview", false, "Autoriser la documentation de test sur http://127.0.0.1:8000")
	flag.Parse()
	if *capture {
		if e := captureRAM(*pid); e != nil {
			log.Fatal(e)
		}
		return
	}
	if *dump != "" {
		b, e := os.ReadFile(*dump)
		if e != nil {
			log.Fatal(e)
		}
		d, e := decode(b)
		if e != nil {
			log.Fatal(e)
		}
		json.NewEncoder(os.Stdout).Encode(d)
		return
	}
	exe, _ := os.Executable()
	dir := filepath.Dir(exe)
	f, e := os.OpenFile(filepath.Join(dir, "BB2-LiveSync-diagnostic.txt"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	var out io.Writer = os.Stdout
	if e == nil {
		defer f.Close()
		if runtime.GOOS == "windows" {
			out = f
		} else {
			out = io.MultiWriter(f, os.Stdout)
		}
	}
	logger := log.New(out, "", log.LstdFlags)
	logger.Print("BB2 Live Sync v1.1.0 / v1.0.10 - lecture seule - ", runtime.GOOS, "/", runtime.GOARCH)
	l, e := net.Listen("tcp4", host)
	if e != nil {
		logger.Print("Port 8765 indisponible : fermer le serveur precedent. ", e)
		startupError("Live Sync ne peut pas demarrer : port 8765 deja utilise. Fermez l’ancienne instance puis relancez le logiciel.")
		return
	}
	defer l.Close()
	s := &State{}
	s.Set(Snapshot{Status: "waiting", Message: "Recherche de l'emulateur"})
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	stopTray := startTray(cancel, logger)
	defer stopTray()
	if *replay != "" {
		b, e := os.ReadFile(*replay)
		if e != nil {
			logger.Fatal(e)
		}
		d, e := decode(b)
		if e != nil {
			logger.Fatal(e)
		}
		sid := session()
		go func() {
			for seq := 1; ctx.Err() == nil; seq++ {
				s.Set(Snapshot{Status: "live", Session: sid, Seq: seq, Emulator: "REPLAY (capture fixe)", Data: d})
				select {
				case <-ctx.Done():
					return
				case <-time.After(5 * time.Second):
				}
			}
		}()
	} else {
		go worker(ctx, s, *pid, logger)
	}
	srv := &http.Server{Handler: handler(s, *preview), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, MaxHeaderBytes: 16 << 10, WriteTimeout: 125 * time.Second, IdleTimeout: 30 * time.Second}
	go func() { <-ctx.Done(); srv.Close() }()
	url := "http://" + host + "/"
	logger.Print(url, " | Diagnostic local facultatif")
	if *openBrowser && !*noBrowser && runtime.GOOS == "windows" {
		go func() {
			if e := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url).Run(); e != nil {
				logger.Print("Ouvrir manuellement ", url)
			}
		}()
	}
	if e = srv.Serve(l); e != nil && !strings.Contains(e.Error(), "Server closed") {
		logger.Print(e)
	}
}
