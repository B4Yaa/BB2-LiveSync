package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strconv"
)

const size = 0x400000
const dsBase = 0x02000000

var sigs = []struct {
	offset int
	hex    string
}{{0x1924c, "004b18471d3d2002"}, {0x3b9bc, "004b18478d3f2002"}, {0x17394, "6b21890040587047"}}

func u16(b []byte, o int) int    { return int(binary.LittleEndian.Uint16(b[o:])) }
func u32(b []byte, o int) uint32 { return binary.LittleEndian.Uint32(b[o:]) }
func signature(b []byte) bool {
	if len(b) != size {
		return false
	}
	for _, s := range sigs {
		if hex.EncodeToString(b[s.offset:s.offset+len(s.hex)/2]) != s.hex {
			return false
		}
	}
	return true
}

// Shared native layout verified in FR RAM and EN 1.0.10 ARM9 autoload.
var layoutSigs = []struct {
	offset int
	hex    string
}{
	{0x2036a0, "88bb2002b881200208ba2002c8b7200248b72002248e200246b62002f7b5564c"},
	{0x203f14, "064a5368181e07d093681269044813435a4253415b4218407047c046fc8d2002b8812002"},
	{0x2046c0, "b0812002cad0ffff248f200271762002ced0ffffd0d0fffff65f200288bb200214bc200276762002b88120027b76200208ba2002"},
}

func layoutSignature(r []byte) bool {
	if !signature(r) {
		return false
	}
	for _, s := range layoutSigs {
		if hex.EncodeToString(r[s.offset:s.offset+len(s.hex)/2]) != s.hex {
			return false
		}
	}
	return true
}

// Distinct, fail-closed native profile for v1.1.0, confirmed against two real FR captures.
// ARM9 trampoline targets move by 0x590; runtime extension data moves by 0x714.
const layout1010 = "bb2-1010-layout-v1"
const layout110 = "bb2-110-layout-v1"

var sigs110 = []struct {
	offset int
	hex    string
}{
	{0x1924c, "004b1847ad422002"}, {0x3b9bc, "004b18471d452002"}, {0x17394, "6b21890040587047"},
	{0x203c30, "9cc22002cc8820021cc12002dcbe20025cbe2002389520025abd2002f7b5564c"},
	{0x2044a4, "064a5368181e07d093681269044813435a4253415b4218407047c04610952002cc882002"},
	{0x204c50, "c4882002cad0ffff38962002817d2002ced0ffffd0d0ffff0a6720029cc2200228c32002867d2002cc8820028b7d20021cc12002"},
}

// EN 1.1.1 ARM9 autoload. Code moved +0x2a8 from 1.1.0, data +0x2c0.
const layout111 = "bb2-111-layout-v1"

type nativeSig = struct {
	offset int
	hex    string
}

var sigs111 = []nativeSig{
	{0x1924c, "004b184755452002"},
	{0x3b9bc, "004b1847c5472002"},
	{0x17394, "6b21890040587047"},
	{0x203ed8, "5cc520028c8b2002dcc320029cc120021cc12002f89720021ac02002f7b5564c"},
	{0x20474c, "064a5368181e07d093681269044813435a4253415b4218407047c046d09720028c8b2002"},
	{0x204ef8, "848b2002cad0fffff898200241802002ced0ffffd0d0ffffca6920025cc52002e8c52002468020028c8b20024b802002dcc32002"},
}

func expanded(layout string) bool { return layout == layout110 || layout == layout111 }

func extensionLayout(layout string) (int, int, string, []nativeSig) {
	switch layout {
	case layout111:
		return 0x9d4, 0x838, "80afffff1cc12002", sigs111
	case layout110:
		return 0x714, 0x590, "80afffff5cbe2002", sigs110
	default:
		return 0, 0, "80afffff48b72002", nil
	}
}

func matchesNative(r []byte, signatures []nativeSig) bool {
	for _, s := range signatures {
		if hex.EncodeToString(r[s.offset:s.offset+len(s.hex)/2]) != s.hex {
			return false
		}
	}
	return true
}

func nativeLayout(r []byte) string {
	if len(r) != size {
		return ""
	}
	if layoutSignature(r) {
		return layout1010
	}
	if matchesNative(r, sigs110) {
		return layout110
	}
	if matchesNative(r, sigs111) {
		return layout111
	}
	return ""
}

