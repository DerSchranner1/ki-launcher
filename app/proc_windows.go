//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"unsafe"
)

var (
	k32                          = syscall.NewLazyDLL("kernel32.dll")
	procCreateJobObject          = k32.NewProc("CreateJobObjectW")
	procSetInformationJobObject  = k32.NewProc("SetInformationJobObject")
	procAssignProcessToJobObject = k32.NewProc("AssignProcessToJobObject")
	procGetCurrentProcess        = k32.NewProc("GetCurrentProcess")
)

type ioCounters struct{ a, b, c, d, e, f uint64 }
type jobBasicLimit struct {
	PerProcessUserTimeLimit int64
	PerJobUserTimeLimit     int64
	LimitFlags              uint32
	MinimumWorkingSetSize   uintptr
	MaximumWorkingSetSize   uintptr
	ActiveProcessLimit      uint32
	Affinity                uintptr
	PriorityClass           uint32
	SchedulingClass         uint32
}
type jobExtLimit struct {
	Basic                 jobBasicLimit
	IoInfo                ioCounters
	ProcessMemoryLimit    uintptr
	JobMemoryLimit        uintptr
	PeakProcessMemoryUsed uintptr
	PeakJobMemoryUsed     uintptr
}

// initJob hängt die KI-Zentrale an ein Job-Objekt. Wird das Fenster geschlossen,
// beendet Windows damit auch llama-server, statt es im Hintergrund weiterlaufen zu lassen.
func initJob() {
	h, _, _ := procCreateJobObject.Call(0, 0)
	if h == 0 {
		return
	}
	var info jobExtLimit
	info.Basic.LimitFlags = 0x2000 | 0x800 // KILL_ON_JOB_CLOSE | BREAKAWAY_OK
	procSetInformationJobObject.Call(h, 9, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info))
	self, _, _ := procGetCurrentProcess.Call()
	procAssignProcessToJobObject.Call(h, self)
}

func hideProc(c *exec.Cmd) {
	if c.SysProcAttr == nil {
		c.SysProcAttr = &syscall.SysProcAttr{}
	}
	c.SysProcAttr.HideWindow = true
	c.SysProcAttr.CreationFlags |= 0x08000000 // CREATE_NO_WINDOW
}

// openTerminalWindows öffnet ein neues Konsolenfenster im Projektordner und startet OpenCode.
// Das Fenster löst sich vom Job, damit es beim Schließen der KI-Zentrale nicht hart beendet wird.
func openTerminalWindows(folder, oc, cfg string) error {
	cmd := os.Getenv("ComSpec")
	if cmd == "" {
		cmd = `C:\Windows\System32\cmd.exe`
	}
	c := exec.Command(cmd)
	c.SysProcAttr = &syscall.SysProcAttr{
		CmdLine:       `cmd.exe /c start "KI-Zentrale Agent" /D "` + folder + `" cmd /k "` + oc + `"`,
		HideWindow:    true,
		CreationFlags: 0x01000000 | 0x08000000, // CREATE_BREAKAWAY_FROM_JOB | CREATE_NO_WINDOW
	}
	c.Env = append(os.Environ(), "OPENCODE_CONFIG="+cfg)
	if err := c.Start(); err != nil {
		// Manche Umgebungen erlauben kein Lösen vom Job
		c = exec.Command(cmd)
		c.SysProcAttr = &syscall.SysProcAttr{CmdLine: `cmd.exe /c start "KI-Zentrale Agent" /D "` + folder + `" cmd /k "` + oc + `"`, HideWindow: true, CreationFlags: 0x08000000}
		c.Env = append(os.Environ(), "OPENCODE_CONFIG="+cfg)
		return c.Start()
	}
	return nil
}

// winShell führt einen Befehl über cmd.exe aus, mit genau der Zeichenkette, die das Modell geschrieben hat.
func winShell(command string) *exec.Cmd {
	cmd := os.Getenv("ComSpec")
	if cmd == "" {
		cmd = `C:\Windows\System32\cmd.exe`
	}
	c := exec.Command(cmd)
	c.SysProcAttr = &syscall.SysProcAttr{
		CmdLine:       `cmd.exe /d /s /c "chcp 65001 >nul 2>&1 & ` + command + `"`,
		HideWindow:    true,
		CreationFlags: 0x08000000 | 0x00000200, // CREATE_NO_WINDOW | CREATE_NEW_PROCESS_GROUP
	}
	return c
}

func prepTree(c *exec.Cmd) {}

func killTree(c *exec.Cmd) {
	if c.Process == nil {
		return
	}
	k := exec.Command("taskkill", "/T", "/F", "/PID", fmt.Sprint(c.Process.Pid))
	hideProc(k)
	if k.Run() != nil {
		c.Process.Kill()
	}
}
