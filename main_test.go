package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

type block struct {
	r Region
	b []byte
}
type fake []block

func (f fake) Regions() ([]Region, error) {
	var r []Region
	for _, b := range f {
		r = append(r, b.r)
	}
	return r, nil
}
func (f fake) Read(a uintptr, n int) ([]byte, error) {
	for _, b := range f {
		if a >= b.r.Base && a-b.r.Base <= uintptr(len(b.b)-n) && n <= len(b.b) {
			i := int(a - b.r.Base)
			return b.b[i : i+n], nil
		}
	}
	return nil, os.ErrInvalid
}
func fixture(t *testing.T) []byte {
	t.Helper()
	p := os.Getenv("BB2_TEST_RAM")
	if p == "" {
		t.Skip("BB2_TEST_RAM absent")
	}
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestLocator(t *testing.T) {
	r := fixture(t)
	a := uintptr(0x1000000000)
	b := uintptr(0x2000000000)
	large := append(append([]byte{}, r...), make([]byte, 0x1000000-size)...)
	padded := append(make([]byte, 32), r...)
	image := append(make([]byte, 0x300000), r...)
	mk := func(a uintptr, b []byte, k uint32) block { return block{Region{a, uintptr(len(b)), k}, b} }
	cases := []struct {
		f    fake
		want uintptr
	}{{fake{mk(b, r, memMapped), mk(a, large, memMapped)}, a}, {fake{mk(a, padded, memPrivate)}, a + 32}, {fake{mk(a, image, memImage)}, a + 0x300000}, {fake{mk(a, large, memMapped), mk(b, large, memMapped)}, 0}, {fake{mk(a, make([]byte, size), memPrivate)}, 0}, {fake{mk(a, r, memMapped)}, 0}}
	for i, c := range cases {
		got, e := locate(c.f)
		if got != c.want || (e == nil) != (c.want != 0) {
			t.Fatalf("case %d: %x %v", i, got, e)
		}
	}
}
func TestDecode(t *testing.T) {
	r := fixture(t)
	d, e := decode(r)
	if e != nil {
		t.Fatal(e)
	}
	if len(d.HighWork) != 256 || d.BoxesRead != 40 || len(d.Party) == 0 {
		t.Fatal("missing data")
	}
	h, _ := hex.DecodeString(d.HighWork)
	if u16(h, 2) != 2 || u16(h, 16) != 2 {
		t.Fatal("HVAR mismatch")
	}
	bad := bytes.Clone(r)
	clear(bad[0x1410f4:0x1410f8])
	if _, e = decode(bad); e == nil {
		t.Fatal("invalid pointer accepted")
	}
	bad = bytes.Clone(r)
	bad[0x203ddc] ^= 1
	d, e = decode(bad)
	if e != nil || d.HighWork != "" {
		t.Fatal("unverified HVAR accepted")
	}
}
func TestReset(t *testing.T) {
	a := &Data{Identity: "a", PlayValid: true, PlaySeconds: 100}
	b := *a
	b.PlaySeconds = 95
	if resetReason(a, &b) == "" {
		t.Fatal("rollback")
	}
	b = *a
	b.Identity = "b"
	if resetReason(a, &b) == "" {
		t.Fatal("identity")
	}
	b = *a
	b.PlaySeconds = 101
	if resetReason(a, &b) != "" {
		t.Fatal("normal progression")
	}
	a.Dex = "02"
	b.Dex = "00"
	if resetReason(a, &b) == "" {
		t.Fatal("dex regression")
	}
}
func TestHTTP(t *testing.T) {
	s := &State{}
	s.Set(Snapshot{Status: "live", Seq: 1, Data: &Data{Identity: "test"}})
	h := handler(s)
	for _, c := range []struct {
		method, path, host, site string
		code                     int
	}{{"GET", "/api/live", host, "same-origin", 200}, {"GET", "/", host, "", 200}, {"GET", "/known.json", host, "", 200}, {"GET", "/api/live", "evil.test", "", 403}, {"GET", "/api/live", host, "cross-site", 403}, {"POST", "/api/live", host, "", 405}, {"GET", "/../decode.go", host, "", 404}} {
		r := httptest.NewRequest(c.method, "http://"+c.host+c.path, nil)
		r.Header.Set("Sec-Fetch-Site", c.site)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.code {
			t.Fatalf("%v got %d", c, w.Code)
		}
		if c.path == "/api/live" && c.code == 200 {
			var d Snapshot
			if e := json.Unmarshal(w.Body.Bytes(), &d); e != nil || d.Status != "live" {
				t.Fatal("JSON")
			}
			if w.Header().Get("Access-Control-Allow-Origin") != "" {
				t.Fatal("CORS")
			}
		}
	}
	s.at = time.Now().Add(-21 * time.Second)
	if s.Get().Status != "stale" {
		t.Fatal("stale")
	}
	if !strings.Contains(filepath.Ext("index.html"), "html") {
		t.Fatal("ext")
	}
}

func TestExtendedBoxes(t *testing.T) {
	p := os.Getenv("BB2_TEST_EXTENDED_RAM")
	if p == "" {
		t.Skip("BB2_TEST_EXTENDED_RAM absent")
	}
	r, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	d, e := decode(r)
	if e != nil {
		t.Fatal(e)
	}
	if d.BoxesRead != 40 || d.BoxesUnlocked != 40 || len(d.Boxes) != 585 {
		t.Fatalf("storage: %d %d %d", d.BoxesRead, d.BoxesUnlocked, len(d.Boxes))
	}
	want := map[[2]int]int{{25, 1}: 1028, {26, 1}: 638, {27, 7}: 500, {28, 7}: 448, {29, 1}: 1049, {30, 7}: 372, {32, 7}: 918, {40, 7}: 25}
	for _, m := range d.Boxes {
		if m.Box > 24 {
			k := [2]int{m.Box, m.Slot}
			if want[k] != m.ID {
				t.Fatalf("unexpected extra record: %+v", m)
			}
			delete(want, k)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing records %v", want)
	}
	bad := bytes.Clone(r)
	root := int(u32(bad, 0x1410f4)) - dsBase
	save := int(u32(bad, root+0x1c)) - dsBase
	base := int(u32(bad, save+0x190)) - dsBase - 0x18400
	bad[base-0xf8+8] ^= 1
	d, e = decode(bad)
	if e != nil || d.BoxesRead != 24 || len(d.Boxes) != 577 {
		t.Fatal("invalid extended directory must fall back to 24")
	}
	// An empty extended box remains readable; do not require a nonempty marker.
	old := fixture(t)
	d, e = decode(old)
	if e != nil || d.BoxesRead != 40 || d.BoxesUnlocked != 24 {
		t.Fatal("old 24-unlocked capture")
	}
	for _, m := range d.Boxes {
		if m.Box > 24 {
			t.Fatal("unexpected extra mon in old capture")
		}
	}
}

func TestPhase5CFields(t *testing.T) {
	r := fixture(t)
	d, e := decode(r)
	if e != nil {
		t.Fatal(e)
	}
	want := []int{1024, 1025, 1029, 1034, 1035, 1038, 1042, 1045, 1046}
	if !reflect.DeepEqual(d.ExtraTMIds, want) || len(d.SeenDex) != 4 || d.UnovaMask != 255 || d.JohtoMask != 255 || !d.MoneyValid {
		t.Fatalf("unexpected fields: %+v", d.ExtraTMIds)
	}
	// Change a previously unset extended TM bit in a copy of the real capture.
	q := bytes.Clone(r)
	q[0x2081b8] |= 4
	next, e := decode(q)
	if e != nil {
		t.Fatal(e)
	}
	if len(next.ExtraTMIds) != len(want)+1 || next.ExtraTMIds[2] != 1026 || stable(d, next) {
		t.Fatal("TM change missed")
	}
	if resetReason(next, d) == "" {
		t.Fatal("TM rollback missed")
	}
	q = bytes.Clone(r)
	q[0x203f14] ^= 1
	if _, e = decode(q); e == nil {
		t.Fatal("unknown native layout accepted")
	}
}

// Synthetic PK5 record: encrypt a checksum-valid egg in a real empty slot.
func makeEgg() []byte {
	b := make([]byte, 136)
	pid := uint32(0x12345678)
	binary.LittleEndian.PutUint32(b, pid)
	var plain [64]uint16
	plain[0] = 25
	plain[25] = 0x4000
	var sum uint16
	for _, v := range plain {
		sum += v
	}
	binary.LittleEndian.PutUint16(b[6:], sum)
	seed := uint32(sum)
	i := 0
	for _, block := range orders[(pid>>13&31)%24] {
		for _, v := range plain[block*16 : block*16+16] {
			seed = seed*0x41c64e6d + 0x6073
			binary.LittleEndian.PutUint16(b[8+i*2:], v^uint16(seed>>16))
			i++
		}
	}
	return b
}
func TestEgg(t *testing.T) {
	r := bytes.Clone(fixture(t))
	d, e := decode(r)
	if e != nil {
		t.Fatal(e)
	}
	root := int(u32(r, 0x1410f4)) - dsBase
	save := int(u32(r, root+0x1c)) - dsBase
	base := int(u32(r, save+0x190)) - dsBase - 0x18400
	o := base + 0x25f00 + 15*0x1000
	copy(r[o:o+136], makeEgg())
	next, e := decode(r)
	if e != nil {
		t.Fatal(e)
	}
	if len(next.Eggs) != len(d.Eggs)+1 || len(next.Boxes) != len(d.Boxes) || !reflect.DeepEqual(next.Species, d.Species) {
		t.Fatal("egg incorrectly counted as caught")
	}
	m := next.Eggs[len(next.Eggs)-1]
	if !m.Egg || m.Box != 40 || m.Slot != 1 || m.ID != 25 {
		t.Fatal(m)
	}
}
func TestPairing(t *testing.T) {
	s := &State{}
	s.Set(Snapshot{Status: "live", Seq: 1, Data: &Data{Identity: "test"}})
	h := handler(s)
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
	get := func(origin, token string) *httptest.ResponseRecorder {
		return call("GET", "/api/v1/live", origin, token, nil)
	}
	pair := func(origin, path string) *httptest.ResponseRecorder {
		return call("POST", path, origin, "", map[string]string{"X-BB2-Pair": "1"})
	}
	if get(docsOrigin, "").Code != 401 || get("https://evil.example", "").Code != 403 || pair(docsOrigin, "/api/pair").Code != 403 {
		t.Fatal("unauthorized")
	}
	w := pair("http://"+host, "/api/pair")
	var v map[string]string
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &v) != nil || len(v["token"]) != 64 {
		t.Fatal("pair")
	}
	token := v["token"]
	if get(docsOrigin, token).Code != 200 || get("https://evil.example", token).Code != 403 || get(docsOrigin, "bad").Code != 401 {
		t.Fatal("token/origin")
	}
	w = call("OPTIONS", "/api/v1/live", docsOrigin, "", map[string]string{"Access-Control-Request-Method": "GET", "Access-Control-Request-Headers": "authorization", "Access-Control-Request-Private-Network": "true"})
	if w.Code != 204 || w.Header().Get("Access-Control-Allow-Private-Network") != "true" {
		t.Fatal("preflight")
	}
	if pair("http://"+host, "/api/pair?revoke=1").Code != 200 || get(docsOrigin, token).Code != 401 {
		t.Fatal("revoke")
	}
	if call("GET", "/api/live", docsOrigin, "", nil).Code != 403 {
		t.Fatal("local API cross origin")
	}
}
func TestContextAndSelection(t *testing.T) {
	a := &Data{Identity: "a", Layout: "layout", ContextKey: "a", SeenDex: []string{"01"}, UnovaMask: 1, JohtoMask: 1, BoxesUnlocked: 40}
	b := *a
	b.ContextKey = "b"
	if resetReason(a, &b) == "" {
		t.Fatal("context")
	}
	b = *a
	b.SeenDex = []string{"00"}
	if resetReason(a, &b) == "" {
		t.Fatal("seen")
	}
	b = *a
	b.JohtoMask = 0
	if resetReason(a, &b) == "" {
		t.Fatal("badge")
	}
	b = *a
	b.BoxesUnlocked = 32
	if resetReason(a, &b) == "" {
		t.Fatal("boxes")
	}
	b = *a
	b.Money = 0
	if resetReason(a, &b) != "" {
		t.Fatal("money can decrease")
	}
	ps := []ProcInfo{{PID: 1, Name: "melonDS.exe"}, {PID: 2, Name: "DeSmuME.exe"}}
	if len(selectProcesses(ps, 0)) != 2 || len(selectProcesses(ps, 1)) != 1 || len(selectProcesses(ps, 3)) != 0 {
		t.Fatal("selection")
	}
}

func TestVanillaDex(t *testing.T) {
	r := fixture(t)
	d, e := decode(r)
	if e != nil {
		t.Fatal(e)
	}
	if len(d.VanillaDex) != 5 {
		t.Fatal("vanilla dex unavailable")
	}
	v, _ := hex.DecodeString(d.VanillaDex[0])
	if v[429/8]&(1<<uint(429%8)) != 0 {
		t.Fatal("unexpected Corboss before capture")
	}
	q := bytes.Clone(r)
	root := int(u32(q, 0x1410f4)) - dsBase
	save := int(u32(q, root+0x1c)) - dsBase
	base := int(u32(q, save+0x190)) - dsBase - 0x18400
	q[base+0x21408+429/8] |= 1 << uint(429%8)
	next, e := decode(q)
	if e != nil || stable(d, next) || resetReason(next, d) == "" {
		t.Fatal("vanilla dex transition")
	}
	q[base+0x21400] ^= 1
	next, e = decode(q)
	if e != nil || len(next.VanillaDex) != 0 {
		t.Fatal("unknown vanilla dex accepted")
	}
}

func TestPreviewOrigin(t *testing.T) {
	s := &State{}
	s.Set(Snapshot{Status: "live", Seq: 1, Data: &Data{Identity: "test"}})
	for _, preview := range []bool{false, true} {
		h := handler(s, preview)
		req := httptest.NewRequest("POST", "http://"+host+"/api/pair", nil)
		req.Header.Set("Origin", "http://"+host)
		req.Header.Set("X-BB2-Pair", "1")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		var v map[string]string
		json.Unmarshal(w.Body.Bytes(), &v)
		for _, origin := range []string{"http://127.0.0.1:8000", "http://127.0.0.1:8001", "https://evil.example"} {
			req = httptest.NewRequest("GET", "http://"+host+"/api/v1/live", nil)
			req.Header.Set("Origin", origin)
			req.Header.Set("Authorization", "Bearer "+v["token"])
			w = httptest.NewRecorder()
			h.ServeHTTP(w, req)
			want := 403
			if preview && origin == "http://127.0.0.1:8000" {
				want = 200
			}
			if w.Code != want {
				t.Fatalf("preview %v origin %s: %d != %d", preview, origin, w.Code, want)
			}
		}
	}
}

// Exercise the same reader interface as Windows without process access.
type replayMemory []byte

func (r replayMemory) readInto(a uintptr, b []byte) error {
	if a > uintptr(len(r)) || len(b) > len(r)-int(a) {
		return os.ErrInvalid
	}
	copy(b, r[a:])
	return nil
}

func TestSamplerParity(t *testing.T) {
	for _, name := range []string{"BB2_TEST_RAM", "BB2_TEST_110_RAM", "BB2_TEST_110_RAM2", "BB2_TEST_EXTENDED_RAM"} {
		t.Run(name, func(t *testing.T) {
			if os.Getenv(name) == "" {
				t.Skip("fixture absent")
			}
			r, err := os.ReadFile(os.Getenv(name))
			if err != nil {
				t.Fatal(err)
			}
			var sampler ramSampler
			check := func(off int) {
				t.Helper()
				got, gerr := sampler.sample(replayMemory(r), 0)
				want, werr := decode(r)
				if (gerr == nil) != (werr == nil) || !reflect.DeepEqual(got, want) {
					t.Fatalf("incremental mismatch after change at %x", off)
				}
			}
			check(0)
			root := int(u32(r, 0x1410f4)) - dsBase
			save := int(u32(r, root+0x1c)) - dsBase
			base := int(u32(r, save+0x190)) - dsBase - 0x18400
			shift := 0
			if sampler.last.Layout == layout110 {
				shift = 0x714
			}
			for _, off := range []int{0x2081b8 + shift, 0x208f24 + shift, 0x209110 + shift, 0x20b748 + shift, 0x20ba08 + shift, 0x20b7c8 + shift, 0x20bca0 + shift, 0x20be1f + shift,
				base + 0x18400, base + 0x18e08, base + 0x19404, base + 0x19427, base + 0x19504, base + 0x1ff00, base + 0x2025e, base + 0x21100, base + 0x21104, base + 0x21408, base + 0x215a9, base + 0x25804, base + 0x25820, base + 0x400, base + 0x25f00, base - 0xf8, base - 0x128, 0x1dd880, 0x1924c, 0x1410f4, root + 0x1c, save + 0x190} {
				r[off] ^= 1
				check(off)
				r[off] ^= 1
				check(off)
			}
			if _, err := sampler.sample(replayMemory(nil), 0); err == nil || sampler.last != nil {
				t.Fatal("failed read retained cache")
			}
			check(0)
		})
	}
}

func TestWatchSnapshots(t *testing.T) {
	p := &Pairing{}
	p.replaceToken("test")
	s := &State{}
	d := Data{Boxes: []Mon{{ID: 1}}, Position: strings.Repeat("0", 336), Misc: strings.Repeat("0", 480)}
	send := func(d Data, session string) { s.Set(Snapshot{Status: "live", Session: session, Data: &d}) }
	get := func(cursor string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "http://"+host+"/api/v1/live?watch=1", nil)
		r.Header.Set("Origin", docsOrigin)
		r.Header.Set("Authorization", "Bearer test")
		r.Header.Set("If-None-Match", cursor)
		w := httptest.NewRecorder()
		p.remote(s, w, r)
		return w
	}
	send(d, "a")
	if !strings.Contains(get("").Body.String(), "\"revision\":1") {
		t.Fatal("no initial snapshot")
	}
	d.Money++
	send(d, "a")
	if !strings.Contains(get("\"1\"").Body.String(), "\"update\":") {
		t.Fatal("missing incremental update")
	}
	d.Standard = "01"
	send(d, "a")
	d.Money++
	send(d, "a")
	if !strings.Contains(get("\"2\"").Body.String(), "\"reuseBoxes\":true") {
		t.Fatal("missed progress between requests")
	}
	d.Boxes = []Mon{{ID: 2}}
	send(d, "a")
	if strings.Contains(get("\"4\"").Body.String(), "reuseBoxes") {
		t.Fatal("changed boxes reused")
	}
	send(d, "b")
	if strings.Contains(get("\"5\"").Body.String(), "reuseBoxes") {
		t.Fatal("session crossed")
	}
	done := make(chan int, 1)
	go func() { done <- get("\"6\"").Code }()
	p.mu.Lock()
	p.replaceToken("")
	p.mu.Unlock()
	select {
	case code := <-done:
		if code != 401 {
			t.Fatal(code)
		}
	case <-time.After(time.Second):
		t.Fatal("watch blocked revocation")
	}
}

