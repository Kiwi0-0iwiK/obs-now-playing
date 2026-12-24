package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"net/http"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"sync"
	"time"
)

// Track 是各平台讀取程式每次輪詢回報的一筆播放資訊。
type Track struct {
	RawApp   string // 系統給的程式識別字串
	AppName  string // 系統給的顯示名稱，可以是空的
	Title    string
	Artist   string
	Album    string
	Playing  bool
	Changing bool      // 正在換歌，還不知道會播還是停
	Pos      float64   // 秒
	Dur      float64   // 秒，0 代表不知道（例如直播）
	Since    time.Time // 開始播放的時間，知道才填
	Site     string    // 網站的主機名稱，只有部分平台會提供
	ArtID    string    // 封面的識別；空字串代表平台不提供，換歌後會多讀幾次
	Art      func() []byte
}

// provider 由各平台實作。Poll 只會從同一個 goroutine 呼叫。
type provider interface {
	Poll() ([]Track, error)
	Interval() time.Duration
}

type source struct {
	info     appInfo
	t        Track
	key      string
	started  time.Time // 最近一次開始播放
	polled   time.Time
	artKey   string
	site     string
	tabArt   string // 擴充功能給的封面網址
	artID    string
	artTries int
}

func (s *source) posNow(now time.Time) float64 {
	p := s.t.Pos
	if s.t.Playing {
		p += now.Sub(s.polled).Seconds()
	}
	if s.t.Dur > 0 {
		p = math.Min(p, s.t.Dur)
	}
	return math.Max(p, 0)
}

type nowJSON struct {
	ID      string  `json:"id"`
	App     string  `json:"app"`
	Dot     string  `json:"dot"`
	Title   string  `json:"title"`
	Artist  string  `json:"artist"`
	Album   string  `json:"album"`
	Playing bool    `json:"playing"`
	Dur     float64 `json:"dur"`
	Pos     float64 `json:"pos"`
	Art     string  `json:"art"`
}

type appJSON struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Orig     string `json:"orig"` // 沒改名前的名稱
	Title    string `json:"title"`
	Site     string `json:"site"`
	SiteOrig string `json:"siteOrig"`
	Browser  bool   `json:"browser"`
	Playing  bool   `json:"playing"`
	Show     bool   `json:"show"`
}

type stateJSON struct {
	Cfg   Config    `json:"cfg"`
	Now   *nowJSON  `json:"now"`
	Apps  []appJSON `json:"apps,omitempty"`
	OBS   int       `json:"obs"`
	Auto  bool      `json:"autostart"`
	Error string    `json:"error,omitempty"`
	Note  string    `json:"note,omitempty"` // 設定檔的問題
	Prof  string    `json:"profile,omitempty"`
	Profs []string  `json:"profiles,omitempty"`
	Pick  string    `json:"pickName,omitempty"` // 固定的程式沒開時，設定頁要有名字可以顯示
	Ver   string    `json:"version"`
	Lang  string    `json:"lang,omitempty"`
}

type client struct {
	kind string // overlay、settings
	ch   chan []byte
	last string
}

type core struct {
	cfg  *configStore
	prov provider

	mu      sync.Mutex
	srcs    map[string]*source
	lastNow string
	art     map[string][]byte
	clients map[*client]bool
	auto    bool
	err     string
	wake    chan struct{}
	sites   map[string][]siteTab // 依瀏覽器分開
	solo    bool                 // 系統一次只回報一個程式（Mac）
	seek    int                  // 位置跳動時加一，讓畫面重新對時
}

func newCore(cfg *configStore, p provider) *core {
	return &core{cfg: cfg, prov: p, srcs: map[string]*source{}, art: map[string][]byte{},
		clients: map[*client]bool{}, sites: map[string][]siteTab{}, solo: runtime.GOOS == "darwin", wake: make(chan struct{}, 1)}
}

func (c Config) name(id, orig string) string {
	if n := c.Names[id]; n != "" {
		return n
	}
	return orig
}

func (c *core) shown(cfg Config, a appInfo) bool {
	if v, ok := cfg.Show[a.ID]; ok {
		return v
	}
	return a.Music
}

// run 只在有畫面連著的時候輪詢；OBS 和設定頁都沒開時完全不做事。
func (c *core) run() {
	for {
		c.mu.Lock()
		idle := len(c.clients) == 0
		c.mu.Unlock()
		if idle {
			<-c.wake
			continue
		}
		wait := c.prov.Interval()
		if c.pollOnce(time.Now()) {
			wait = min(wait, 200*time.Millisecond) // 剛有變化，馬上再確認一次
		}
		select {
		case <-time.After(wait):
		case <-c.wake:
		}
	}
}

