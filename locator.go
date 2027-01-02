package main

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
)

const memMapped = 0x40000
const memPrivate = 0x20000
const memImage = 0x1000000

type Region struct {
	Base, Size uintptr
	Kind       uint32
}
type Reader interface {
	Read(uintptr, int) ([]byte, error)
	Regions() ([]Region, error)
}

func locate(p Reader) (uintptr, error) {
	rs, e := p.Regions()
	if e != nil {
		return 0, e
	}
	oldSig, _ := hex.DecodeString(sigs[0].hex)
	newSig, _ := hex.DecodeString(sigs110[0].hex)
	sig111, _ := hex.DecodeString(sigs111[0].hex)
	signatures := [][]byte{oldSig, newSig, sig111}
	for tier := 0; tier < 3; tier++ {
		var found []uintptr
		recognized := false
		for _, r := range rs {
			if tier == 0 && (r.Kind != memMapped || r.Size < 0x1000000) || tier == 1 && (r.Kind != memImage || r.Size < size) || tier == 2 && (r.Kind != memPrivate || r.Size < size) {
				continue
			}
			limit := r.Size
			if tier != 1 && limit > 0x200000 {
				limit = 0x200000
			}
			if limit > 0x4000000 {
				limit = 0x4000000
			}
			// Scan image-backed writable regions in overlapping chunks (DeSmuME static MMU).
			for offset := uintptr(0); offset < limit; offset += 0x200000 {
				n := int(limit - offset)
				if n > 0x200000+len(oldSig)-1 {
					n = 0x200000 + len(oldSig) - 1
				}
				head, e := p.Read(r.Base+offset, n)
				if e != nil {
					continue
				}
				for _, sig := range signatures {
					for start := 0; start < len(head); {
						hit := bytes.Index(head[start:], sig)
						if hit < 0 {
							break
						}
						hit += start
						start = hit + 1
						if hit >= 0x200000 || offset+uintptr(hit) < uintptr(sigs[0].offset) {
							continue
						}
						a := r.Base + offset + uintptr(hit) - uintptr(sigs[0].offset)
						if a%4 != 0 || a-r.Base > r.Size-size || tier == 0 && a != r.Base {
							continue
						}
						ram, e := p.Read(a, size)
						if e != nil || nativeLayout(ram) == "" {
							continue
						}
						recognized = true
						if _, e = decode(ram); e == nil {
							found = append(found, a)
						}
					}
				}
			}
		}
		if len(found) > 1 {
			return 0, fmt.Errorf("%d bases RAM candidates : ambiguite", len(found))
		}
		if len(found) == 1 {
			return found[0], nil
		}
		if recognized {
			return 0, errors.New("ROM reconnue mais partie non initialisee")
		}
	}
	return 0, errors.New("RAM BB2 introuvable : charger une partie BB2 1.0.10, 1.1.0 ou 1.1.1 compatible")
}
