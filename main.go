package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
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
	req.Header.Set("Content-Type", "text/plain;charset=utf-8")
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
		case "api/state","api/backup","api/recover":
			stateAPI(w,r,p)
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
		case "api/update-download":
			if r.Method!="POST" { http.Error(w,"Method",405);return }
			downloadUpdate22(w,r)
		case "api/quit":
			if r.Method != "POST" {
				http.Error(w, "Method", 405)
				return
			}
			reply(w, []byte(`{"ok":true}`))
			go func() { time.Sleep(500 * time.Millisecond); exitApp() }()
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
type trayRequest struct{ action string; at time.Time }
var commands []trayRequest
var lastPoll time.Time
func takeCommand() []byte {
    commandMu.Lock()
    defer commandMu.Unlock()
    lastPoll=time.Now()
    mu.Lock();revision:=revisionText();mu.Unlock()
    action:=""
    if len(commands)>0{
        action=commands[0].action
        commands=commands[1:]
    }
    b,_:=json.Marshal(map[string]string{"action":action,"revision":revision})
    return b
}
func queueCommand(action, u string) {
    commandMu.Lock()
    now:=time.Now()
    if action!="quit"&&time.Since(lastPoll)>=5*time.Second&&len(commands)==0 {
        err:=writeTray(action,now)
        commandMu.Unlock()
        if err!=nil{fatal(err.Error())}
        return
    }
    commands=append(commands,trayRequest{action,now})
    commandMu.Unlock()
    // A window can close just after polling. Complete any abandoned punches locally.
    time.AfterFunc(5500*time.Millisecond,func(){
        commandMu.Lock()
        if time.Since(lastPoll)<5*time.Second{commandMu.Unlock();return}
        pending:=commands;commands=nil
        var failed error
        for _,cmd:=range pending{
            if cmd.action!="quit"{if err:=writeTray(cmd.action,cmd.at);err!=nil{failed=err}}
        }
        commandMu.Unlock()
        if failed!=nil{fatal(failed.Error())}
    })
}
var stagedHash string
func exitApp(){
    updateMu.Lock()
    if stagedHash!=""{
        if err:=installStaged();err!=nil{fatal("Aktualizace zůstala připravena. "+err.Error())}
    }
    os.Exit(0)
}
func installStaged()error{
    exe,err:=os.Executable();if err!=nil{return err}
    pending:=filepath.Join(filepath.Dir(dataFile),"Dochazka-next.exe")
    if !strings.EqualFold(filepath.Dir(exe),filepath.Dir(pending))||strings.EqualFold(exe,pending){return errors.New("Neplatná cesta aktualizace.")}
    data,err:=os.ReadFile(pending);if err!=nil{return err}
    sum:=sha256.Sum256(data)
    if !strings.EqualFold(hex.EncodeToString(sum[:]),stagedHash){return errors.New("Kontrolní součet nesouhlasí.")}
    previous:=exe+".previous-"+time.Now().Format("20060102-150405")
    if err=os.Rename(exe,previous);err!=nil{return err}
    if err=os.Rename(pending,exe);err!=nil{
        if rollback:=os.Rename(previous,exe);rollback!=nil{return fmt.Errorf("Původní verze je v %s.",previous)}
        return err
    }
    return nil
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
	u := url.URL{Scheme: "http", Host: "localhost:47831", Path: "/" + key + "/"}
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

var updateMu sync.Mutex
var updateURL22=regexp.MustCompile("^https://github\\.com/Martin-CHT/dochazka/releases/download/v[0-9A-Za-z._-]+/Dochazka\\.exe$")
var updateHash22=regexp.MustCompile("^[a-fA-F0-9]{64}$")
func downloadUpdate22(w http.ResponseWriter,r *http.Request){
 updateMu.Lock();defer updateMu.Unlock()
 b,e:=readBody(w,r,16384);if e!=nil{fail(w,e);return}
 var p struct{URL,SHA256 string};if json.Unmarshal(b,&p)!=nil||!updateURL22.MatchString(p.URL)||!updateHash22.MatchString(p.SHA256){fail(w,errors.New("Neplatný zdroj aktualizace nebo SHA-256."));return}
 // Back up data before any download. Never replace the running executable automatically.
 mu.Lock()
 data,err:=os.ReadFile(dataFile)
 if err==nil{if !json.Valid(data){err=errors.New("Poškozený datový soubor.")}else{err=atomic(dataFile+".before-update-"+time.Now().Format("20060102-150405"),data)}}
 mu.Unlock()
 if err!=nil&&!os.IsNotExist(err){fail(w,err);return}
 client:=&http.Client{Timeout:55*time.Second,CheckRedirect:func(req *http.Request,via []*http.Request)error{h:=req.URL.Hostname();if len(via)>4||req.URL.Scheme!="https"||(h!="github.com"&&h!="release-assets.githubusercontent.com"&&h!="objects.githubusercontent.com"){return errors.New("Nepovolené přesměrování aktualizace")};return nil}}
 res,err:=client.Get(p.URL);if err!=nil{fail(w,err);return};defer res.Body.Close()
 if res.StatusCode!=200{fail(w,fmt.Errorf("GitHub HTTP %d",res.StatusCode));return}
 const limit=100<<20
 tmp,err:=os.CreateTemp(filepath.Dir(dataFile),"dochazka-update-*");if err!=nil{fail(w,err);return};name:=tmp.Name();defer os.Remove(name)
 hash:=sha256.New();n,err:=io.Copy(io.MultiWriter(tmp,hash),io.LimitReader(res.Body,limit+1));closeErr:=tmp.Close()
 if err!=nil||closeErr!=nil||n<1024||n>limit||!strings.EqualFold(hex.EncodeToString(hash.Sum(nil)),p.SHA256){fail(w,errors.New("Stažený soubor neodpovídá kontrolnímu součtu."));return}
 out:=filepath.Join(filepath.Dir(dataFile),"Dochazka-next.exe");if _,err=os.Stat(out);err==nil{fail(w,errors.New("Dochazka-next.exe už existuje. Přesuň nebo odstraň jej."));return}
 if err=os.Rename(name,out);err!=nil{fail(w,err);return};stagedHash=p.SHA256;b,_=json.Marshal(map[string]any{"ok":true,"file":out});reply(w,b)
}
