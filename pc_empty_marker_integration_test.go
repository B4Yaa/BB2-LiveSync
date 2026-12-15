package main

import (
	"os"
	"testing"
)

func TestLivingDexLiveCapture(t *testing.T) {
	path := os.Getenv("BB2_LIVING_RAM")
	if path == "" {
		t.Skip("set BB2_LIVING_RAM to the private 2026-12-15 capture")
	}
	r, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	d, err := decode(r)
	if err != nil {
		t.Fatal(err)
	}
	if d.BoxesRead != 40 || !d.PartyComplete || d.InvalidBoxSlots != 0 || len(d.Boxes) != 778 || len(d.Party) != 6 || len(d.Species) != 741 {
		t.Fatalf("unexpected capture: boxes read=%d complete=%t invalid=%d PC=%d team=%d species=%d", d.BoxesRead, d.PartyComplete, d.InvalidBoxSlots, len(d.Boxes), len(d.Party), len(d.Species))
	}
	// Flip one bit in the known marker in a private in-memory copy only.
	// All other records are intact, but the corrupted marker must be rejected.
	bad := append([]byte(nil), r...)
	bad[0x270494+8] ^= 1
	d, err = decode(bad)
	if err != nil {
		t.Fatal(err)
	}
	if d.InvalidBoxSlots != 1 || len(d.Boxes) != 778 || len(d.Species) != 741 {
		t.Fatal("corruption not detected or valid records changed")
	}
}
