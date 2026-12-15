package main

import (
	"encoding/binary"
	"testing"
)

func makeEmptyPCMarkerForTest() []byte {
	r := make([]byte, 136)
	binary.LittleEndian.PutUint16(r[4:], 4)
	binary.LittleEndian.PutUint16(r[6:], 3)
	seed := uint32(3)
	for i := 0; i < 64; i++ {
		seed = seed*0x41c64e6d + 0x6073
		w := uint16(0)
		if i == 46 {
			w = 3
		}
		binary.LittleEndian.PutUint16(r[8+2*i:], w^uint16(seed>>16))
	}
	return r
}

func TestEmptyPCMarkerExact(t *testing.T) {
	r := makeEmptyPCMarkerForTest()
	if !isEmptyPCMarker(r) {
		t.Fatal("exact empty marker rejected")
	}
	if isEmptyPCMarker(nil) || isEmptyPCMarker(r[:135]) || isEmptyPCMarker(append(r, 0)) || isEmptyPCMarker(make([]byte, 136)) {
		t.Fatal("non-marker accepted")
	}
	// Every possible one-bit mutation of every byte must fail closed.
	for i := range r {
		for bit := uint(0); bit < 8; bit++ {
			r[i] ^= 1 << bit
			if isEmptyPCMarker(r) {
				t.Fatalf("corrupt record accepted: %d:%d", i, bit)
			}
			r[i] ^= 1 << bit
		}
	}
}
