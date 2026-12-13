package main

import (
	"bytes"
	"encoding/hex"
	"os"
	"reflect"
	"testing"
)

func TestDualNativeProfiles(t *testing.T) {
	for _, c := range []struct {
		env, layout string
		off, count  int
	}{{"BB2_TEST_RAM", layout1010, 0x2081b8, 24}, {"BB2_TEST_110_RAM", layout110, 0x2088cc, 99}, {"BB2_TEST_110_RAM2", layout110, 0x2088cc, 99}} {
		t.Run(c.env, func(t *testing.T) {
			path := os.Getenv(c.env)
			if path == "" {
				t.Skip("fixture absent")
			}
			r, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			d, e := decode(r)
			if e != nil || d.Layout != c.layout {
				t.Fatalf("layout: %v", e)
			}
			if d.UnovaMask != 255 || d.JohtoMask != 255 || !d.PartyComplete || d.BoxesRead != 40 {
				t.Fatal("incomplete progression")
			}
			if c.layout == layout110 {
				f, _ := hex.DecodeString(d.Flags)
				h, _ := hex.DecodeString(d.HighWork)
				if f[(12468-12288)/8]&(1<<((12468-12288)%8)) == 0 || len(h) != 128 || u16(h, 20) != 1 {
					t.Fatal("new event mismatch")
				}
				if !containsTM(d.ExtraTMIds, 1112) {
					t.Fatal("missing TM184")
				}
			}
			// Each legal TM bit is independently verified, with padding/old spare bits excluded.
			q := bytes.Clone(r)
			clear(q[c.off : c.off+0x40])
			for i := 0; i < c.count; i++ {
				q[c.off+i/8] |= 1 << uint(i%8)
				x, e := decode(q)
				if e != nil || len(x.ExtraTMIds) != 1 || x.ExtraTMIds[0] != 1024+i {
					t.Fatalf("bit %d: %v", i, e)
				}
				q[c.off+i/8] = 0
			}
			for i := 0; i < 512; i++ {
				q[c.off+i/8] |= 1 << uint(i%8)
			}
			x, e := decode(q)
			if e != nil || len(x.ExtraTMIds) != c.count {
				t.Fatal("bitmap boundary")
			}
			want := make([]int, c.count)
			for i := range want {
				want[i] = 1024 + i
			}
			if !reflect.DeepEqual(x.ExtraTMIds, want) {
				t.Fatal("bitmap mapping")
			}
			if resetReason(x, d) == "" {
				t.Fatal("rollback missed")
			}
			addr := uintptr(0x1000000000)
			mapped := append(bytes.Clone(r), make([]byte, 0x1000000-size)...)
			for _, m := range []block{{Region{addr, uintptr(len(mapped)), memMapped}, mapped}, {Region{addr, uintptr(len(r) + 32), memPrivate}, append(make([]byte, 32), r...)}, {Region{addr, uintptr(len(r) + 0x300000), memImage}, append(make([]byte, 0x300000), r...)}} {
				got, e := locate(fake{m})
				if e != nil || got != addr+m.r.Size-uintptr(len(r)) && m.r.Kind != memMapped || m.r.Kind == memMapped && got != addr {
					t.Fatalf("locator: %x %v", got, e)
				}
			}
			bad := bytes.Clone(r)
			bad[0x1924c] ^= 1
			if _, e = decode(bad); e == nil {
				t.Fatal("unknown signature accepted")
			}
		})
	}
}
func containsTM(ids []int, id int) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}