var orders = func() [][4]int {
	var out [][4]int
	for a := 0; a < 4; a++ {
		for b := 0; b < 4; b++ {
			for c := 0; c < 4; c++ {
				for d := 0; d < 4; d++ {
					if a != b && a != c && a != d && b != c && b != d && c != d {
						out = append(out, [4]int{a, b, c, d})
					}
				}
			}
		}
	}
	return out
}()

type Mon struct {
	Stats       []int   `json:"stats,omitempty"`
	Status      *string `json:"status,omitempty"`
	BattleValid bool    `json:"battleValid,omitempty"`
	Raw         string  `json:"raw"`
	HP          int     `json:"hp,omitempty"`
	MaxHP       int     `json:"maxHp,omitempty"`
	ID          int     `json:"id"`
	Form        int     `json:"form"`
	Shiny       bool    `json:"shiny"`
	Held        int     `json:"heldItem"`
	Box         int     `json:"box"`
	Slot        int     `json:"slot"`
	Level       int     `json:"level,omitempty"`
	Egg         bool    `json:"egg,omitempty"`
	PID         string  `json:"pid"`
	Exp         uint32  `json:"exp"`
	Nature      int     `json:"nature"`
	Ability     int     `json:"ability"`
	IVs         [6]int  `json:"ivs"`
	EVs         [6]int  `json:"evs"`
	Moves       []int   `json:"moves"`
	PP          [4]int  `json:"pp,omitempty"`
}

func pokemon(s []byte, box, slot int) (Mon, bool) {
	pid := u32(s, 0)
	cs := u16(s, 6)
	if (pid == 0 && cs == 0) || u16(s, 4) != 0 {
		return Mon{}, false
	}
	seed := uint32(cs)
	var raw [64]uint16
	var sum uint16
	for i := range raw {
		seed = seed*0x41c64e6d + 0x6073
		raw[i] = uint16(u16(s, 8+i*2)) ^ uint16(seed>>16)
		sum += raw[i]
	}
	if sum != uint16(cs) {
		return Mon{}, false
	}
	var plain [64]uint16
	for i, v := range orders[(pid>>13&31)%24] {
		copy(plain[v*16:v*16+16], raw[i*16:i*16+16])
	}
	id := int(plain[0])
	if id <= 0 || id >= 1232 {
		return Mon{}, false
	}
	m := Mon{Raw: hex.EncodeToString(s), Egg: plain[25]&0x4000 != 0, PID: strconv.FormatUint(uint64(pid), 16), ID: id, Form: int(plain[28]&255) >> 3, Shiny: plain[2]^plain[3]^uint16(pid>>16)^uint16(pid) < 8, Held: int(plain[1]), Box: box, Slot: slot}
	m.Exp = uint32(plain[4]) | uint32(plain[5])<<16
	m.Nature = int(plain[28] >> 8)
	m.Ability = int(plain[6] >> 8)
	if plain[30] == 0x3242 && plain[31]&255 == 0x41 {
		m.Ability |= int(plain[31]>>8) << 8
	}
	iv := uint32(plain[24]) | uint32(plain[25])<<16
	for i, shift := range []uint{0, 5, 10, 20, 25, 15} {
		m.IVs[i] = int(iv >> shift & 31)
	}
	for i, o := range []int{0x10, 0x11, 0x12, 0x14, 0x15, 0x13} {
		m.EVs[i] = int(plain[o/2] >> uint(8*(o%2)) & 255)
	}
	m.Moves = []int{}
	for _, v := range plain[16:20] {
		if v != 0 {
			m.Moves = append(m.Moves, int(v))
		}
	}
	m.PP = [4]int{int(plain[20] & 255), int(plain[20] >> 8), int(plain[21] & 255), int(plain[21] >> 8)}
	if box == 0 && len(s) >= 220 {
		seed = pid
		var battle [42]uint16
		for i := range battle {
			seed = seed*0x41c64e6d + 0x6073
			battle[i] = uint16(u16(s, 136+2*i)) ^ uint16(seed>>16)
		}
		m.Status = nativeStatus(int(battle[0]))
		m.Stats = []int{int(battle[4]), int(battle[5]), int(battle[6]), int(battle[8]), int(battle[9]), int(battle[7])}
		m.Level = int(battle[2] & 255)
		m.HP = int(battle[3])
		m.MaxHP = int(battle[4])
		m.BattleValid = m.Level >= 1 && m.Level <= 100 && m.MaxHP > 0 && m.MaxHP <= 2048 && m.HP <= m.MaxHP
		for _, stat := range battle[5:10] {
			if stat == 0 || stat > 2048 {
				m.BattleValid = false
			}
		}
	}

	return m, true
}

