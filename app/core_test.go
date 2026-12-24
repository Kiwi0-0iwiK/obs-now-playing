package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

type fakeProv struct{ ts []Track }

func (f *fakeProv) Poll() ([]Track, error)  { return f.ts, nil }
func (f *fakeProv) Interval() time.Duration { return time.Second }

func testConfig(dir string) *configStore { return openConfig(filepath.Join(dir, "profiles"), dir) }

func testCore(t *testing.T) *core {
	return newCore(testConfig(t.TempDir()), &fakeProv{})
}

func pick(c *core) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if s := c.choose(c.cfg.get()); s != nil {
		c.lastNow = s.info.ID
		return s.info.ID
	}
	return ""
}

func TestChoose(t *testing.T) {
	c := testCore(t)
	t0 := time.Now()
	sp := Track{RawApp: "Spotify.exe", Title: "a", Playing: true}
	fb := Track{RawApp: "foobar2000.exe", Title: "b", Playing: true}
	ch := Track{RawApp: "Chrome.UserData.Profile11", Title: "私人影片", Playing: true}

	c.update([]Track{ch}, nil, t0)
	if g := pick(c); g != "" {
		t.Fatal("瀏覽器預設不該顯示，卻選了", g)
	}
	c.update([]Track{ch, sp}, nil, t0.Add(time.Second))
	if g := pick(c); g != "spotify" {
		t.Fatal(g)
	}
	c.update([]Track{ch, sp, fb}, nil, t0.Add(2*time.Second))
	if g := pick(c); g != "foobar2000" {
		t.Fatal("要跟最近開始播放的，得到", g)
	}
	fb.Playing, sp.Playing = false, false
	c.update([]Track{ch, sp, fb}, nil, t0.Add(3*time.Second))
	if g := pick(c); g != "foobar2000" {
		t.Fatal("都暫停時要停在剛才那首，得到", g)
	}
	cfg := c.cfg.get()
	cfg.Pick = "chrome"
	c.cfg.set("", cfg)
	if g := pick(c); g != "chrome" {
		t.Fatal("指定的程式一定要顯示，得到", g)
	}
	c.update([]Track{sp}, nil, t0.Add(4*time.Second))
	if g := pick(c); g != "" {
		t.Fatal("指定的程式關掉後不該改顯示別的，得到", g)
	}
}

func TestChanging(t *testing.T) {
	c := testCore(t)
	t0 := time.Now()
	tr := Track{RawApp: "Spotify", Title: "a", Playing: true}
	if !c.update([]Track{tr}, nil, t0) || c.update([]Track{tr}, nil, t0.Add(time.Second)) {
		t.Fatal("第一次要算有變化，沒變時不算")
	}
	tr.Playing, tr.Changing = false, true
	if c.update([]Track{tr}, nil, t0.Add(2*time.Second)); !c.srcs["spotify"].t.Playing {
		t.Fatal("換歌途中不該當成暫停")
	}
	tr.Changing = false
	if !c.update([]Track{tr}, nil, t0.Add(3*time.Second)) || c.srcs["spotify"].t.Playing {
		t.Fatal("真的暫停要馬上反映")
	}
}

