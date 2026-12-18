//go:build !windows

package main

import (
 "fmt"
 "os"
 "os/exec"
 "runtime"
)
func showError(text string){fmt.Fprintln(os.Stderr,text)}
func openApp(url string, quit func()) (func(),error){
 command:="xdg-open";if runtime.GOOS=="darwin" {command="open"}
 err:=exec.Command(command,url).Start()
 return func(){},err
}