type Data struct {
	VanillaDex      []string     `json:"vanillaDex"`
	JohtoLeague     bool         `json:"johtoLeague"`
	PartyComplete   bool         `json:"partyComplete"`
	InvalidBoxSlots int          `json:"invalidBoxSlots"`
	Layout          string       `json:"layout"`
	ContextKey      string       `json:"-"`
	SeenDex         []string     `json:"seenDex"`
	TMIds           []int        `json:"tmBagIds"`
	ItemIds         []int        `json:"itemBagIds"`
	ExtraTMIds      []int        `json:"extraTmIds"`
	ExtraTM         string       `json:"extraTm"`
	Tower           string       `json:"tower,omitempty"`
	Eggs            []Mon        `json:"eggs"`
	PartyCount      int          `json:"partyCount"`
	UnovaMask       int          `json:"unovaBadgeMask"`
	JohtoMask       int          `json:"johtoBadgeMask"`
	FirstLeague     bool         `json:"firstLeague"`
	MoneyValid      bool         `json:"moneyValid"`
	Identity        string       `json:"identity"`
	Gender          int          `json:"gender"`
	Standard        string       `json:"standard"`
	Flags           string       `json:"flags"`
	Regional        string       `json:"regional"`
	RegionalWork    string       `json:"regionalWork"`
	ExtendedWork    string       `json:"extendedWork"`
	HighWork        string       `json:"highWork,omitempty"`
	Dex             string       `json:"dex"`
	Misc            string       `json:"misc"`
	Position        string       `json:"position"`
	Bag             map[int]int  `json:"bag"`
	Species         []int        `json:"species"`
	Party           []Mon        `json:"party"`
	Boxes           []Mon        `json:"boxes"`
	BoxesRead       int          `json:"boxesRead"`
	BoxesUnlocked   int          `json:"boxesUnlocked,omitempty"`
	Money           uint32       `json:"money"`
	PlaySeconds     int          `json:"playSeconds"`
	PlayValid       bool         `json:"playValid"`
	Battle          *BattleState `json:"battle,omitempty"`
}

func (d *Data) readCounters(r []byte, base int) {
	clock := r[base+0x19424 : base+0x19428]
	d.PlaySeconds = u16(clock, 0)*3600 + int(clock[2])*60 + int(clock[3])
	d.PlayValid = clock[2] < 60 && clock[3] < 60
	d.Money = u32(r, base+0x21100)
	d.MoneyValid = d.Money <= 9999999
	d.UnovaMask = int(r[base+0x21104])
	d.Misc = hex.EncodeToString(r[base+0x21100 : base+0x211f0])
	d.Position = hex.EncodeToString(r[base+0x19500 : base+0x195a8])
}

func decode(r []byte) (*Data, error) { return decodeWithPC(r, nil) }

