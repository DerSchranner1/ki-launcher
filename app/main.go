// KI-Zentrale: findet das beste lokale KI-Modell für die vorhandene Hardware,
// lädt es mit llama.cpp und startet Chat und Coding-Agent.
package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

//go:embed web/index.html web/models.json
var webFS embed.FS

const version = "0.2.0"

type App struct {
	port    int
	dataDir string
	state   *Store
	cat     *CatalogSvc
	rt      *Runtime
	srv     *Server
	hw      *HWCache
	disc    *Discover

	lanMu  sync.Mutex
	lanSrv *http.Server
	lanURL string
}

func main() {
	port := flag.Int("port", 7777, "Port der Oberfläche")
	noBrowser := flag.Bool("no-browser", false, "Browser nicht automatisch öffnen")
	dataFlag := flag.String("data", "", "Datenordner")
	flag.Parse()

	dataDir := dataDirPath(*dataFlag)
	for _, d := range []string{dataDir, filepath.Join(dataDir, "models"), filepath.Join(dataDir, "runtime")} {
		os.MkdirAll(d, 0o755)
	}
	initJob()

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		u := fmt.Sprintf("http://127.0.0.1:%d/", *port)
		if r, e := http.Get(u + "api/status"); e == nil && r.StatusCode == 200 {
			r.Body.Close()
			fmt.Println("KI-Zentrale läuft schon:", u)
			openBrowser(u)
			return
		}
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			fmt.Println("Kein freier Port:", err)
			waitKey()
			return
		}
	}
	a := &App{dataDir: dataDir}
	a.port = ln.Addr().(*net.TCPAddr).Port
	a.state = NewStore(filepath.Join(dataDir, "state.json"))
	a.cat = NewCatalog(dataDir)
	a.rt = NewRuntime(filepath.Join(dataDir, "runtime"))
	a.hw = NewHWCache(a)
	a.srv = NewServer(a)
	a.disc = &Discover{}

	u := fmt.Sprintf("http://127.0.0.1:%d/", a.port)
	fmt.Println("KI-Zentrale", version)
	fmt.Println("Oberfläche:  ", u)
	fmt.Println("Daten:       ", dataDir)
	fmt.Println("Dieses Fenster offen lassen. Schließen beendet die KI-Zentrale und das laufende Modell.")

	go a.cat.Refresh(false)
	go a.rt.CheckLatest()
	go a.hw.Get(true)
	if a.state.Get().LAN {
		go a.setLAN(true)
	}
	if !*noBrowser {
		go func() { time.Sleep(400 * time.Millisecond); openBrowser(u) }()
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sig
		fmt.Println("Beende …")
		a.srv.Stop()
		os.Exit(0)
	}()
	if err := http.Serve(ln, a.handler(false)); err != nil {
		fmt.Println(err)
	}
}

func dataDirPath(flagVal string) string {
	if flagVal != "" {
		return flagVal
	}
	switch runtime.GOOS {
	case "windows":
		if d := os.Getenv("LOCALAPPDATA"); d != "" {
			return filepath.Join(d, "KI-Zentrale")
		}
	case "darwin":
		h, _ := os.UserHomeDir()
		return filepath.Join(h, "Library", "Application Support", "KI-Zentrale")
	}
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return filepath.Join(d, "ki-zentrale")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".local", "share", "ki-zentrale")
}

func openBrowser(u string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		c = exec.Command("open", u)
	default:
		c = exec.Command("xdg-open", u)
	}
	c.Start()
}

func waitKey() {
	fmt.Println("Enter zum Beenden …")
	b := make([]byte, 1)
	os.Stdin.Read(b)
}

// ---------- HTTP ----------