func TestSites(t *testing.T) {
	c := testCore(t)
	t0 := time.Now()
	set := func(tabs ...siteTab) { c.setSites("chrome", tabs, t0); c.assignSites() }
	tr := Track{RawApp: "Chrome", Title: "歌A", Playing: true}
	c.update([]Track{tr}, nil, t0)
	set(siteTab{Host: "example.com", Title: "別的"}, siteTab{Host: "www.bilibili.com", Title: "歌A_哔哩哔哩"})
	if g := c.srcs["chrome"].site; g != "www.bilibili.com" {
		t.Fatal("兩個分頁時要用標題對應，得到", g)
	}
	tr.Playing = false
	c.update([]Track{tr}, nil, t0.Add(time.Second))
	set()
	if c.srcs["chrome"].site == "" {
		t.Fatal("暫停後要保留網站名稱")
	}
	tr.Title, tr.Playing = "歌B", true
	c.update([]Track{tr}, nil, t0.Add(2*time.Second))
	if g := c.srcs["chrome"].site; g != "" {
		t.Fatal("換歌後對不上就不能沿用，得到", g)
	}
	set(siteTab{Host: "music.youtube.com", Title: "YouTube Music"})
	if n, _ := siteInfo(c.srcs["chrome"].site); n != "YouTube Music" {
		t.Fatal(n)
	}
	for h, want := range map[string]string{"www.youtube.com": "YouTube", "m.bilibili.com": "Bilibili", "notyoutube.com": "notyoutube.com", "www.example.com": "example.com"} {
		if n, _ := siteInfo(h); n != want {
			t.Error(h, n)
		}
	}
}

func TestExtensionOrigin(t *testing.T) {
	s := &server{core: testCore(t), host: "127.0.0.1:47474"}
	for _, x := range []struct {
		path, origin string
		want         int
	}{{"/api/site", extensionOrigin, 204}, {"/api/site", "chrome-extension://other", 403}, {"/api/config", extensionOrigin, 403}} {
		r := httptest.NewRequest("POST", x.path, strings.NewReader("[]"))
		r.Host = "127.0.0.1:47474"
		r.Header.Set("Origin", x.origin)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.handler().ServeHTTP(w, r)
		if w.Code != x.want {
			t.Error(x, w.Code)
		}
	}
}

func TestNames(t *testing.T) {
	c := testCore(t)
	cl := c.join("settings")
	ov := c.join("overlay")
	get := func(cl *client) (st stateJSON) {
		if err := json.Unmarshal(<-cl.ch, &st); err != nil {
			t.Fatal(err)
		}
		return
	}
	set := func(id, name string) {
		cfg := c.cfg.get()
		cfg.Names[id] = name
		cfg.Pick = "auto"
		cfg.Show["mpchc"], cfg.Show["chrome"] = true, true
		if err := c.cfg.set("", cfg); err != nil {
			t.Fatal(err)
		}
		c.broadcast()
	}
	c.update([]Track{{RawApp: "mpc-hc64.exe", Title: "第1集.mp4", Playing: true}}, nil, time.Now())
	set("mpchc", "  我的播放器 ")
	st := get(cl)
	if st.Now.App != "我的播放器" || st.Now.Title != "第1集" || st.Apps[0].Orig != "MPC-HC" {
		t.Fatalf("%+v %+v", st.Now, st.Apps)
	}
	if o := get(ov); o.Now.App != "我的播放器" || o.Cfg.Names != nil {
		t.Fatalf("%+v", o)
	}
	set("mpchc", "")
	if st = get(cl); st.Now.App != "MPC-HC" || len(st.Cfg.Names) != 0 {
		t.Fatalf("留空要用回原名：%+v", st)
	}
	c.update([]Track{{RawApp: "Chrome", Title: "a.mp4", Playing: true, Site: "www.youtube.com"}}, nil, time.Now())
	set("site:YouTube", "水管")
	if st = get(cl); st.Now.App != "水管" || st.Now.Title != "a.mp4" || st.Apps[0].SiteOrig != "YouTube" {
		t.Fatalf("%+v %+v", st.Now, st.Apps)
	}
	for in, want := range map[string]string{".mp4": ".mp4", "Vol.2": "Vol.2", "歌.FLAC": "歌", "a.b.mkv": "a.b"} {
		if g := trimExt(in); g != want {
			t.Error(in, g)
		}
	}
}