// cached is immutable and only supplied after a byte-for-byte comparison
// of the PC blocks and verification of the same block directory.
func decodeWithPC(r []byte, cached *Data) (*Data, error) {
	layout := nativeLayout(r)
	if layout == "" {
		return nil, errors.New("Disposition RAM BB2 non reconnue (profils 1.0.10 / 1.1.0 / 1.1.1)")
	}
	shift, codeShift, highSignature, _ := extensionLayout(layout)
	tmCount := 24
	if expanded(layout) {
		tmCount = 99
	}
	valid := func(a, n int) bool { return a >= dsBase && a <= dsBase+size-n }
	read := func(a, n int) []byte { return r[a-dsBase : a-dsBase+n] }
	ptr := func(a, n int) int {
		if !valid(a, 4) {
			return 0
		}
		p := int(u32(read(a, 4), 0))
		if p%4 != 0 || !valid(p, n) {
			return 0
		}
		return p
	}
	root := ptr(0x21410f4, 0x20)
	save := ptr(root+0x1c, 0x1b0)
	bag := ptr(save+0x190, 0x9ec)
	party := ptr(save+0x194, 0x534)
	player := ptr(save+0x198, 0xb0)
	ev := ptr(save+0x1ac, 0x4de)
	base := bag - 0x18400
	if !valid(base, 0x215ac) || party != base+0x18e00 || player != base+0x19400 || ev != base+0x1ff00 {
		return nil, errors.New("Structure de sauvegarde inconnue ou partie non chargee")
	}
	ps := read(player, 0xb0)
	count := int(read(party+4, 1)[0])
	name := hex.EncodeToString(ps[4:20])
	gender := int(ps[0x21])
	if count < 1 || count > 6 || name == "00000000000000000000000000000000" || name == "ffffffffffffffffffffffffffffffff" || gender > 1 {
		return nil, errors.New("Dresseur non initialise")
	}
	hx := func(a, n int) string { return hex.EncodeToString(read(a, n)) }
	d := &Data{Layout: layout, ContextKey: fmt.Sprintf("%x:%x:%x", root, save, base), SeenDex: []string{}, TMIds: []int{}, ItemIds: []int{}, ExtraTMIds: []int{}, Eggs: []Mon{}, PartyCount: count, Identity: hex.EncodeToString(ps[4:24]), Gender: gender, Standard: hx(ev, 0x4de), Flags: hx(0x220bca0+shift, 0x80), Regional: hx(0x220ba08+shift, 0x180), RegionalWork: hx(0x220b7c8+shift, 0x240), ExtendedWork: hx(0x220bd20+shift, 0x100), Dex: hx(0x2208f24+shift, 0x9a), Bag: map[int]int{}, Species: []int{}, Party: []Mon{}, Boxes: []Mon{}, BoxesRead: 24}
	// Vanilla Gen V live Pokédex: magic 0xBEEFCAFE, 5 bitmaps with 0x54 stride.
	// Standard species use id-1. Confirmed by A/B/C snapshots: Corboss appears
	// here before save while the extended serialized mirror still lacks it.
	d.VanillaDex = []string{}
	if u32(read(base+0x21400, 4), 0) == 0xbeefcafe {
		for i := 0; i < 5; i++ {
			d.VanillaDex = append(d.VanillaDex, hx(base+0x21408+i*0x54, 82))
		}
	}
	d.readCounters(r, base-dsBase)
	for i := 0; i < 8; i++ {
		j := 0x3f62 + i - 0x3400
		if read(0x220ba08+shift+j/8, 1)[0]&(1<<uint(j%8)) != 0 {
			d.JohtoMask |= 1 << i
		}
	}
	j := 0x352b - 0x3400
	d.JohtoLeague = read(0x220ba08+shift+j/8, 1)[0]&(1<<uint(j%8)) != 0
	d.FirstLeague = read(ev+0x35e+2400/8, 1)[0]&(1<<uint(2400%8)) != 0
	for i := 1; i <= 4; i++ {
		d.SeenDex = append(d.SeenDex, hx(0x2208f24+shift+i*0x9a, 0x9a))
	}
	// Only expose challenge masks, floor and the two records. Verify the
	// block 69 directory entry, four entries before PC block 73.
	if expanded(layout) && valid(base-0x128, 12) && valid(base+0x25800, 0x60) {
		entry := read(base-0x128, 12)
		if u32(entry, 0) == 69 && u32(entry, 4) == 0x60 && u32(entry, 8) == 0x25800 {
			d.Tower = hx(base+0x25804, 20) + hx(base+0x2581d, 1) + hx(base+0x2581f, 2)
		}
	}
	d.ExtraTM = hx(0x22081b8+shift, 0x40)
	for i := 0; i < tmCount; i++ {
		if read(0x22081b8+shift+i/8, 1)[0]&(1<<uint(i%8)) != 0 {
			d.ExtraTMIds = append(d.ExtraTMIds, 1024+i)
		}
	}
	// Native variable accessor: 0x5080..0x50BF -> 0x0220B748 + 2*(id-0x5080).
	if hx(0x2203ddc+codeShift, 14) == "0a4bcb183f2b02d809485b00f6e7" && hx(0x2203e08+codeShift, 8) == highSignature {
		d.HighWork = hx(0x220b748+shift, 0x80)
	}
	b := read(bag, 0x9ec)
	items, tms := map[int]bool{}, map[int]bool{}
	for i := 0; i < len(b); i += 4 {
		id, n := u16(b, i), u16(b, i+2)
		if id > 0 && id < 1536 && n > 0 && n <= 999 {
			d.Bag[id] += n
			if i < 0x624 {
				items[id] = true
			} else if i < 0x7d8 {
				tms[id] = true
			}
			if d.Bag[id] > 9999 {
				return nil, fmt.Errorf("Inventaire incoherent")
			}
		}
	}
	for id := range items {
		d.ItemIds = append(d.ItemIds, id)
	}
	sort.Ints(d.ItemIds)
	for id := range tms {
		d.TMIds = append(d.TMIds, id)
	}
	sort.Ints(d.TMIds)
	species := map[int]bool{}
	for i := 0; i < count; i++ {
		if m, ok := pokemon(read(party+8+i*220, 220), 0, i+1); ok {
			if m.Egg {
				d.Eggs = append(d.Eggs, m)
			} else {
				d.Party = append(d.Party, m)
				species[m.ID] = true
			}
		}
	}
	d.PartyComplete = len(d.Party)+len(d.Eggs) == count
	for _, m := range d.Party {
		if !m.BattleValid {
			d.PartyComplete = false
		}
	}
	// The live backup block directory precedes the storage buffer. Entries
	// 73..88 describe the extra 16 PC blocks (size 0xff0, stride 0x1000).
	// Verify the entire directory before trusting the extended region.
	if valid(base-0xf8, 16*12) && valid(base+0x25f00, 15*0x1000+0xff0) {
		table := read(base-0xf8, 16*12)
		ok := true
		for i := 0; i < 16; i++ {
			if u32(table, i*12) != uint32(73+i) || u32(table, i*12+4) != 0xff0 || u32(table, i*12+8) != uint32(0x25f00+i*0x1000) {
				ok = false
				break
			}
		}
		if ok {
			d.BoxesRead = 40
		}
	}
	// PC metadata stores the unlocked count, not the current box index.
	unlocked := int(read(base+0x3dd, 1)[0])
	if unlocked >= 8 && unlocked <= 40 && unlocked%8 == 0 {
		d.BoxesUnlocked = unlocked
	}
	if cached != nil && cached.BoxesRead == d.BoxesRead {
		d.Boxes = cached.Boxes
		d.InvalidBoxSlots = cached.InvalidBoxSlots
		for _, m := range cached.Eggs {
			if m.Box != 0 {
				d.Eggs = append(d.Eggs, m)
			}
		}
		for _, m := range cached.Boxes {
			species[m.ID] = true
		}
	} else {
		for box := 0; box < d.BoxesRead; box++ {
			offset := 0x400 + box*0x1000
			if box >= 24 {
				offset = 0x25f00 + (box-24)*0x1000
			}
			b := read(base+offset, 4080)
			for j := 0; j < 30; j++ {
				rec := b[j*136 : (j+1)*136]
				if m, ok := pokemon(rec, box+1, j+1); ok {
					if m.Egg {
						d.Eggs = append(d.Eggs, m)
					} else {
						d.Boxes = append(d.Boxes, m)
						species[m.ID] = true
					}
				} else if (u32(rec, 0) != 0 || u16(rec, 6) != 0) && !isEmptyPCMarker(rec) {
					d.InvalidBoxSlots++
				}
			}
		}
	}
	for id := range species {
		d.Species = append(d.Species, id)
	}
	sort.Ints(d.Species)
	d.Battle = readBattle(r, layout)
	return d, nil
}

