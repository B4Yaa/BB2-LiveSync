package main

import (
	"encoding/binary"
	"encoding/hex"
	"os"
	"testing"
)

type memory111 []byte

func (r memory111) readInto(a uintptr, b []byte) error { copy(b, r[a:]); return nil }

func Test111MappedProfile(t *testing.T) {
	r := make(memory111, size)
	// Optional input contains ARM9 after autoload and overlay 167, without a save.
	if path := os.Getenv("BB2_TEST_111_MAPPED"); path != "" {
		b, err := os.ReadFile(path)
		if err != nil || len(b) != size || !battleLoaded(b) {
			t.Fatalf("battle overlay mismatch: %v", err)
		}
		copy(r, b)
	} else {
		for _, s := range sigs111 {
			b, err := hex.DecodeString(s.hex)
			if err != nil {
				t.Fatal(err)
			}
			copy(r[s.offset:], b)
		}
		copy(r[0x204614:], []byte{10, 75, 203, 24, 63, 43, 2, 216, 9, 72, 91, 0, 246, 231})
		copy(r[0x204640:], []byte{128, 175, 255, 255, 28, 193, 32, 2})
	}
	if nativeLayout(r) != layout111 {
		t.Fatal("1.1.1 not recognized")
	}
	for _, s := range sigs111 {
		r[s.offset] ^= 1
		if nativeLayout(r) != "" {
			t.Fatal("modified signature accepted")
		}
		r[s.offset] ^= 1
	}
	const root, save, base = 0x270000, 0x270100, 0x280000
	put := func(at, v int) { binary.LittleEndian.PutUint32(r[at:], uint32(v)) }
	put(0x1410f4, dsBase+root)
	put(root+0x1c, dsBase+save)
	for i, o := range map[int]int{0x190: 0x18400, 0x194: 0x18e00, 0x198: 0x19400, 0x1ac: 0x1ff00} {
		put(save+i, dsBase+base+o)
	}
	r[base+0x18e04] = 1
	r[base+0x19404] = 'A'
	put(base-0x128, 69)
	put(base-0x124, 0x60)
	put(base-0x120, 0x25800)
	r[base+0x25804] = 5
	r[0x208b8c+12] = 0xfc
	r[0x20c11c+20] = 1
	r[0x20c674+22] = 16
	r[0x2098f8] = 1
	r[0x20c3dc] = 4
	r[0x20c19c] = 8
	r[0x20c6f4] = 2
	address := uintptr(0x10000000)
	if a, err := locate(fake{{Region{address, size, memPrivate}, r}}); err != nil || a != address {
		t.Fatalf("locate %x %v", a, err)
	}
	var m ramSampler
	d, err := m.sample(r, 0)
	if err != nil {
		t.Fatal(err)
	}
	if d.Layout != layout111 || len(d.ExtraTMIds) != 1 || d.ExtraTMIds[0] != 1122 || len(d.HighWork) != 256 || d.HighWork[40:42] != "01" || d.Flags[44:46] != "10" || d.Dex[:2] != "01" || d.Regional[:2] != "04" || d.RegionalWork[:2] != "08" || d.ExtendedWork[:2] != "02" || d.Tower[:2] != "05" {
		t.Fatal("1.1.1 extension read")
	}
	r[0x208b8c+12] = 0
	r[0x20c674+22] = 0
	d, err = m.sample(r, 0)
	if err != nil || len(d.ExtraTMIds) != 0 || d.Flags[44:46] != "00" {
		t.Fatal("stale 1.1.1 sample")
	}
}
