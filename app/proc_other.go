//go:build !windows

package main

import (
	"errors"
	"os/exec"
	"syscall"
)

func initJob()             {}
func hideProc(c *exec.Cmd) {}
func openTerminalWindows(folder, oc, cfg string) error {
	return errors.New("nur unter Windows")
}
func winShell(command string) *exec.Cmd { return exec.Command("sh", "-c", command) }

func prepTree(c *exec.Cmd) {
	if c.SysProcAttr == nil {
		c.SysProcAttr = &syscall.SysProcAttr{}
	}
	c.SysProcAttr.Setpgid = true
}

func killTree(c *exec.Cmd) {
	if c.Process == nil {
		return
	}
	if syscall.Kill(-c.Process.Pid, syscall.SIGKILL) != nil {
		c.Process.Kill()
	}
}