// Synthetic structure contract. This is not a recorded battle.
func overlayFixture(r []byte) {
	for _, sig := range battleCode {
		copy(r[sig.off:], sig.code)
	}
	put := func(i, v int) { binary.LittleEndian.PutUint32(r[i:], uint32(dsBase+v)) }
	short := func(i, v int) { binary.LittleEndian.PutUint16(r[i:], uint16(v)) }
	const c = 0x101000
	clear(r[c : c+0xe4])
	put(managerPtr, c)
	put(c, 0x120000)
	copy(r[0x120428:], []byte{0, 1, 4, 4, 4, 4})
	for side, start := range []int{c + 4, c + 0x20} {
		r[start+24] = 2
		for i := 0; i < 2; i++ {
			a := 0x300000 + side*0x1000 + i*0x200
			clear(r[a : a+0x140])
			id := side*12 + i
			put(start+4*i, a)
			put(c+0x84+4*id, a)
			short(a+12, 25+side)
			short(a+14, 150)
			short(a+16, 141-i)
			short(a+18, 234)
			short(a+22, 9)
			r[a+24] = 50
			r[a+25] = byte(id)
			for k := 0; k < 5; k++ {
				short(a+0xee+2*k, 90+k)
			}
			r[a+0xf8] = 12
			r[a+0xf9] = 12
			for k := 0; k < 7; k++ {
				r[a+0xfc+k] = 6
			}
			copy(r[a+0x104:], []byte{85, 0, 9, 15})
		}
	}
}
func TestBattleConditions(t *testing.T) {
	r := make([]byte, size)
	overlayFixture(r)
	const a = 0x300000
	r[a+0x48] = 0xf8
	r[a+0x44] = 1
	if c := readBattle(r, layout110).Player.Conditions; c == nil || c.Taunt {
		t.Fatal("inactive taunt", c)
	}
	r[a+0x48] = 0xf9
	r[a+0x54] = 2
	r[a+0x58] = 1
	r[a+0x64] = 1
	d := readBattle(r, layout110)
	c := d.Player.Conditions
	if !c.Taunt || !c.Yawn || !c.HealBlock || !c.LeechSeed || d.Opponent.Conditions.Taunt {
		t.Fatal("conditions", c)
	}
	r[a+0x48] = 0
	if readBattle(r, layout110).Player.Conditions.Taunt || readBattle(r, layout1010).Player.Conditions != nil {
		t.Fatal("expiry or layout")
	}
}

