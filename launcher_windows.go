//go:build windows

package main

import (
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "syscall"
 "time"
 "unsafe"
)
func showError(text string) {
 title,_:=syscall.UTF16PtrFromString("MASK Desktop")
 msg,_:=syscall.UTF16PtrFromString(text)
 syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0,uintptr(unsafe.Pointer(msg)),uintptr(unsafe.Pointer(title)),0x10)
}
func openApp(url string, quit func()) (func(),error) {
 for _,base:=range []string{os.Getenv("ProgramFiles(x86)"),os.Getenv("ProgramFiles"),os.Getenv("LOCALAPPDATA")} {
  if base=="" {continue}
  edge:=filepath.Join(base,"Microsoft","Edge","Application","msedge.exe")
  if _,err:=os.Stat(edge);err!=nil {continue}
  profile,err:=os.MkdirTemp("","mask-edge-");if err!=nil {return nil,err}
  cmd:=exec.Command(edge,"--app="+url,"--user-data-dir="+profile,"--no-first-run","--no-default-browser-check")
  if err:=cmd.Start();err!=nil {os.RemoveAll(profile);continue}
  go func(){start:=time.Now();_ = cmd.Wait(); if time.Since(start)>3*time.Second {quit()}}()
  return func(){_ = os.RemoveAll(profile)},nil
 }
 if err:=exec.Command("rundll32.exe","url.dll,FileProtocolHandler",url).Start();err!=nil{return nil,fmt.Errorf("Không mở được trình duyệt: %w",err)}
 return func(){},nil
}
