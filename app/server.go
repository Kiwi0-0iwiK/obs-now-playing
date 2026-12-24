package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"time"
)

//go:embed web
var webFS embed.FS

const appID = "obs-now-playing"

type server struct {
	core  *core
	host  string // 127.0.0.1:port
	state string // 記住語言的資料夾
	quit  func()
	upd   updater
}

func (s *server) handler() http.Handler {
	sub, _ := fs.Sub(webFS, "web")
	files := http.FileServerFS(sub)
	m := http.NewServeMux()
	page := func(name string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			b, _ := fs.ReadFile(sub, name)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(translatePage(b))
		}
	}
	m.HandleFunc("GET /{$}", page("settings.html"))
	m.HandleFunc("GET /overlay", page("overlay.html"))
	m.Handle("GET /static/", http.StripPrefix("/static/", files))
	m.HandleFunc("GET /art/{key}", s.art)
	m.HandleFunc("GET /events", s.events)
	m.HandleFunc("GET /api/ping", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, appID) })
	m.HandleFunc("GET /api/version", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, version) })
	m.HandleFunc("POST /api/config", s.postConfig)
	m.HandleFunc("POST /api/profile", s.postProfile)
	m.HandleFunc("POST /api/autostart", s.postAutostart)
	m.HandleFunc("POST /api/language", s.postLanguage)
	m.HandleFunc("POST /api/site", s.postSite)
	m.HandleFunc("POST /api/quit", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
		time.AfterFunc(200*time.Millisecond, s.quit)
	})
	m.HandleFunc("POST /api/update/check", s.checkUpdate)
	m.HandleFunc("POST /api/update/install", s.installUpdate)
	return s.guard(m)
}

// guard 擋掉其他網站：檢查 Host 防 DNS rebinding，檢查 Origin 防跨站送出設定。
func (s *server) guard(next http.Handler) http.Handler {
	port := s.host[strings.LastIndex(s.host, ":"):]
	ok := map[string]bool{"127.0.0.1" + port: true, "localhost" + port: true}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !ok[r.Host] {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			origin := r.Header.Get("Origin")
			allowed := origin == "" || ok[strings.TrimPrefix(origin, "http://")] ||
				(r.URL.Path == "/api/site" && origin == extensionOrigin)
			if !allowed || r.Header.Get("Content-Type") != "application/json" {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}

func (s *server) art(w http.ResponseWriter, r *http.Request) {
	s.core.mu.Lock()
	b := s.core.art[r.PathValue("key")]
	s.core.mu.Unlock()
	if b == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", imageType(b))
	w.Header().Set("Cache-Control", "max-age=3600")
	w.Write(b)
}

func (s *server) events(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "no stream", http.StatusInternalServerError)
		return
	}
	kind := oneOf(r.URL.Query().Get("view"), "overlay", "overlay", "settings")
	w.Header().Set("Content-Type", "text/event-stream")
	cl := s.core.join(kind)
	defer s.core.leave(cl)
	ping := time.NewTicker(25 * time.Second)
	defer ping.Stop()
	io.WriteString(w, "retry: 3000\n\n")
	for {
		select {
		case b := <-cl.ch:
			fmt.Fprintf(w, "data: %s\n\n", b)
		case <-ping.C:
			io.WriteString(w, ":\n\n")
		case <-r.Context().Done():
			return
		}
		fl.Flush()
	}
}

func (s *server) postConfig(w http.ResponseWriter, r *http.Request) {
	c := s.core.cfg.get()
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := s.core.cfg.set(r.URL.Query().Get("p"), c); err != nil {
		http.Error(w, tr("Could not save your settings: {0}", err), http.StatusConflict)
		return
	}
	s.core.broadcast()
	w.WriteHeader(http.StatusNoContent)
}

// postProfile 切換、新增設定檔，或打開放設定檔的資料夾。
func (s *server) postProfile(w http.ResponseWriter, r *http.Request) {
	var v struct {
		Use, Add string
		Open     bool
	}
	err := json.NewDecoder(r.Body).Decode(&v)
	switch {
	case err != nil:
	case v.Open:
		openBrowser(s.core.cfg.dir)
	case v.Add != "":
		err = s.core.cfg.add(v.Add)
	default:
		err = s.core.cfg.use(v.Use)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.core.broadcast()
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) postSite(w http.ResponseWriter, r *http.Request) {
	var tabs []siteTab
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&tabs); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.core.mu.Lock()
	b := r.URL.Query().Get("b")
	if !browsers[b] {
		b = "chrome"
	}
	s.core.setSites(b, tabs, time.Now())
	s.core.assignSites()
	s.core.mu.Unlock()
	s.core.broadcast()
	s.core.kick()
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) postLanguage(w http.ResponseWriter, r *http.Request) {
	var v struct{ Lang string }
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil || !setLanguage(v.Lang) {
		http.Error(w, "unknown language", http.StatusBadRequest)
		return
	}
	if err := saveLanguage(s.state, v.Lang); err != nil {
		http.Error(w, tr("Could not save your settings: {0}", err), http.StatusInternalServerError)
		return
	}
	s.core.cfg.reload() // 設定檔的說明文字換成新的語言
	s.core.broadcast()
	s.core.kick()
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) postAutostart(w http.ResponseWriter, r *http.Request) {
	var v struct{ On bool }
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := setAutostart(v.On); err != nil {
		http.Error(w, tr("Could not change the startup setting: {0}", err), http.StatusInternalServerError)
		return
	}
	s.core.mu.Lock()
	s.core.auto = v.On
	s.core.mu.Unlock()
	s.core.broadcast()
	w.WriteHeader(http.StatusNoContent)
}
