package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// 一組設定就是 profiles 資料夾裡的一個 .txt，檔名是設定檔名稱，一行一個設定。
// 內容用英文，換裝置或語言時才不會有編碼問題；只有使用者自己取的名稱會是其他文字。

const defaultProfile = "default"

var styles = []string{"card", "pill", "disc", "poster", "line"}
var positions = [][2]string{{"bl", "bottom-left"}, {"br", "bottom-right"}, {"tl", "top-left"}, {"tr", "top-right"}}

const cssMark = "[css]"

func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

func (c Config) text() string {
	var b strings.Builder
	line := func(k, v string) { fmt.Fprintf(&b, "%s = %s\n", k, strings.Join(strings.Fields(v), " ")) }
	note := func(s string) { b.WriteString("# " + s + "\n") }
	color := c.Color
	if color == "" {
		color = "auto"
	}
	note("OBS Now Playing profile. Save this file and the overlay updates right away.")
	note("Missing lines use the default. Changing settings in the settings page rewrites this file.")
	b.WriteString("\n")
	note("card, pill, disc, poster, line")
	line("style", c.Style)
	note("auto = follow the cover, or a color such as #ff7d95")
	line("color", color)
	line("size", strconv.Itoa(c.Size))
	line("opacity", strconv.Itoa(c.Opacity))
	note("bottom-left, bottom-right, top-left, top-right")
	for _, p := range positions {
		if p[0] == c.Align {
			line("position", p[1])
		}
	}
	line("font", c.Font)
	b.WriteString("\n")
	note("on or off")
	line("progress", onOff(c.Bar))
	line("time", onOff(c.Time))
	line("app-name", onOff(c.App))
	line("animation", onOff(c.Motion))
	line("hide-when-paused", onOff(c.Hide))
	line("only-on-song-change", onOff(c.Brief))
	line("show-seconds", strconv.Itoa(c.BriefSec))
	b.WriteString("\n")
	note("auto, or one app such as spotify")
	line("source", c.Pick)
	for _, id := range slices.Sorted(maps.Keys(c.Show)) {
		line("show "+id, onOff(c.Show[id]))
	}
	for _, id := range slices.Sorted(maps.Keys(c.Names)) {
		line("name "+id, c.Names[id])
	}
	if css := strings.TrimSpace(c.CSS); css != "" {
		b.WriteString("\n" + cssMark + "\n" + css + "\n")
	}
	return b.String()
}

// parseConfig 讀設定檔。看不懂的行跳過並回報，其他照常套用。
func parseConfig(s string) (c Config, bad []string) {
	c = defaultConfig()
	s = strings.ReplaceAll(strings.TrimPrefix(s, "\ufeff"), "\r\n", "\n")
	for i, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l == cssMark {
			_, css, _ := strings.Cut(s, cssMark)
			c.CSS = strings.TrimSpace(css)
			break
		}
		if l == "" || l[0] == '#' {
			continue
		}
		if !c.setLine(l) {
			bad = append(bad, tr("line {0} “{1}”", i+1, l))
		}
	}
	c.clean()
	return c, bad
}