func (c *core) pollOnce(now time.Time) bool {
	c.cfg.refresh(now)
	tracks, err := c.prov.Poll()
	now2 := time.Now()
	if now.After(now2) { // 測試時會傳入假時間
		now2 = now
	}
	changed := c.update(tracks, err, now2)
	c.broadcast()
	return changed
}

// update 套用新的讀取結果，回傳有沒有換歌或播放狀態改變。
func (c *core) update(tracks []Track, err error, now time.Time) (changed bool) {
	// 同一個程式可能有好幾個工作階段（例如兩個 Chrome 視窗），留正在播的那個。
	best := map[string]Track{}
	infos := map[string]appInfo{}
	paused := map[string][]string{}
	for _, t := range tracks {
		if t.Title == "" {
			continue
		}
		a := identify(t.RawApp, t.AppName)
		if !browsers[a.ID] {
			t.Title = trimExt(t.Title)
		}
		if t.AppName != "" && t.RawApp != t.AppName && !a.Music {
			a.Name = t.AppName
		}
		if !t.Playing {
			paused[a.ID] = append(paused[a.ID], t.Title)
		}
		if old, ok := best[a.ID]; !ok || (t.Playing && !old.Playing) {
			best[a.ID], infos[a.ID] = t, a
		}
	}
	type job struct {
		s *source
		f func() []byte
	}
	var jobs []job

	c.mu.Lock()
	c.err = ""
	if err != nil {
		c.err = err.Error()
	}
	for id, t := range best {
		if !browsers[id] || t.Playing || t.Changing {
			continue
		}
		if tab := c.stillPlaying(id, paused[id], now); tab != nil {
			best[id] = tab.track(t.RawApp, now)
		}
	}
	if c.solo { // 系統正在回報別的程式時，用擴充功能補上還在播的瀏覽器
		for id := range c.sites {
			if _, ok := best[id]; ok {
				continue
			}
			if tab := c.stillPlaying(id, nil, now); tab != nil {
				best[id], infos[id] = tab.track(id, now), identify(id, "")
			}
		}
	}
	for id := range c.srcs {
		if _, ok := best[id]; !ok {
			delete(c.srcs, id)
		}
	}
	for id, t := range best {
		s := c.srcs[id]
		if s == nil {
			s = &source{}
			c.srcs[id] = s
		}
		if t.Changing {
			t.Playing = s.t.Playing
		}
		key := t.Title + "\x00" + t.Artist + "\x00" + t.Album
		switch {
		case !t.Playing:
		case !t.Since.IsZero():
			s.started = t.Since
		case !s.t.Playing || s.started.IsZero() || (!s.t.Since.IsZero() && key != s.key):
			s.started = now
		}
		if key == s.key && t.Playing == s.t.Playing && math.Abs(s.posNow(now)-t.Pos) > 2 {
			c.seek++
		}
		if key != s.key || t.Playing != s.t.Playing {
			changed = true
		}
		if key != s.key {
			s.site, s.tabArt = "", ""
		}
		if t.Art == nil { // 系統沒給封面（例如 Mac 的瀏覽器），用擴充功能給的
			if u := c.tabArt(id, t.Title, now); u != "" {
				s.tabArt = u
			}
			if u := s.tabArt; u != "" {
				t.ArtID, t.Art = u, func() []byte { return loadArt(u) }
			}
		}
		if key != s.key || t.ArtID != s.artID {
			s.artTries = 0
		}
		s.info, s.t, s.key, s.polled, s.artID = infos[id], t, key, now, t.ArtID
		tries := 6 // 沒有識別可比對時，封面常比歌名晚一點更新
		if t.ArtID != "" {
			tries = 1
			if s.artKey == "" { // 上次沒拿到，再試幾次
				tries = 3
			}
		}
		if t.Art == nil {
			s.artKey = "" // 沒有封面就清掉，不能留著上一首的
		}
		if t.Art != nil && s.artTries < tries {
			s.artTries++
			jobs = append(jobs, job{s, t.Art})
		}
	}
	c.assignSites()
	c.mu.Unlock()

	for _, j := range jobs {
		b := j.f()
		c.mu.Lock()
		j.s.artKey = ""
		if imageType(b) != "" {
			h := sha256.Sum256(b)
			j.s.artKey = hex.EncodeToString(h[:8])
			c.art[j.s.artKey] = b
		}
		c.mu.Unlock()
	}

	c.mu.Lock()
	used := map[string]bool{}
	for _, s := range c.srcs {
		used[s.artKey] = true
	}
	for k := range c.art {
		if !used[k] {
			delete(c.art, k)
		}
	}
	c.mu.Unlock()
	return changed
}

