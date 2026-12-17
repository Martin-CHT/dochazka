package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

func fatal(s string) {
	p, _ := syscall.UTF16PtrFromString(s)
	t, _ := syscall.UTF16PtrFromString("Docházka")
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(t)), 0x10)
}
func launch(u string) {
	if h := call(user32, "FindWindowW", 0, u16("Docházka 2.1")); h != 0 {
		call(user32, "ShowWindow", h, 9)
		call(user32, "SetForegroundWindow", h)
		return
	}

	for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
		p := filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe")
		if _, e := os.Stat(p); e == nil {
			if exec.Command(p, "--app="+u, "--window-size=1320,900").Start() == nil {
				return
			}
		}
	}
	p, _ := syscall.UTF16PtrFromString(u)
	verb, _ := syscall.UTF16PtrFromString("open")
	r, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(p)), 0, 0, 1)
	if r <= 32 {
		fatal("Nelze otevřít prohlížeč. Ukončete proces a ověřte instalaci Edge.")
	}
}
