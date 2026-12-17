//go:build !windows

package main

import (
	"fmt"
	"os/exec"
)

func fatal(s string)  { fmt.Println(s) }
func launch(u string) { exec.Command("xdg-open", u).Start() }

func desktop(u string) {}
func wifiSSID() string { return "?" }

func activateExisting() bool { return false }

func openNativeWidget() {}