func (a *App) handler(remote bool) http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("/", a.index)
	m.HandleFunc("/api/status", a.apiStatus)
	m.HandleFunc("/api/hw", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, a.hw.Get(r.URL.Query().Get("refresh") == "1"))
	})
	m.HandleFunc("/api/catalog", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("refresh") == "1" {
			a.cat.Refresh(true)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(a.cat.JSON())
	})
	m.HandleFunc("/api/state", a.apiState)
	m.HandleFunc("/api/settings", a.apiSettings)
	m.HandleFunc("/api/model/start", a.apiStart)
	m.HandleFunc("/api/model/stop", func(w http.ResponseWriter, r *http.Request) {
		a.srv.Stop()
		writeJSON(w, 200, map[string]any{"ok": true})
	})
	m.HandleFunc("/api/local", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"models": localModels(filepath.Join(a.dataDir, "models"))})
	})
	m.HandleFunc("/api/local/delete", a.apiDelete)
	m.HandleFunc("/api/agent", a.apiAgent)
	m.HandleFunc("/api/agent/install", a.apiAgentInstall)
	m.HandleFunc("/api/agent/launch", a.apiAgentLaunch)
	m.HandleFunc("/api/discover", func(w http.ResponseWriter, r *http.Request) {
		list, err := a.disc.Get(a.cat)
		if err != nil {
			writeJSON(w, 200, map[string]any{"models": []any{}, "error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"models": list})
	})
	m.HandleFunc("/v1/", a.proxy)
	return a.guard(remote, m)
}

var lanAllowed = map[string]bool{
	"GET /": true, "GET /api/status": true, "GET /api/hw": true, "GET /api/catalog": true,
	"GET /api/local": true, "GET /api/agent": true, "GET /api/discover": true,
	"POST /v1/chat/completions": true, "GET /v1/models": true,
}

func (a *App) guard(remote bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		if !remote && host != "127.0.0.1" && host != "localhost" {
			http.Error(w, "nur lokal erreichbar", 403)
			return
		}
		if remote && !lanAllowed[r.Method+" "+r.URL.Path] {
			writeJSON(w, 403, map[string]any{"error": "Im Heimnetz sind nur Anzeige und Chat erlaubt."})
			return
		}
		if o := r.Header.Get("Origin"); o != "" {
			ou, err := url.Parse(o)
			if err != nil || (ou.Host != r.Host) {
				http.Error(w, "fremde Herkunft", 403)
				return
			}
		}
		if r.Method == "POST" && strings.HasPrefix(r.URL.Path, "/api/") && r.Header.Get("X-KIZ") != "1" {
			http.Error(w, "fehlender Header", 403)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *App) index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	page, _ := webFS.ReadFile("web/index.html")
	cat := a.cat.Raw()
	cat = bytes.ReplaceAll(cat, []byte("</"), []byte("<\\/"))
	page = bytes.Replace(page, []byte("/*CATALOG*/"), cat, 1)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(page)
}

func (a *App) apiStatus(w http.ResponseWriter, r *http.Request) {
	st := a.state.Get()
	a.lanMu.Lock()
	lan := map[string]any{"on": a.lanSrv != nil, "url": a.lanURL}
	a.lanMu.Unlock()
	writeJSON(w, 200, map[string]any{
		"app": "ki-zentrale", "version": version, "os": runtime.GOOS, "arch": runtime.GOARCH,
		"hw":      a.hw.Get(false),
		"state":   map[string]any{"settings": st.Settings, "calib": st.Calib, "snap": st.Snap},
		"runtime": a.rt.Status(),
		"server":  a.srv.Status(),
		"lan":     lan,
	})
}

func (a *App) apiState(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeJSON(w, 200, a.state.Get())
		return
	}
	var req struct {
		Settings   map[string]any `json:"settings"`
		Snap       map[string]any `json:"snap"`
		CalibReset string         `json:"calibReset"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	a.state.Update(func(s *State) {
		if req.Settings != nil {
			s.Settings = req.Settings
		}
		if req.Snap != nil {
			s.Snap = req.Snap
		}
		if req.CalibReset != "" {
			keep := s.Calib[:0]
			for _, c := range s.Calib {
				if fmt.Sprint(c["hw"]) != req.CalibReset {
					keep = append(keep, c)
				}
			}
			s.Calib = keep
		}
	})
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (a *App) apiSettings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		LAN *bool `json:"lan"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.LAN != nil {
		if err := a.setLAN(*req.LAN); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		a.state.Update(func(s *State) { s.LAN = *req.LAN })
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (a *App) setLAN(on bool) error {
	a.lanMu.Lock()
	defer a.lanMu.Unlock()
	if !on {
		if a.lanSrv != nil {
			a.lanSrv.Close()
			a.lanSrv = nil
			a.lanURL = ""
		}
		return nil
	}
	if a.lanSrv != nil {
		return nil
	}
	p := a.port + 1
	ln, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", p))
	if err != nil {
		return fmt.Errorf("Port %d ist belegt", p)
	}
	srv := &http.Server{Handler: a.handler(true)}
	a.lanSrv = srv
	a.lanURL = fmt.Sprintf("http://%s:%d/", lanIP(), p)
	go srv.Serve(ln)
	return nil
}

func lanIP() string {
	addrs, _ := net.InterfaceAddrs()
	other := ""
	for _, ad := range addrs {
		n, ok := ad.(*net.IPNet)
		if !ok || n.IP.To4() == nil || n.IP.IsLoopback() || n.IP.IsLinkLocalUnicast() {
			continue
		}
		if n.IP.IsPrivate() {
			return n.IP.String()
		}
		if other == "" {
			other = n.IP.String()
		}
	}
	if other != "" {
		return other
	}
	return "IP-DIESES-RECHNERS"
}

func (a *App) apiStart(w http.ResponseWriter, r *http.Request) {
	var req StartReq
	if !readJSON(w, r, &req) {
		return
	}
	if req.Repo == "" || strings.ContainsAny(req.Repo, " \"'`;&|<>") || strings.ContainsAny(req.Tag, " \"'`;&|<>") {
		writeJSON(w, 400, map[string]any{"error": "Ungültiges Modell."})
		return
	}
	if req.Ctx < 2048 || req.Ctx > 1048576 {
		req.Ctx = 32768
	}
	a.srv.Start(req)
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (a *App) apiDelete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Key string `json:"key"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if err := deleteLocal(filepath.Join(a.dataDir, "models"), req.Key, a.srv.RunningRepo()); err != nil {
		writeJSON(w, 400, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (a *App) proxy(w http.ResponseWriter, r *http.Request) {
	port := a.srv.Port()
	if port == 0 {
		writeJSON(w, 503, map[string]any{"error": map[string]any{"message": "Kein Modell gestartet. Starte eines in der KI-Zentrale."}})
		return
	}
	target, _ := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", port))
	p := httputil.NewSingleHostReverseProxy(target)
	p.FlushInterval = -1
	r.Header.Del("Origin")
	p.ServeHTTP(w, r)
}

// ---------- Hilfen ----------

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if r.Method != "POST" {
		writeJSON(w, 405, map[string]any{"error": "POST erwartet"})
		return false
	}
	b, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err := json.Unmarshal(b, v); err != nil {
		writeJSON(w, 400, map[string]any{"error": "Ungültige Anfrage"})
		return false
	}
	return true
}

func freePort() int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 8091
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func atof(s string) float64 {
	f, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return f
}
