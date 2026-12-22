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
	var out, hosts []ProcInfo
	var soulDew bool
	for {
		n := syscall.UTF16ToString(ent.ExeFile[:])
		if strings.EqualFold(n, "souldew.exe") {
			soulDew = true
		} else if strings.EqualFold(n, "retrohost.exe") {
			hosts = append(hosts, ProcInfo{ent.ProcessID, n})
		} else if emuRE.MatchString(n) || strings.EqualFold(n, "DeSmuME_0.9.13_x64.exe") {
			out = append(out, ProcInfo{ent.ProcessID, n})
		}
		if e = syscall.Process32Next(h, &ent); e != nil {
			break
		}
	}
	return addSoulDewHosts(out, hosts, soulDew, hasMelonDSCore), nil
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
	if err := p.readInto(a, b); err != nil {
		return nil, err
	}
	return b, nil
}
func (p *Process) readInto(a uintptr, b []byte) error {
	n := len(b)
	var got uintptr
	r, _, e := readMemory.Call(uintptr(p.h), a, uintptr(unsafe.Pointer(&b[0])), uintptr(n), uintptr(unsafe.Pointer(&got)))
	if r == 0 || got != uintptr(n) {
		return fmt.Errorf("ReadProcessMemory: %v", e)
	}
	return nil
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

func addSoulDewHosts(out, hosts []ProcInfo, running bool, check func(uint32) bool) []ProcInfo {
	if running {
		for _, host := range hosts {
			if check(host.PID) {
				out = append(out, host)
			}
		}
	}
	return out
}

type moduleEntry struct {
	Size, ID, PID, Global, Local uint32
	Base                         uintptr
	Length                       uint32
	Handle                       uintptr
	Name                         [256]uint16
	Path                         [260]uint16
}

// retrohost can also run other consoles. Require the same DS module as the diagnostic.
func hasMelonDSCore(pid uint32) bool {
	const modules = 0x08 | 0x10
	h, err := syscall.CreateToolhelp32Snapshot(modules, pid)
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(h)
	var m moduleEntry
	m.Size = uint32(unsafe.Sizeof(m))
	first, next := kernel.NewProc("Module32FirstW"), kernel.NewProc("Module32NextW")
	for f := first; ; f = next {
		ok, _, _ := f.Call(uintptr(h), uintptr(unsafe.Pointer(&m)))
		if ok == 0 {
			return false
		}
		if strings.EqualFold(syscall.UTF16ToString(m.Name[:]), "melondsds_libretro.dll") {
			return true
		}
	}
}
