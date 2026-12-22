//go:build !windows

package main

import "errors"

type ProcInfo struct {
	PID  uint32
	Name string
}
type Process struct{ Info ProcInfo }

func processes() ([]ProcInfo, error) {
	return nil, errors.New("Lecture de processus Windows uniquement")
}
func attach(i ProcInfo) (*Process, error) { return nil, errors.New("Windows uniquement") }
func (p *Process) Close()                 {}
func (p *Process) Alive() bool            { return false }
func (p *Process) Read(a uintptr, n int) ([]byte, error) {
	return nil, errors.New("Windows uniquement")
}
func (p *Process) Regions() ([]Region, error) { return nil, errors.New("Windows uniquement") }

func (p *Process) readInto(a uintptr, b []byte) error { return errors.New("Windows uniquement") }