func TestStillPlayingTab(t *testing.T) {
	c := testCore(t)
	t0 := time.Now()
	at := func(s int) time.Time { return t0.Add(time.Duration(s) * time.Second) }
	a := siteTab{ID: 1, Host: "www.youtube.com", Title: "歌A - YouTube", Media: true, Song: "歌A", Artist: "甲", Pos: 5, Dur: 100}
	b := siteTab{ID: 2, Host: "www.bilibili.com", Title: "歌B_哔哩哔哩", Media: true}
	meet := siteTab{ID: 3, Host: "meet.google.com", Title: "Meet - 私人會議"}
	smtc := func(playing bool, s int) {
		c.update([]Track{{RawApp: "Chrome", Title: "歌B", Playing: playing}}, nil, at(s))
	}
	want := func(title, site string, playing bool) {
		t.Helper()
		if s := c.srcs["chrome"]; s.t.Title != title || s.site != site || s.t.Playing != playing {
			t.Fatalf("要 %s %s %v，得到 %+v %s", title, site, playing, s.t, s.site)
		}
	}
	c.setSites("chrome", []siteTab{a}, at(0))
	c.setSites("chrome", []siteTab{a, b, meet}, at(2))
	smtc(true, 3)
	want("歌B", "www.bilibili.com", true)
	smtc(false, 4) // B 暫停，但它的分頁還沒標成沒聲音
	want("歌A", "www.youtube.com", true)
	if s := c.srcs["chrome"]; s.t.Pos != 7 || s.t.Artist != "甲" || !s.started.Equal(at(0)) {
		t.Fatalf("%+v %v", s.t, s.started)
	}
	smtc(true, 5)
	want("歌B", "www.bilibili.com", true)
	if s := c.srcs["chrome"]; !s.started.Equal(at(5)) {
		t.Fatal("B 重新播放要算最近開始的", s.started)
	}
	c.setSites("chrome", []siteTab{meet}, at(6))
	smtc(false, 7) // 認不得的網站不能拿來顯示
	want("歌B", "www.bilibili.com", false)
	c.setSites("edge", []siteTab{a}, at(8)) // 別的瀏覽器的分頁不算
	smtc(false, 9)
	want("歌B", "www.bilibili.com", false)
	c.setSites("chrome", []siteTab{a}, at(10))
	smtc(false, 11)
	want("歌A", "www.youtube.com", true)
	smtc(false, 200) // 太久沒消息
	want("歌B", "", false)
}

// Mac 的瀏覽器沒有系統封面，要用擴充功能給的；暫停後要留著，換歌要換掉。
func TestTabArt(t *testing.T) {
	c := testCore(t)
	t0 := time.Now()
	const u1, u2 = "https://127.0.0.1:1/1", "https://127.0.0.1:1/2" // 連不上，只看選了哪個網址
	step := func(s int, title string, playing bool, want string, tabs ...siteTab) {
		t.Helper()
		now := t0.Add(time.Duration(s) * time.Second)
		c.setSites("chrome", tabs, now)
		c.update([]Track{{RawApp: "com.google.Chrome", Title: title, Playing: playing}}, nil, now)
		if got := c.srcs["chrome"].t.ArtID; got != want {
			t.Fatalf("第 %d 秒要 %q，得到 %q", s, want, got)
		}
	}
	tab := siteTab{ID: 1, Host: "www.youtube.com", Title: "歌A - YouTube", Media: true, Song: "歌A", Art: u1}
	step(0, "歌A", true, "")
	step(1, "歌A", true, u1, tab)
	step(2, "歌A", false, u1)
	tab.Title = "歌B - YouTube" // 分頁標題先換，歌曲資訊還是上一首
	step(3, "歌B", true, "", tab)
	tab.Song, tab.Art = "歌B", u2
	step(4, "歌B", true, u2, tab)
	own := func() []byte { return nil }
	c.update([]Track{{RawApp: "Chrome", Title: "歌B", Playing: true, ArtID: "sys", Art: own}}, nil, t0.Add(5*time.Second))
	if got := c.srcs["chrome"].t.ArtID; got != "sys" {
		t.Fatal("系統有給封面時要用系統的", got)
	}
}

