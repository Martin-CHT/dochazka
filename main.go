package main

import (
	"bytes"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

//go:embed index.html app.js style.css Code.gs logo.png icon-192.png icon-512.png manifest.webmanifest tray-atlas.bin
var assets embed.FS
var mu sync.Mutex
var dataFile string
var key string
var gasURL = regexp.MustCompile(`^https://script\.google\.com/macros/s/[A-Za-z0-9_-]+/exec$`)

func atomic(path string, b []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".dochazka-*")
	if e != nil {
		return e
	}
	n := f.Name()
	defer os.Remove(n)
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(n, path)
}
func reply(w http.ResponseWriter, b []byte) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Write(b)
}
func fail(w http.ResponseWriter, e error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(400)
	b, _ := json.Marshal(map[string]string{"error": e.Error()})
	reply(w, b)
}
func readBody(w http.ResponseWriter, r *http.Request, max int64) ([]byte, error) {
	return io.ReadAll(http.MaxBytesReader(w, r.Body, max))
}
func proxy(w http.ResponseWriter, r *http.Request) {
	b, e := readBody(w, r, 12<<20)
	if e != nil {
		fail(w, e)
		return
	}
	var p struct {
		URL     string          `json:"url"`
		Payload json.RawMessage `json:"payload"`
	}
	if json.Unmarshal(b, &p) != nil || !gasURL.MatchString(p.URL) || !json.Valid(p.Payload) {
		fail(w, errors.New("Neplatná adresa GAS (/exec) nebo požadavek."))
		return
	}
	client := &http.Client{Timeout: 45 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		h := req.URL.Hostname()
		if len(via) > 4 || req.URL.Scheme != "https" || (h != "script.google.com" && h != "script.googleusercontent.com") {
			return errors.New("Nepovolené přesměrování GAS")
		}
		return nil
	}}
	req, e := http.NewRequest("POST", p.URL, bytes.NewReader(p.Payload))
	if e != nil {
		fail(w, e)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	res, e := client.Do(req)
	if e != nil {
		fail(w, e)
		return
	}
	defer res.Body.Close()
	out, e := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	if e != nil || res.StatusCode != 200 || !json.Valid(out) {
		fail(w, fmt.Errorf("GAS nevrátil platná data (HTTP %d). Ověřte nasazení a přístup.", res.StatusCode))
		return
	}
	reply(w, out)
}
func handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; script-src 'self'; img-src 'self' data:; connect-src 'self' https://api.github.com; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	if !strings.HasPrefix(r.URL.Path, "/"+key+"/") {
		http.NotFound(w, r)
		return
	}
	p := strings.TrimPrefix(r.URL.Path, "/"+key+"/")
	if strings.HasPrefix(p, "api/") {
		if r.Header.Get("X-Dochazka") != key {
			http.Error(w, "Forbidden", 403)
			return
		}
		switch p {
		case "api/state":
			mu.Lock()
			defer mu.Unlock()
			if r.Method == "GET" {
				b, e := os.ReadFile(dataFile)
				if os.IsNotExist(e) {
					reply(w, []byte("null"))
					return
				}
				if e != nil || !json.Valid(b) {
					fail(w, errors.New("Datový soubor nelze načíst. Obnovte ze zálohy; soubor nebyl přepsán."))
					return
				}
				reply(w, b)
				return
			}
			if r.Method != "POST" {
				http.Error(w, "Method", 405)
				return
			}
			b, e := readBody(w, r, 16<<20)
			if e != nil || !json.Valid(b) || len(b) < 10 {
				fail(w, errors.New("Neplatná data"))
				return
			}
			if old, e := os.ReadFile(dataFile); e == nil && json.Valid(old) {
				rotateBackup(old)
				if e = atomic(dataFile+".bak", old); e != nil {
					fail(w, e)
					return
				}
			}
			if e = atomic(dataFile, b); e != nil {
				fail(w, e)
				return
			}
			reply(w, []byte(`{"ok":true}`))
		case "api/command":
			if r.Method != "GET" {
				http.Error(w, "Method", 405)
				return
			}
			reply(w, takeCommand())
		case "api/widget":
			if r.Method != "GET" {
				http.Error(w, "Method", 405)
				return
			}
			openNativeWidget()
			reply(w, []byte(`{"ok":true}`))
		case "api/wifi":
			if r.Method != "GET" {
				http.Error(w, "Method", 405)
				return
			}
			b, _ := json.Marshal(map[string]string{"ssid": wifiSSID()})
			reply(w, b)
		case "api/sync":
			if r.Method != "POST" {
				http.Error(w, "Method", 405)
				return
			}
			proxy(w, r)
		case "api/quit":
			if r.Method != "POST" {
				http.Error(w, "Method", 405)
				return
			}
			reply(w, []byte(`{"ok":true}`))
			go func() { time.Sleep(500 * time.Millisecond); os.Exit(0) }()
		default:
			http.NotFound(w, r)
		}
		return
	}
	if r.Method != "GET" {
		http.Error(w, "Method", 405)
		return
	}
	if p == "" {
		p = "index.html"
	}
	types := map[string]string{"index.html": "text/html; charset=utf-8", "app.js": "text/javascript; charset=utf-8", "style.css": "text/css; charset=utf-8", "Code.gs": "text/plain; charset=utf-8", "logo.png": "image/png", "icon-192.png": "image/png", "icon-512.png": "image/png", "manifest.webmanifest": "application/manifest+json"}
	ct, ok := types[p]
	if !ok {
		http.NotFound(w, r)
		return
	}
	b, e := assets.ReadFile(p)
	if e != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Write(b)
}
func rotateBackup(b []byte) {
	dir := filepath.Join(filepath.Dir(dataFile), "zalohy")
	if os.MkdirAll(dir, 0700) != nil {
		return
	}
	name := filepath.Join(dir, time.Now().Format("2006-01-02")+".json")
	if _, e := os.Stat(name); os.IsNotExist(e) {
		_ = atomic(name, b)
	}
	names, _ := filepath.Glob(filepath.Join(dir, "????-??-??.json"))
	if len(names) > 14 {
		for _, n := range names[:len(names)-14] {
			_ = os.Remove(n)
		}
	}
}

