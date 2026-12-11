//go:build windows

package main

import (
	"fmt"
	"regexp"
	"strings"
	"syscall"
	"unsafe"
)

var kernel = syscall.NewLazyDLL("kernel32.dll")
var openProcess = kernel.NewProc("OpenProcess")
var readMemory = kernel.NewProc("ReadProcessMemory")
var query = kernel.NewProc("VirtualQueryEx")
var exitCode = kernel.NewProc("GetExitCodeProcess")

type ProcInfo struct {
	PID  uint32
	Name string
}

var emuRE = regexp.MustCompile(`(?i)^(melonds|desmume)(?:[-_ ].*)?\.exe$`)

func processes() ([]ProcInfo, error) {
	h, e := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return nil, e
	}
	defer syscall.CloseHandle(h)
	var ent syscall.ProcessEntry32
	ent.Size = uint32(unsafe.Sizeof(ent))
	if e = syscall.Process32First(h, &ent); e != nil {
		return nil, e
	}
	var out []ProcInfo
	for {
		n := syscall.UTF16ToString(ent.ExeFile[:])
		if emuRE.MatchString(n) || strings.EqualFold(n, "DeSmuME_0.9.13_x64.exe") {
			out = append(out, ProcInfo{ent.ProcessID, n})
		}
		if e = syscall.Process32Next(h, &ent); e != nil {
			break
		}
	}
	return out, nil
}

type Process struct {
	h    syscall.Handle
	Info ProcInfo
}

func attach(i ProcInfo) (*Process, error) {
	h, _, e := openProcess.Call(0x410, 0, uintptr(i.PID))
	if h == 0 {
		return nil, fmt.Errorf("OpenProcess: %v", e)
	}
	return &Process{syscall.Handle(h), i}, nil
}
func (p *Process) Close() { syscall.CloseHandle(p.h) }
func (p *Process) Alive() bool {
	var code uint32
	r, _, _ := exitCode.Call(uintptr(p.h), uintptr(unsafe.Pointer(&code)))
	return r != 0 && code == 259
}
func (p *Process) Read(a uintptr, n int) ([]byte, error) {
	if n <= 0 || n > size {
		return nil, fmt.Errorf("taille invalide")
	}
	b := make([]byte, n)
	var got uintptr
	r, _, e := readMemory.Call(uintptr(p.h), a, uintptr(unsafe.Pointer(&b[0])), uintptr(n), uintptr(unsafe.Pointer(&got)))
	if r == 0 || got != uintptr(n) {
		return nil, fmt.Errorf("ReadProcessMemory: %v", e)
	}
	return b, nil
}

type mbi struct {
	Base, Allocation     uintptr
	AllocationProtect    uint32
	Partition            uint16
	_                    uint16
	Size                 uintptr
	State, Protect, Kind uint32
	_                    uint32
}

func (p *Process) Regions() ([]Region, error) {
	var out []Region
	for a := uintptr(0); a < 0x800000000000; {
		var m mbi
		r, _, _ := query.Call(uintptr(p.h), a, uintptr(unsafe.Pointer(&m)), unsafe.Sizeof(m))
		if r == 0 {
			break
		}
		end := m.Base + m.Size
		if end <= a {
			break
		}
		switch m.Protect & 0xff {
		case 2, 4, 8, 0x20, 0x40, 0x80:
			if m.State == 0x1000 && m.Protect&0x100 == 0 && m.Size >= size && (m.Kind == memPrivate || m.Kind == memMapped || (m.Kind == memImage && strings.HasPrefix(strings.ToLower(p.Info.Name), "desmume") && (m.Protect&0xff == 4 || m.Protect&0xff == 8))) {
				out = append(out, Region{m.Base, m.Size, m.Kind})
			}
		}
		a = end
	}
	return out, nil
}