func (c *Config) setLine(l string) bool {
	k, v, ok := strings.Cut(l, "=")
	if !ok {
		return false
	}
	k, v = strings.TrimSpace(k), strings.TrimSpace(v)

	flag := func(p *bool) bool {
		switch strings.ToLower(v) {
		case "on", "yes", "true", "1":
			*p = true
		case "off", "no", "false", "0":
			*p = false
		default:
			return false
		}
		return true
	}
	num := func(p *int) bool {
		n, err := strconv.Atoi(strings.TrimSpace(strings.TrimSuffix(v, "%")))
		if err == nil {
			*p = n
		}
		return err == nil
	}
	switch strings.ToLower(k) {
	case "style":
		v = strings.ToLower(v)
		if !slices.Contains(styles, v) {
			return false
		}
		c.Style = v
	case "color":
		if strings.EqualFold(v, "auto") || v == "" {
			c.Color = ""
			return true
		}
		c.Color = v
		return hexColor.MatchString(v)
	case "size":
		return num(&c.Size)
	case "opacity":
		return num(&c.Opacity)
	case "position":
		for _, p := range positions {
			if strings.EqualFold(v, p[1]) {
				c.Align = p[0]
				return true
			}
		}
		return false
	case "font":
		c.Font = v
	case "progress":
		return flag(&c.Bar)
	case "time":
		return flag(&c.Time)
	case "app-name":
		return flag(&c.App)
	case "animation":
		return flag(&c.Motion)
	case "hide-when-paused":
		return flag(&c.Hide)
	case "only-on-song-change":
		return flag(&c.Brief)
	case "show-seconds":
		return num(&c.BriefSec)
	case "source":
		c.Pick = v
	default:
		if id, ok := strings.CutPrefix(k, "show "); ok {
			var on bool
			ok = flag(&on)
			c.Show[strings.TrimSpace(id)] = ok && on // 看不懂就當作不顯示，比較安全
			return ok
		}
		if id, ok := strings.CutPrefix(k, "name "); ok {
			c.Names[strings.TrimSpace(id)] = v
			return true
		}
		return false
	}
	return true
}

var badName = regexp.MustCompile(`[\\/:*?"<>|\x00-\x1f]|^\.|\.$|(?i)^(con|prn|aux|nul|com\d|lpt\d)(\.|$)`)

func checkName(n string) error {
	switch {
	case n == "":
		return errors.New(tr("Please enter a name."))
	case len([]rune(n)) > 40:
		return errors.New(tr("That name is too long. Use up to 40 characters."))
	case badName.MatchString(n):
		return errors.New(tr("Names cannot contain {0}, or start or end with a dot.", `\ / : * ? " < > |`))
	}
	return nil
}

type configStore struct {
	mu    sync.Mutex
	dir   string // 放設定檔的資料夾
	state string // 記住目前用哪一個的檔案
	name  string
	c     Config
	list  []string
	note  string // 設定檔有問題時給使用者看的說明
	stamp string // 上次讀寫時的檔案時間和大小
	gone  int
	seen  time.Time
}

// profilesDir 放在執行檔旁邊；那裡不能寫入時（或 Mac 的 .app）放在使用者設定資料夾。
func profilesDir(state string) string {
	if exe, err := os.Executable(); err == nil && runtime.GOOS != "darwin" {
		d := filepath.Join(filepath.Dir(exe), "profiles")
		if os.MkdirAll(d, 0o755) == nil {
			if f, err := os.CreateTemp(d, ".test"); err == nil {
				f.Close()
				os.Remove(f.Name())
				return d
			}
		}
	}
	return filepath.Join(state, "profiles")
}

// openConfig 打開上次用的設定檔。stateDir 裡的 config.json 是 0.4 以前的設定，會轉成 default。
func openConfig(dir, stateDir string) *configStore {
	s := &configStore{dir: dir, state: filepath.Join(stateDir, "current.txt"), c: defaultConfig()}
	if b, err := os.ReadFile(filepath.Join(stateDir, "config.json")); err == nil {
		if c := defaultConfig(); json.Unmarshal(b, &c) == nil {
			c.clean()
			s.c = c
		}
	}
	s.scan()
	b, _ := os.ReadFile(s.state)
	s.fallback(strings.TrimSpace(string(b)))
	return s
}

func (s *configStore) file(name string) string { return filepath.Join(s.dir, name+".txt") }

func (s *configStore) scan() {
	s.list = nil
	es, _ := os.ReadDir(s.dir)
	for _, e := range es {
		if n, ok := strings.CutSuffix(e.Name(), ".txt"); ok && !e.IsDir() && checkName(n) == nil {
			s.list = append(s.list, n)
		}
	}
}

// fallback 依序試：指定的、default、第一個；都沒有就用目前的設定建立 default。
func (s *configStore) fallback(want string) {
	for _, n := range append([]string{want, defaultProfile}, s.list...) {
		if slices.Contains(s.list, n) && s.load(n) == nil {
			return
		}
	}
	name := defaultProfile
	for i := 2; stampOf(s.file(name)) != ""; i++ { // 讀不懂的舊檔案留著，不蓋掉
		name = fmt.Sprint(defaultProfile, "-", i)
	}
	if err := s.write(name, s.c); err != nil {
		s.note = tr("Could not save the profile: {0}", err)
	}
}

