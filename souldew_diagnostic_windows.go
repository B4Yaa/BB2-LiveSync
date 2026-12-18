//go:build souldewdiagnostic

// Standalone console diagnostic. Build with the file list in build-souldew.cmd.
package main

import (
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "syscall"
 "time"
 "unsafe"
)

type moduleEntry struct {
 Size, ID, PID, Global, Local uint32
 Base uintptr
 Length uint32
 Handle uintptr
 Name [256]uint16
 Path [260]uint16
}

func melon(pid uint32) (bool, bool) {
 h,e:=syscall.CreateToolhelp32Snapshot(8|16,pid)
 if e!=nil{return false,false}
 defer syscall.CloseHandle(h)
 var m moduleEntry
 m.Size=uint32(unsafe.Sizeof(m))
 first,next:=kernel.NewProc("Module32FirstW"),kernel.NewProc("Module32NextW")
 for f:=first;;f=next {
  ok,_,err:=f.Call(uintptr(h),uintptr(unsafe.Pointer(&m)))
  if ok==0{return false,err==syscall.Errno(18)}
  if strings.EqualFold(syscall.UTF16ToString(m.Name[:]),"melondsds_libretro.dll"){return true,true}
 }
}

func probe(out *strings.Builder) string {
 h,e:=syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS,0)
 if e!=nil{return "PROCESS_LIST_ERROR"}
 defer syscall.CloseHandle(h)
 var ent syscall.ProcessEntry32
 ent.Size=uint32(unsafe.Sizeof(ent))
 var hosts []uint32
 app:=false
 for e=syscall.Process32First(h,&ent);e==nil;e=syscall.Process32Next(h,&ent){
  n:=strings.ToLower(syscall.UTF16ToString(ent.ExeFile[:]))
  if n=="souldew.exe"{app=true}
  if n=="retrohost.exe"{hosts=append(hosts,ent.ProcessID)}
 }
 fmt.Fprintf(out,"SoulDew: %t\r\nretrohost: %d\r\n",app,len(hosts))
 if !app{return "NO_SOULDEW"}
 if len(hosts)!=1{return "NEED_ONE_RETROHOST"}
 p,e:=attach(ProcInfo{hosts[0],"retrohost.exe"})
 if e!=nil{return "READ_ACCESS_FAILED"}
 defer p.Close()
 ok,checked:=melon(hosts[0])
 if !checked{return "MODULE_CHECK_FAILED"}
 if !ok{return "NO_MELONDS_CORE"}
 fmt.Fprint(out,"melondsds_libretro.dll: OK\r\n")
 addr,e:=locate(p)
 if e!=nil {
  if strings.Contains(e.Error(),"ambiguite"){return "MULTIPLE_RAM_COPIES"}
  if strings.Contains(e.Error(),"initialisee"){return "ROM_FOUND_SAVE_NOT_READY"}
  return "RAM_NOT_FOUND"
 }
 fmt.Println("BB2 reconnu. Marchez maintenant pendant 15 secondes.")
 var prev *Data
 valid,pairs,party,pc,dex,clock:=0,0,0,0,0,0
 changed:=false
 for i:=0;i<30;i++ {
  if i>0 {time.Sleep(500*time.Millisecond)}
  if !p.Alive(){return "GAME_CLOSED"}
  b,err:=p.Read(addr,size)
  if err!=nil{continue}
  d,err:=decode(b)
  if err!=nil{continue}
  valid++
  if prev!=nil {
   if prev.Identity!=d.Identity || prev.Layout!=d.Layout{return "SESSION_CHANGED"}
   if prev.Position!=d.Position{changed=true}
   if prev.PlaySeconds!=d.PlaySeconds{clock++}
  }else{
   fmt.Fprintf(out,"Layout: %s\r\n",d.Layout)
  }
  prev=d
  if d.PartyComplete{party++}
  if d.BoxesRead==40 && d.InvalidBoxSlots==0{pc++}
  if len(d.VanillaDex)==5{dex++}
  b,err=p.Read(addr,size)
  if err==nil {
   x,err:=decode(b)
   if err==nil && x.Identity==d.Identity && x.Layout==d.Layout && x.ContextKey==d.ContextKey && x.Standard==d.Standard && x.Regional==d.Regional && x.Flags==d.Flags && x.PartyCount==d.PartyCount{pairs++}
  }
 }
 fmt.Fprintf(out,"Decoded: %d/30\r\nConsistent event pairs: %d/30\r\nParty valid: %d/30\r\nPC 40 valid: %d/30\r\nDex signature: %d/30\r\nPosition block changed: %t\r\nClock transitions: %d\r\n",valid,pairs,party,pc,dex,changed,clock)
 if valid<28 || pairs<25 || party<28 || pc<28 || dex<28{return "PARTIAL"}
 if !changed && clock==0{return "STATIC_RECHECK"}
 return "LIVE_CANDIDATE"
}

func main(){
 fmt.Println("BB2 - SoulDew Diagnostic V1 | Windows x64")
 fmt.Println("Chargez une seule partie BB2 dans SoulDew. Restez hors combat.")
 fmt.Println("Lecture seule du jeu. Aucun envoi. Entree pour tester, fermez pour annuler.")
 var input string
 fmt.Scanln(&input)
 var log strings.Builder
 log.WriteString("BB2 SoulDew Diagnostic V1\r\n")
 result:=probe(&log)
 fmt.Fprintf(&log,"Result: %s\r\n",result)
 fmt.Println(log.String())
 exe,err:=os.Executable()
 if err==nil {
  name:="BB2-SoulDew-"+time.Now().Format("20060102-150405")+".txt"
  err=os.WriteFile(filepath.Join(filepath.Dir(exe),name),[]byte(log.String()),0600)
  if err==nil{fmt.Println("Rapport a cote de cet executable :",name)}
 }
 if err!=nil{fmt.Println("Ecriture impossible. Faites une capture du resultat.")}
 fmt.Println("Entree pour fermer.")
 fmt.Scanln(&input)
}