// Mac 一次只回報一個程式：Safari 在播時，Chrome 要靠擴充功能補上。
func TestSolo(t *testing.T) {
	c := testCore(t)
	t0 := time.Now()
	tab := siteTab{ID: 1, Host: "www.youtube.com", Title: "歌A - YouTube", Media: true, Song: "歌A", Artist: "甲"}
	safari := []Track{{RawApp: "com.apple.Safari", Title: "歌S", Playing: true}}
	chrome := []Track{{RawApp: "com.google.Chrome", Title: "歌A", Artist: "甲", Playing: true}}
	cfg := c.cfg.get()
	cfg.Show = map[string]bool{"chrome": true}
	c.cfg.set("default", cfg)

	c.solo = false
	c.setSites("chrome", []siteTab{tab}, t0)
	c.update(safari, nil, t0)
	if len(c.srcs) != 1 {
		t.Fatal("其他平台系統會全部回報，不用補", c.srcs)
	}
	c.solo = true
	c.update(chrome, nil, t0.Add(time.Second))
	started := c.srcs["chrome"].started
	c.update(safari, nil, t0.Add(2*time.Second)) // Safari 開始播，系統改報它
	s := c.srcs["chrome"]
	if len(c.srcs) != 2 || s == nil || !s.t.Playing || s.site != "www.youtube.com" || s.info.Name != "Chrome" || s.started.After(started) {
		t.Fatalf("Chrome 要留著 %+v", s)
	}
	if got := pick(c); got != "chrome" {
		t.Fatal("Safari 沒勾選時要繼續顯示 Chrome", got)
	}
	cfg.Show["safari"] = true
	c.cfg.set("default", cfg)
	if got := pick(c); got != "safari" {
		t.Fatal("都勾選時要跟著最近開始的", got)
	}
	c.setSites("chrome", nil, t0.Add(3*time.Second)) // Chrome 停了
	c.update(safari, nil, t0.Add(3*time.Second))
	if len(c.srcs) != 1 {
		t.Fatal("沒在播就不要留著", c.srcs)
	}
}

func TestMergeSameApp(t *testing.T) {
	c := testCore(t)
	c.update([]Track{
		{RawApp: "Chrome.UserData.Default", Title: "playing", Playing: true},
		{RawApp: "Chrome.UserData.Profile1", Title: "paused"},
	}, nil, time.Now())
	if s := c.srcs["chrome"]; len(c.srcs) != 1 || s.t.Title != "playing" {
		t.Fatal(c.srcs)
	}
}

func TestSeekAndArt(t *testing.T) {
	c := testCore(t)
	var b bytes.Buffer
	png.Encode(&b, image.NewGray(image.Rect(0, 0, 2, 2)))
	n := 0
	art := func() []byte { n++; return b.Bytes() }
	t0 := time.Now()
	tr := Track{RawApp: "Spotify", Title: "a", Playing: true, Pos: 10, Dur: 100, ArtID: "u1", Art: art}
	c.update([]Track{tr}, nil, t0)
	tr.Pos = 11
	c.update([]Track{tr}, nil, t0.Add(time.Second))
	if c.seek != 0 || n != 1 || len(c.art) != 1 {
		t.Fatal("正常前進不該重新對時，封面只該讀一次", c.seek, n, len(c.art))
	}
	tr.Pos = 60
	c.update([]Track{tr}, nil, t0.Add(2*time.Second))
	if c.seek != 1 {
		t.Fatal("跳轉要重新對時")
	}
	tr.Title, tr.ArtID, tr.Art = "b", "u2", func() []byte { return []byte("<html>不是圖片") }
	c.update([]Track{tr}, nil, t0.Add(3*time.Second))
	if c.srcs["spotify"].artKey != "" || len(c.art) != 0 {
		t.Fatal("不是圖片的內容不能當封面，舊封面要清掉")
	}
	n = 0
	tr.ArtID, tr.Art = "u3", func() []byte { // 第一次下載失敗
		if n++; n == 1 {
			return nil
		}
		return b.Bytes()
	}
	for i := range 4 {
		c.update([]Track{tr}, nil, t0.Add(time.Duration(4+i)*time.Second))
	}
	if c.srcs["spotify"].artKey == "" || n != 2 {
		t.Fatal("封面下載失敗要再試，成功後就不再下載", n)
	}
}

