// KI-Start: waehlt anhand des freien RAMs ein lokales Coding-Modell und startet OpenCode.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type modell struct {
	Name     string
	Profil   string
	BedarfGB float64
	Weg      string // "ollama" oder "llama"
	Tag      string // Ollama-Tag oder Hugging-Face-Quelle
}

var modelle = []modell{
	{"Qwen4-35B-A3B (IQ4_XS)", "Smart", 23, "llama", "unsloth/Qwen4-35B-A3B-GGUF:UD-IQ4_XS"},
	{"gpt-oss-20b", "Schnell", 15, "ollama", "gpt-oss:20b"},
	{"Qwen3.5-9B", "Notfall", 8, "ollama", "qwen3.5:9b"},
}

const reserveGB = 3.0

type memStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

func speicher() (gesamt, frei float64) {
	k := syscall.NewLazyDLL("kernel32.dll")
	p := k.NewProc("GlobalMemoryStatusEx")
	var m memStatusEx
	m.Length = uint32(unsafe.Sizeof(m))
	r, _, _ := p.Call(uintptr(unsafe.Pointer(&m)))
	if r == 0 {
		return 0, 0
	}
	gb := float64(1 << 30)
	return float64(m.TotalPhys) / gb, float64(m.AvailPhys) / gb
}

func vorhanden(cmd string) bool {
	_, err := exec.LookPath(cmd)
	return err == nil
}

func run(name string, args ...string) error {
	c := exec.Command(name, args...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}

var eingabe = bufio.NewReader(os.Stdin)

func frage(t string) string {
	fmt.Print(t)
	s, _ := eingabe.ReadString('\n')
	return strings.TrimSpace(strings.ToLower(s))
}

func ende(code int) {
	frage("\nEnter zum Beenden ...")
	os.Exit(code)
}

func main() {
	fmt.Println("=== KI-Start: lokale KI fuers Coding ===")
	gesamt, frei := speicher()
	fmt.Printf("RAM: %.1f GB gesamt, %.1f GB gerade frei\n\n", gesamt, frei)
	nutzbar := frei - reserveGB

	empf := -1
	for i, m := range modelle {
		ok := "passt"
		if m.BedarfGB > nutzbar {
			ok = "zu wenig RAM frei"
		} else if empf < 0 {
			empf = i
		}
		fmt.Printf("  [%d] %-8s %-24s ca. %2.0f GB  -> %s\n", i+1, m.Profil, m.Name, m.BedarfGB, ok)
	}
	if empf < 0 {
		fmt.Println("\nZu wenig freier RAM. Browser und andere Programme schliessen, dann neu starten.")
		ende(1)
	}
	fmt.Printf("\nEmpfehlung: [%d] %s\n", empf+1, modelle[empf].Name)
	a := frage("Enter = Empfehlung, oder Nummer waehlen: ")
	wahl := empf
	if a != "" {
		var n int
		if _, err := fmt.Sscan(a, &n); err == nil && n >= 1 && n <= len(modelle) {
			wahl = n - 1
		}
	}
	m := modelle[wahl]
	if m.BedarfGB > nutzbar {
		if frage("Achtung: Windows lagert dann auf die SSD aus, das wird sehr langsam. Trotzdem? (j/n) ") != "j" {
			ende(1)
		}
	}

	if !vorhanden("opencode") {
		fmt.Println("OpenCode fehlt. Installer: https://opencode.ai")
		ende(1)
	}

	if m.Weg == "ollama" {
		if !vorhanden("ollama") {
			fmt.Println("Ollama fehlt. Installieren mit: winget install Ollama.Ollama")
			ende(1)
		}
		run("ollama", "pull", m.Tag)
		run("ollama", "launch", "opencode", "--model", m.Tag)
		ende(0)
	}

	if !vorhanden("llama-server") {
		fmt.Println("llama.cpp fehlt. Installieren mit: winget install llama.cpp")
		ende(1)
	}
	schreibeConfig(m.Name)
	fmt.Println("Starte llama-server (beim ersten Mal ca. 20 GB Download) ...")
	srv := exec.Command("llama-server", "-hf", m.Tag, "--load-mode", "mmap", "--lazy-mode", "on",
		"-ot", "per_layer_token_embd=CPU", "-c", "32768", "--host", "127.0.0.1", "--port", "8080")
	srv.Stdout, srv.Stderr = os.Stdout, os.Stderr
	if err := srv.Start(); err != nil {
		fmt.Println("Konnte llama-server nicht starten:", err)
		ende(1)
	}
	defer srv.Process.Kill()

	fmt.Println("Warte, bis das Modell geladen ist ...")
	bereit := false
	for i := 0; i < 900; i++ {
		r, err := http.Get("http://127.0.0.1:8080/health")
		if err == nil {
			r.Body.Close()
			if r.StatusCode == 200 {
				bereit = true
				break
			}
		}
		time.Sleep(2 * time.Second)
	}
	if !bereit {
		fmt.Println("Server wurde nicht bereit.")
		ende(1)
	}
	run("opencode")
}

func schreibeConfig(name string) {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".config", "opencode")
	os.MkdirAll(dir, 0o755)
	cfg := map[string]any{
		"$schema": "https://opencode.ai/config.json",
		"provider": map[string]any{
			"lokal": map[string]any{
				"npm":     "@ai-sdk/openai-compatible",
				"name":    "Lokal (llama.cpp)",
				"options": map[string]any{"baseURL": "http://127.0.0.1:8080/v1"},
				"models":  map[string]any{"qwen4": map[string]any{"name": name}},
			},
		},
		"model": "lokal/qwen4",
	}
	b, _ := json.MarshalIndent(cfg, "", "  ")
	os.WriteFile(filepath.Join(dir, "opencode.json"), b, 0o644)
}
