package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Discover holt die gerade beliebten GGUF-Modelle von Hugging Face, die (noch) nicht im Katalog stehen.
type Discover struct {
	mu   sync.Mutex
	at   time.Time
	list []DiscModel
}

type DiscModel struct {
	ID        string  `json:"id"`
	Downloads int     `json:"downloads"`
	Likes     int     `json:"likes"`
	TotalB    float64 `json:"totalB"`
	ActiveB   float64 `json:"activeB"`
}

var moeRe = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)B-A(\d+(?:\.\d+)?)B`)
var denseRe = regexp.MustCompile(`(?i)(?:^|[-_ .])(\d+(?:\.\d+)?)B(?:$|[-_ .])`)
var skipDiscRe = regexp.MustCompile(`(?i)embed|rerank|vision-only|tts|whisper|mmproj|lora|draft|imatrix|abliterat|uncensored|nsfw|roleplay`)

func parseParams(id string) (total, active float64) {
	name := id
	if i := strings.LastIndex(id, "/"); i >= 0 {
		name = id[i+1:]
	}
	if m := moeRe.FindStringSubmatch(name); m != nil {
		t, _ := strconv.ParseFloat(m[1], 64)
		a, _ := strconv.ParseFloat(m[2], 64)
		return t, a
	}
	if m := denseRe.FindStringSubmatch(name); m != nil {
		t, _ := strconv.ParseFloat(m[1], 64)
		return t, t
	}
	return 0, 0
}

func baseName(id string) string {
	n := strings.ToLower(id)
	if i := strings.LastIndex(n, "/"); i >= 0 {
		n = n[i+1:]
	}
	for _, s := range []string{"-gguf", "_gguf", ".gguf", "-instruct", "-it"} {
		n = strings.ReplaceAll(n, s, "")
	}
	return n
}

func (d *Discover) Get(cat *CatalogSvc) ([]DiscModel, error) {
	if offline() {
		return nil, errors.New("Offline-Modus: Die Liste von Hugging Face ist aus.")
	}
	d.mu.Lock()
	if d.list != nil && time.Since(d.at) < 6*time.Hour {
		l := d.list
		d.mu.Unlock()
		return l, nil
	}
	d.mu.Unlock()

	var raw []struct {
		ID        string `json:"id"`
		Downloads int    `json:"downloads"`
		Likes     int    `json:"likes"`
	}
	cl := &http.Client{Timeout: 8 * time.Second}
	var lastErr error
	for _, sort := range []string{"trendingScore", "downloads"} {
		req, _ := http.NewRequest("GET", "https://huggingface.co/api/models?filter=gguf&sort="+sort+"&direction=-1&limit=80", nil)
		req.Header.Set("User-Agent", "KI-Zentrale/"+version)
		resp, err := cl.Do(req)
		if err != nil {
			lastErr = errors.New("Hugging Face ist gerade nicht erreichbar")
			continue
		}
		if resp.StatusCode == 200 && json.NewDecoder(resp.Body).Decode(&raw) == nil && len(raw) > 0 {
			resp.Body.Close()
			break
		}
		resp.Body.Close()
		lastErr = errors.New("Hugging Face antwortet nicht wie erwartet")
	}
	if len(raw) == 0 {
		if lastErr == nil {
			lastErr = errors.New("keine Modelle gefunden")
		}
		return nil, lastErr
	}
	known := cat.Repos()
	knownBase := map[string]bool{}
	for r := range known {
		knownBase[baseName(r)] = true
	}
	seen := map[string]bool{}
	out := []DiscModel{}
	for _, m := range raw {
		if known[m.ID] || skipDiscRe.MatchString(m.ID) {
			continue
		}
		b := baseName(m.ID)
		if seen[b] || knownBase[b] {
			continue
		}
		t, a := parseParams(m.ID)
		if t <= 0 || t > 1500 {
			continue
		}
		seen[b] = true
		out = append(out, DiscModel{ID: m.ID, Downloads: m.Downloads, Likes: m.Likes, TotalB: t, ActiveB: a})
		if len(out) >= 12 {
			break
		}
	}
	d.mu.Lock()
	d.list, d.at = out, time.Now()
	d.mu.Unlock()
	return out, nil
}