var commandMu sync.Mutex
var command string
var lastPoll time.Time

func takeCommand() []byte {
	commandMu.Lock()
	defer commandMu.Unlock()
	lastPoll = time.Now()
	b, _ := json.Marshal(map[string]string{"action": command})
	command = ""
	return b
}
func queueCommand(action, u string) {
	commandMu.Lock()
	command = action
	fresh := time.Since(lastPoll) < 5*time.Second
	commandMu.Unlock()
	if !fresh {
		launch(u)
	}
}
func main() {
	exe, e := os.Executable()
	if e != nil {
		fatal(e.Error())
		return
	}
	dir := filepath.Dir(exe)
	if len(os.Args) > 1 && os.Args[1] == "--test-dir" && len(os.Args) > 2 {
		dir = os.Args[2]
	}
	dataFile = filepath.Join(dir, "dochazka-data.json")
	l, e := net.Listen("tcp4", "127.0.0.1:47831")
	if e != nil {
		if activateExisting() {
			return
		}
		fatal("Docházka již běží nebo je port 47831 obsazen. Zavřete původní aplikaci.\n" + e.Error())
		return
	}
	b := make([]byte, 24)
	if _, e = rand.Read(b); e != nil {
		fatal(e.Error())
		return
	}
	key = hex.EncodeToString(b)
	u := url.URL{Scheme: "http", Host: l.Addr().String(), Path: "/" + key + "/"}
	fmt.Println(u.String())
	if os.Getenv("DOCHAZKA_NO_BROWSER") == "" {
		go desktop(u.String())
	}
	go func() {
		if os.Getenv("DOCHAZKA_NO_BROWSER") == "" {
			launch(u.String())
		}
	}()
	srv := &http.Server{Handler: http.HandlerFunc(handler), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 60 * time.Second, WriteTimeout: 65 * time.Second}
	if e = srv.Serve(l); e != nil {
		fatal(e.Error())
	}
}