// A changed pointer, layout signature or block directory invalidates the plan.
// All offsets below are relative to the verified DS RAM mapping. No address
// derived from a running game is followed before a full validated decode.
type ramSpan struct {
	off, n    int
	guard, pc bool
}
type ramSampler struct {
	battleFrom   int
	base         int
	ram, scratch []byte
	spans        []ramSpan
	last         *Data
}
type memoryReader interface{ readInto(uintptr, []byte) error }

func (m *ramSampler) plan(d *Data) {
	r := m.ram
	m.spans = m.spans[:0]
	add := func(off, n int, guard, pc bool) {
		if off >= 0 && off <= size-n {
			m.spans = append(m.spans, ramSpan{off, n, guard, pc})
		}
	}
	guard := func(off, n int) { add(off, n, true, false) }
	watch := func(off, n int) { add(off, n, false, false) }
	root := int(u32(r, 0x1410f4)) - dsBase
	save := int(u32(r, root+0x1c)) - dsBase
	base := int(u32(r, save+0x190)) - dsBase - 0x18400
	m.base = base
	guard(0x1410f4, 4)
	guard(root+0x1c, 4)
	guard(save+0x190, 0x20)
	guard(base-0xf8, 16*12)
	shift, code, _, checks := extensionLayout(d.Layout)
	if expanded(d.Layout) {
		for _, v := range checks {
			guard(v.offset, len(v.hex)/2)
		}
		guard(base-0x128, 12)
		watch(base+0x25800, 0x60)
	} else {
		for _, v := range sigs {
			guard(v.offset, len(v.hex)/2)
		}
		for _, v := range layoutSigs {
			guard(v.offset, len(v.hex)/2)
		}
	}
	watch(0x203ddc+code, 14)
	watch(0x203e08+code, 8)
	watch(0x2081b8+shift, 0x40)
	watch(0x208f24+shift, 5*0x9a)
	watch(0x20b748+shift, 0x700)
	watch(base+0x3dd, 1)
	add(base+0x400, 24*0x1000, false, true)
	if d.BoxesRead == 40 {
		add(base+0x25f00, 15*0x1000+0xff0, false, true)
	}
	watch(base+0x18400, 0x9ec)
	watch(base+0x18e00, 0x534)
	watch(base+0x19404, 0x20)
	watch(base+0x19424, 4)
	watch(base+0x19500, 0xa8)
	watch(base+0x1ff00, 0x4de)
	watch(base+0x21100, 0xf0)
	watch(base+0x21400, 0x1ac)
	// Keep dynamic battle spans last. A source PK5 may be inside the
	// regular party range, which must invalidate the full party first.
	m.battleFrom = len(m.spans)
	planBattle(r, d.Layout, guard, watch)
}

