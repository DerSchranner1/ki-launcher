//go:build !windows

package main

import (
	"errors"
	"os/exec"
)

func initJob()                                     {}
func hideProc(c *exec.Cmd)                         {}
func openTerminalWindows(folder, cfg string) error { return errors.New("nur unter Windows") }