func TestImageType(t *testing.T) {
	for in, want := range map[string]string{
		"\x00\x00\x00\x20ftypavif\x00\x00\x00\x00": "image/avif",
		"\xff\xd8\xff\xe0":                         "image/jpeg",
		"\x00\x00\x00\x20ftypisom\x00\x00\x00\x00": "",
		"": "",
	} {
		if got := imageType([]byte(in)); got != want {
			t.Errorf("%q = %q，要 %q", in, got, want)
		}
	}
}

func TestIdentify(t *testing.T) {
	for raw, want := range map[string]string{
		"SpotifyAB.SpotifyMusic_zpdnekdrzrea0!Spotify": "Spotify",
		"308046B0AF4A39CB":          "Firefox",
		"MSEdge":                    "Edge",
		"mpc-hc64.exe":              "MPC-HC",
		"com.google.Chrome":         "Chrome",
		`C:\Apps\CoolPlayer.exe`:    "CoolPlayer",
		"Vendor.NicePlayer_abc!App": "NicePlayer",
		"com.apple.Music":           "Apple Music",
		"com.apple.WebKit.GPU":      "Safari",
	} {
		if g := identify(raw, "").Name; g != want {
			t.Errorf("%s: 得到 %s，要 %s", raw, g, want)
		}
	}
}

func TestConfig(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "config.json"), []byte(`{"size":130,"show":{"chrome":true}}`), 0o644)
	s := testConfig(d)
	if c := s.get(); s.name != "default" || c.Size != 130 || !c.Show["chrome"] || !c.Bar {
		t.Fatalf("舊設定要轉成 default：%s %+v", s.name, c)
	}
	c := s.get()
	c.Size, c.Color, c.Style = 9999, "red;}</style>", "nope"
	if err := s.set("default", c); err != nil {
		t.Fatal(err)
	}
	if g := testConfig(d).get(); g.Size != 200 || g.Color != "" || g.Style != "card" || !g.Show["chrome"] {
		t.Fatalf("%+v", g)
	}
	os.WriteFile(s.file("default"), []byte("\xff\xfe壞掉"), 0o644)
	if s2 := testConfig(d); s2.name != "default-2" || stampOf(s.file("default")) == "" {
		t.Fatal("讀不懂的檔案要留著，改用新的", s2.name)
	}
}

func TestProfileText(t *testing.T) {
	c := Config{Pick: "spotify", Show: map[string]bool{"chrome": true, "my app.exe": false},
		Names: map[string]string{"chrome": "我的 = 瀏覽器", "site:YouTube": "YT"}, Style: "poster", Color: "#ff7d95", Size: 77,
		Opacity: 12, Align: "tr", Time: true, Brief: true, BriefSec: 15, Font: "Noto Serif TC", CSS: ".card {\n  color: red\n}\n# not a comment"}
	got, bad := parseConfig("\ufeff" + strings.ReplaceAll(c.text(), "\n", "\r\n"))
	if !reflect.DeepEqual(got, c) || bad != nil {
		t.Fatalf("存出去再讀回來要一樣\n%+v\n%+v\n%v", c, got, bad)
	}
	for _, r := range defaultConfig().text() {
		if r > 126 {
			t.Fatalf("設定檔內容要全是英文，出現 %q", r)
		}
	}
	got, bad = parseConfig("Size = 90%\nwhat\ncolor = blue\nshow chrome = maybe\nopacity=5")
	if got.Size != 90 || got.Opacity != 5 || got.Color != "" || got.Show["chrome"] || len(bad) != 3 {
		t.Fatalf("看不懂的行要跳過並回報：%+v %q", got, bad)
	}
}