func (m *ramSampler) sample(p memoryReader, addr uintptr) (*Data, error) {
	if m.ram == nil {
		m.ram = make([]byte, size)
		m.scratch = make([]byte, 24*0x1000)
	}
	cached := m.last
	full := cached == nil
	changed := false
	lightOnly := true
	countersChanged, battleChanged := false, false
	if !full {
		for i, span := range m.spans {
			buf := m.scratch[:span.n]
			if err := p.readInto(addr+uintptr(span.off), buf); err != nil {
				m.last = nil
				return nil, err
			}
			old := m.ram[span.off : span.off+span.n]
			if bytes.Equal(buf, old) {
				continue
			}
			if span.guard {
				// Ignore unrelated overlays changing at the same address.
				skip := false
				for _, sig := range battleCode {
					if span.off == sig.off && !bytes.Equal(old, sig.code) && !bytes.Equal(buf, sig.code) {
						skip = true
						break
					}
				}
				if skip {
					continue
				}
				full = true
				break
			}
			if span.pc {
				cached = nil
			}
			if i >= m.battleFrom {
				battleChanged = true
			} else {
				switch span.off - m.base {
				case 0x19424, 0x19500, 0x21100:
					countersChanged = true
				default:
					lightOnly = false
				}
			}
			copy(old, buf)
			changed = true
		}
		if !full && !changed {
			return m.last, nil
		}
		if !full && lightOnly && cached != nil {
			d := *cached
			if countersChanged {
				d.readCounters(m.ram, m.base)
			}
			if battleChanged {
				d.Battle = readBattle(m.ram, d.Layout)
			}
			m.last = &d
			return m.last, nil
		}
	}
	m.last = nil
	if full {
		if err := p.readInto(addr, m.ram); err != nil {
			return nil, err
		}
		cached = nil
	}
	d, err := decodeWithPC(m.ram, cached)
	if err != nil {
		return nil, err
	}
	if full {
		m.plan(d)
	}
	m.last = d
	return d, nil
}
