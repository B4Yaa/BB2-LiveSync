package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func captureRAM(pid uint) error {
	ps, e := processes()
	if e != nil {
		return e
	}
	if pid != 0 {
		var selected []ProcInfo
		for _, p := range ps {
			if uint(p.PID) == pid {
				selected = append(selected, p)
			}
		}
		ps = selected
	}
	if len(ps) != 1 {
		return fmt.Errorf("ouvrir une seule instance d'emulateur")
	}
	p, e := attach(ps[0])
	if e != nil {
		return e
	}
	defer p.Close()
	a, e := locate(p)
	if e != nil {
		return e
	}
	r, e := p.Read(a, size)
	if e != nil {
		return e
	}
	d, e := decode(r)
	if e != nil {
		return e
	}
	b, e := p.Read(a, size)
	if e != nil {
		return e
	}
	db, e := decode(b)
	if e != nil {
		return e
	}
	if !stable(d, db) {
		return fmt.Errorf("lecture en transition, reessayer en dehors d'un combat")
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	path := filepath.Join(filepath.Dir(exe), "BB2-RAM-"+time.Now().Format("20060102-150405.000")+".bin")
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = f.Write(b)
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	fmt.Println("Capture RAM de recherche creee :", path)
	return nil
}