var mediaExt = regexp.MustCompile(`(?i)(.)\.(mp4|mkv|avi|mov|wmv|webm|flv|m4v|mpe?g|m2?ts|ts|rmvb|3gp|ogv|mp3|flac|wav|m4a|aac|ogg|opus|wma|ape|alac|aiff?|dsf|dff)$`)

// trimExt 去掉播放器直接拿檔名當歌名時的副檔名。
func trimExt(s string) string { return mediaExt.ReplaceAllString(s, "$1") }

// imageType 判斷圖片格式，不是圖片就回傳空字串。
// Go 內建的判斷不認得 AVIF，但 YouTube 有些封面副檔名是 .jpg，內容其實是 AVIF。
func imageType(b []byte) string {
	if len(b) > 12 && string(b[4:8]) == "ftyp" && (string(b[8:12]) == "avif" || string(b[8:12]) == "avis") {
		return "image/avif"
	}
	switch t := http.DetectContentType(b); t {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/bmp":
		return t
	}
	return ""
}

// choose 決定要顯示哪個程式。呼叫時要持有 mu。
func (c *core) choose(cfg Config) *source {
	if cfg.Pick != "auto" {
		return c.srcs[cfg.Pick]
	}
	var best *source
	for _, s := range c.srcs {
		if !s.t.Playing || !c.shown(cfg, s.info) {
			continue
		}
		if best == nil || s.started.After(best.started) || (s.started.Equal(best.started) && s.info.ID < best.info.ID) {
			best = s
		}
	}
	if best == nil { // 都暫停時停在剛才那首
		if s := c.srcs[c.lastNow]; s != nil && c.shown(cfg, s.info) {
			best = s
		}
	}
	if best == nil {
		for _, s := range c.srcs {
			if c.shown(cfg, s.info) && (best == nil || s.info.ID < best.info.ID) {
				best = s
			}
		}
	}
	return best
}

func (c *core) broadcast() {
	cfg := c.cfg.get()
	prof, profs, note := c.cfg.info()
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	st := stateJSON{Cfg: cfg, Auto: c.auto, Error: c.err, Pick: cfg.name(cfg.Pick, appName(cfg.Pick)), Ver: version}
	for cl := range c.clients {
		if cl.kind == "overlay" {
			st.OBS++
		}
	}
	pos := 0.0
	s := c.choose(cfg)
	c.lastNow = ""
	if s != nil {
		c.lastNow = s.info.ID
		pos = s.posNow(now)
		st.Now = &nowJSON{ID: s.info.ID, App: cfg.name(s.info.ID, s.info.Name), Dot: s.info.Color, Title: s.t.Title,
			Artist: s.t.Artist, Album: s.t.Album, Playing: s.t.Playing, Dur: s.t.Dur, Art: s.artKey}
		if s.site != "" {
			n, dot := siteInfo(s.site)
			st.Now.App, st.Now.Dot = cfg.name("site:"+n, n), dot
		}
	}
	apps := []appJSON{}
	for _, s := range c.srcs {
		site := ""
		if s.site != "" {
			site, _ = siteInfo(s.site)
		}
		apps = append(apps, appJSON{s.info.ID, cfg.name(s.info.ID, s.info.Name), s.info.Name, s.t.Title, cfg.name("site:"+site, site), site, browsers[s.info.ID], s.t.Playing, c.shown(cfg, s.info)})
	}
	sort.Slice(apps, func(i, j int) bool { return apps[i].Name < apps[j].Name })

	for cl := range c.clients {
		v := st
		if cl.kind == "settings" {
			v.Apps, v.Prof, v.Profs, v.Note, v.Lang = apps, prof, profs, note, current.Load().Code
		} else { // 疊加畫面不需要知道其他程式在播什麼
			v.OBS, v.Auto, v.Error = 0, false, ""
			v.Cfg.Show, v.Cfg.Names = nil, nil
		}
		k, _ := json.Marshal(v)
		sig := string(k) + strconv.Itoa(c.seek)
		if sig == cl.last {
			continue
		}
		cl.last = sig
		if v.Now != nil {
			n := *v.Now
			n.Pos = math.Round(pos*10) / 10
			v.Now = &n
		}
		msg, _ := json.Marshal(v)
		select { // 只留最新的狀態，慢的客戶端不會堆積
		case <-cl.ch:
		default:
		}
		cl.ch <- msg
	}
}

func (c *core) join(kind string) *client {
	cl := &client{kind: kind, ch: make(chan []byte, 1)}
	c.mu.Lock()
	c.clients[cl] = true
	c.mu.Unlock()
	c.broadcast()
	c.kick()
	return cl
}

func (c *core) leave(cl *client) {
	c.mu.Lock()
	delete(c.clients, cl)
	c.mu.Unlock()
	c.broadcast()
}

func (c *core) kick() {
	select {
	case c.wake <- struct{}{}:
	default:
	}
}