func TestOverlayBattle(t *testing.T) {
	r := make([]byte, size)
	overlayFixture(r)
	const a = 0x300000
	for _, layout := range []string{layout110, layout1010} {
		d := readBattle(r, layout)
		if d == nil || d.Format != "Singles" || d.Player.Slot != 1 || d.Opponent.Slot != 1 || d.Player.Moves[0].PP != 9 || d.Player.Held != 234 || d.Player.Stats[4] != 94 {
			t.Fatal("initial state", d)
		}
	}
	for i := byte(1); i <= 2; i++ {
		r[a+0xfe] = 6 + i
		r[a+0xff] = 6 + i
		d := readBattle(r, layout110)
		if d.Player.Stages[2] != int(i) || d.Player.Stages[3] != int(i) {
			t.Fatal("Calm Mind stages")
		}
	}
	r[a+0xfc] = 8
	if readBattle(r, layout110).Player.Stages[0] != 2 {
		t.Fatal("Swords Dance")
	}
	r[a+0xfc] = 5
	r[a+0x10] = 0
	r[a+0x106] = 0
	r[a+0x2c] = 1
	r[a+0x1b] = 2
	r[a+0xf9] = 9
	m := readBattle(r, layout110).Player
	if m.HP != 0 || m.Stages[0] != -1 || *m.Status != "brn" || m.Form != 2 || m.Types[1] != 9 || m.Moves[0].PP != 0 {
		t.Fatal(m)
	}
	for _, s := range []int{0x101004, 0x101020} {
		old := u32(r, s)
		binary.LittleEndian.PutUint32(r[s:], u32(r, s+4))
		binary.LittleEndian.PutUint32(r[s+4:], old)
	}
	d := readBattle(r, layout110)
	if d.Player.Slot != 2 || d.Opponent.Slot != 2 || d.Player.HP != 140 {
		t.Fatal("switch")
	}
	copy(r[0x120428:], []byte{0, 1, 0, 1, 4, 4})
	if readBattle(r, layout110).Format != "Doubles" {
		t.Fatal("format")
	}
	for off, v := range map[int]byte{0x12042b: 2, 0x12042d: 255, a + 0x106: 16, 0x10101c: 7, 0x101088: 1, a + 0xfc: 13, a + 25: 1, managerPtr: 1, battleCode[0].off: 0} {
		old := r[off]
		r[off] = v
		if readBattle(r, layout110) != nil {
			t.Fatalf("invalid field at %x accepted", off)
		}
		r[off] = old
	}
}
func TestOverlayReplay(t *testing.T) {
	path := os.Getenv("BB2_TEST_110_RAM")
	if path == "" {
		t.Skip("BB2_TEST_110_RAM absent")
	}
	r, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var sampler ramSampler
	check := func(active bool) {
		t.Helper()
		got, err := sampler.sample(replayMemory(r), 0)
		want, err2 := decode(r)
		if err != nil || err2 != nil || !reflect.DeepEqual(got, want) || (got.Battle != nil) != active {
			t.Fatalf("replay, active=%t: %v / %v", active, err, err2)
		}
	}
	check(false)
	overlayFixture(r)
	check(true)
	for _, off := range []int{0x300010, 0x3000fe, 0x301106, 0x3000f8, 0x30101b, 0x30102c} {
		r[off] ^= 1
		check(true)
	}
	// A counter tick and a hit can arrive in one watch interval.
	r[sampler.base+0x21100] ^= 1
	r[0x301010] ^= 1
	check(true)
	r[sampler.base+0x19424] ^= 1
	check(true)
	r[0x12042a] = 0
	r[0x12042b] = 1
	check(true)
	r[0x101004] ^= 1
	check(false)
	r[0x101004] ^= 1
	check(true)
	r[battleCode[2].off] ^= 1
	check(false)
}