func TestProfiles(t *testing.T) {
	d := t.TempDir()
	s := testConfig(d)
	for _, n := range []string{"", "a/b", `..\x`, "CON", "nul.x", ".a", "a.", "default"} {
		if s.add(n) == nil {
			t.Errorf("不該能新增 %q", n)
		}
	}
	if err := s.add("遊戲"); err != nil {
		t.Fatal(err)
	}
	c := s.get()
	c.Size = 60
	if s.set("default", c) == nil {
		t.Fatal("畫面還停在舊的設定檔時，不能存進新的")
	}
	if err := s.set("遊戲", c); err != nil {
		t.Fatal(err)
	}
	if err := s.use("default"); err != nil || s.get().Size != 100 {
		t.Fatal("切回去要是原本的設定", err)
	}
	if s.use("../x") == nil || s.use("沒有") == nil {
		t.Fatal("只能用資料夾裡有的")
	}
	s.use("遊戲")
	if s2 := testConfig(d); s2.name != "遊戲" || s2.get().Size != 60 {
		t.Fatal("重開要記得用哪一個")
	}

	now := time.Now()
	next := func() { now = now.Add(time.Second); s.refresh(now) }
	next()
	os.WriteFile(s.file("遊戲"), []byte("size = 145\nbad"), 0o644)
	os.WriteFile(s.file("new"), []byte("size = 70"), 0o644)
	next()
	if s.get().Size != 145 || !slices.Contains(s.list, "new") || !strings.Contains(s.note, "line 2") {
		t.Fatal("外面改的檔案要馬上讀進來", s.get().Size, s.list, s.note)
	}
	os.WriteFile(s.file("遊戲"), nil, 0o644)
	next()
	if s.get().Size != 145 {
		t.Fatal("存檔存到一半不能變回預設值")
	}
	os.Remove(s.file("遊戲"))
	next()
	if s.name != "遊戲" {
		t.Fatal("第一次找不到先等一下")
	}
	next()
	if s.name != "default" || s.note == "" {
		t.Fatal("檔案被刪掉要換回 default", s.name)
	}
}

func TestGuard(t *testing.T) {
	s := &server{core: testCore(t), host: "127.0.0.1:47474", quit: func() { t.Fatal("不該被關掉") }}
	h := s.handler()
	for _, x := range []struct {
		method, host, origin, ct string
		want                     int
	}{
		{"GET", "127.0.0.1:47474", "", "", 200},
		{"GET", "evil.example", "", "", 403},
		{"POST", "127.0.0.1:47474", "https://evil.example", "application/json", 403},
		{"POST", "127.0.0.1:47474", "", "text/plain", 403},
		{"POST", "localhost:47474", "http://localhost:47474", "application/json", 204},
	} {
		path := "/"
		if x.method == "POST" {
			path = "/api/config"
		}
		r := httptest.NewRequest(x.method, path, strings.NewReader("{}"))
		r.Host = x.host
		r.Header.Set("Origin", x.origin)
		r.Header.Set("Content-Type", x.ct)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != x.want {
			t.Errorf("%+v 得到 %d", x, w.Code)
		}
	}
}

// 舊版還在執行時打開新版：要讓舊版結束並接手連接埠。舊版沒有 /api/version。
func TestReplaceOld(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	host := ln.Addr().String()
	url := "http://" + host + "/"
	m := http.NewServeMux()
	srv := &http.Server{Handler: m}
	m.HandleFunc("GET /api/ping", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, appID) })
	m.HandleFunc("POST /api/quit", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/json" {
			t.Error("舊版只收 application/json")
		}
		time.AfterFunc(200*time.Millisecond, func() { srv.Close() })
	})
	go srv.Serve(ln)
	if !alreadyRunning(url) || runningVersion(url) != "" {
		t.Fatal("要認得沒有回報版本的舊版")
	}
	got, err := replace(url, host)
	if err != nil {
		t.Fatal(err)
	}
	got.Close()
}
