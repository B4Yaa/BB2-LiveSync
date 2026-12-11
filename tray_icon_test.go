package main

import (
	"encoding/binary"
	"testing"
)

func TestTrayIconResource(t *testing.T) {
	b, err := assets.ReadFile("assets/tray.ico")
	if err != nil {
		t.Fatal(err)
	}
	if len(b) < 22 || binary.LittleEndian.Uint16(b[2:4]) != 1 || binary.LittleEndian.Uint16(b[4:6]) != 1 {
		t.Fatal("invalid ICO header")
	}
	n, off := int(binary.LittleEndian.Uint32(b[14:18])), int(binary.LittleEndian.Uint32(b[18:22]))
	if off < 22 || n < 40 || off+n != len(b) {
		t.Fatal("invalid resource bounds")
	}
	d := b[off:]
	if binary.LittleEndian.Uint32(d) != 40 || binary.LittleEndian.Uint32(d[4:]) != 32 || binary.LittleEndian.Uint32(d[8:]) != 64 || binary.LittleEndian.Uint16(d[14:]) != 32 {
		t.Fatal("unexpected DIB format")
	}
	if len(d) != 40+32*32*4+32*4 {
		t.Fatal("missing icon bitmap or mask")
	}
}
