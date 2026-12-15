package main

import "encoding/binary"

// isEmptyPCMarker recognizes the exact encrypted non-Pokemon record seen in
// BB2's extended PC storage (species 0, sanity 4, checksum 3, word 46 = 3).
// Never accept other species-zero records, bad checksums, or corrupt Pokemon.
// This is an empty-storage exception only, not a relaxation of pokemon().
func isEmptyPCMarker(rec []byte) bool {
	if len(rec) != 136 || binary.LittleEndian.Uint32(rec[:4]) != 0 ||
		binary.LittleEndian.Uint16(rec[4:6]) != 4 || binary.LittleEndian.Uint16(rec[6:8]) != 3 {
		return false
	}
	seed := uint32(3)
	for i := 0; i < 64; i++ {
		seed = seed*0x41c64e6d + 0x6073
		word := binary.LittleEndian.Uint16(rec[8+i*2:]) ^ uint16(seed>>16)
		var expected uint16
		if i == 46 {
			expected = 3
		}
		if word != expected {
			return false
		}
	}
	return true
}
