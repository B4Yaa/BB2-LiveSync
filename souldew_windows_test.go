package main

import "testing"

func TestSoulDewSelection(t *testing.T) {
	hosts := []ProcInfo{{7, "retrohost.exe"}, {9, "retrohost.exe"}}
	ds := func(pid uint32) bool { return pid == 9 }
	if len(addSoulDewHosts(nil, hosts, false, ds)) != 0 { t.Fatal("missing SoulDew") }
	got := addSoulDewHosts(nil, hosts, true, ds)
	if len(got) != 1 || got[0].PID != 9 { t.Fatal(got) }
	both := addSoulDewHosts([]ProcInfo{{8,"melonDS.exe"}}, hosts, true, ds)
	if len(selectProcesses(both, 0)) != 2 { t.Fatal("ambiguous hosts must remain visible") }
	if len(addSoulDewHosts(nil, hosts, true, func(uint32)bool{return false})) != 0 { t.Fatal("non DS core") }
}