func stampOf(p string) string {
	st, err := os.Stat(p)
	if err != nil {
		return ""
	}
	return fmt.Sprint(st.ModTime().UnixNano(), " ", st.Size())
}

func (s *configStore) load(name string) error {
	stamp := stampOf(s.file(name))
	b, err := os.ReadFile(s.file(name))
	if err != nil {
		return err
	}
	if !utf8.Valid(b) {
		if name != s.name {
			return errors.New(tr("“{0}” is not saved as UTF-8. In Notepad, use Save As and choose UTF-8.", name))
		}
		s.stamp, s.note = stamp, tr("“{0}” is not saved as UTF-8, so the previous settings are still in use. In Notepad, use Save As and choose UTF-8.", name)
		return nil
	}
	c, bad := parseConfig(string(b))
	s.c, s.stamp, s.note = c, stamp, ""
	if len(bad) > 0 {
		s.note = tr("Skipped some lines in the profile “{0}”: {1}", name, strings.Join(bad[:min(len(bad), 3)], tr(", ")))
	}
	s.remember(name)
	return nil
}

func (s *configStore) remember(name string) {
	if s.name = name; os.MkdirAll(filepath.Dir(s.state), 0o755) == nil {
		os.WriteFile(s.state, []byte(name+"\n"), 0o644)
	}
}

func (s *configStore) write(name string, c Config) error {
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	t := c.text()
	if runtime.GOOS == "windows" {
		t = strings.ReplaceAll(t, "\n", "\r\n")
	}
	tmp := s.file(name) + ".tmp"
	if err := os.WriteFile(tmp, []byte(t), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.file(name)); err != nil {
		os.Remove(tmp)
		return err
	}
	s.c, s.stamp, s.note = c, stampOf(s.file(name)), ""
	if name != s.name {
		s.remember(name)
		s.scan()
	}
	return nil
}

func (s *configStore) get() Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.c
	c.Show, c.Names = maps.Clone(c.Show), maps.Clone(c.Names)
	return c
}

func (s *configStore) info() (name string, list []string, note string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.name, s.list, s.note
}

// set 存回目前的設定檔。name 是畫面以為自己在改的那一個，對不上就不存，免得改到別的。
func (s *configStore) set(name string, c Config) error {
	c.clean()
	s.mu.Lock()
	defer s.mu.Unlock()
	if name != "" && name != s.name {
		return errors.New(tr("The profile was switched to “{0}”, so your last change was not saved.", s.name))
	}
	return s.write(s.name, c)
}

func (s *configStore) use(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.scan(); !slices.Contains(s.list, name) {
		return errors.New(tr("Profile “{0}” was not found.", name))
	}
	return s.load(name)
}

// reload 重新讀目前的設定檔。
func (s *configStore) reload() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.load(s.name)
}

// add 把目前的設定另存成新的設定檔，並切換過去。
func (s *configStore) add(name string) error {
	name = strings.TrimSpace(name)
	if err := checkName(name); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := os.Stat(s.file(name)); err == nil {
		return errors.New(tr("“{0}” already exists.", name))
	}
	return s.write(name, s.c)
}

// refresh 檢查資料夾和目前的設定檔有沒有被外面改過，最多一秒一次。
func (s *configStore) refresh(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d := now.Sub(s.seen); d >= 0 && d < time.Second {
		return
	}
	s.seen = now
	s.scan()
	st, err := os.Stat(s.file(s.name))
	switch {
	case err != nil:
		if s.gone++; s.gone >= 2 { // 有些編輯器存檔時會先刪掉再建立，等一次再判斷
			s.gone = 0
			old := s.name
			s.fallback("")
			s.note = tr("Profile “{0}” is gone. Switched to “{1}”.", old, s.name)
		}
		return
	case st.Size() > 0 && stampOf(s.file(s.name)) != s.stamp: // 大小是 0 多半是正在存檔
		s.load(s.name)
	}
	s.gone = 0
}
