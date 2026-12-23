package main

import (
	"strings"
	"time"
)

// 瀏覽器擴充功能回報的分頁。Windows 只會說是 Chrome 在播，不會說是哪個網站。
type siteTab struct {
	ID    int    `json:"id"`
	Host  string `json:"host"`
	Title string `json:"title"` // 分頁標題

	// 以下只有認得的影音網站會有
	Media  bool    `json:"media"` // 真的有影片或音樂在播
	Song   string  `json:"song"`
	Artist string  `json:"artist"`
	Album  string  `json:"album"`
	Art    string  `json:"art"`
	Pos    float64 `json:"pos"`
	Dur    float64 `json:"dur"`

	since time.Time // 開始出聲的時間
	at    time.Time // 收到的時間
}

// 擴充功能出聲時每 30 秒會補送；太久沒消息就當作瀏覽器關了。
const siteTTL = 80 * time.Second

func (t *siteTab) is(title string) bool {
	return title != "" && (t.Song == title || strings.Contains(t.Title, title))
}

func (t *siteTab) track(raw string, now time.Time) Track {
	tr := Track{RawApp: raw, Title: t.Song, Artist: t.Artist, Album: t.Album, Playing: true, Site: t.Host, ArtID: t.Art, Since: t.since}
	if tr.Title == "" {
		tr.Title = t.Title
	}
	if t.Dur >= 1 {
		tr.Dur, tr.Pos = t.Dur, t.Pos+now.Sub(t.at).Seconds()
	}
	if u := t.Art; strings.HasPrefix(u, "https://") {
		tr.Art = func() []byte { return loadArt(u) }
	}
	return tr
}

// setSites 換上某個瀏覽器最新的分頁清單。呼叫時要持有 mu。
func (c *core) setSites(browser string, tabs []siteTab, now time.Time) {
	since := map[int]time.Time{}
	for _, t := range c.sites[browser] {
		since[t.ID] = t.since
	}
	for i := range tabs {
		t := &tabs[i]
		if t.at, t.since = now, now; !since[t.ID].IsZero() {
			t.since = since[t.ID]
		}
	}
	c.sites[browser] = tabs
}

// stillPlaying 找出系統沒回報、但還在播的分頁：瀏覽器只回報最後開始播放的那個，
// 它暫停後不會改報其他分頁。paused 是已知暫停的標題，分頁的出聲狀態會慢兩秒才更新。
func (c *core) stillPlaying(browser string, paused []string, now time.Time) *siteTab {
	var best *siteTab
next:
	for i := range c.sites[browser] {
		t := &c.sites[browser][i]
		if !t.Media || now.Sub(t.at) > siteTTL || (best != nil && !t.since.After(best.since)) {
			continue
		}
		for _, p := range paused {
			if t.is(p) {
				continue next
			}
		}
		best = t
	}
	return best
}

// tabArt 找出同一首歌的分頁封面。只比對歌名：分頁標題會比歌曲資訊早換，那時的封面還是上一首的。
// 暫停後分頁不在清單裡會回傳空字串，由呼叫端保留原本的。
func (c *core) tabArt(browser, title string, now time.Time) string {
	for _, t := range c.sites[browser] {
		if t.Song == title && strings.HasPrefix(t.Art, "https://") && now.Sub(t.at) <= siteTTL {
			return t.Art
		}
	}
	return ""
}

// 擴充功能的 ID 由 chrome-extension/manifest.json 裡的 key 決定，每台電腦都一樣。
const extensionOrigin = "chrome-extension://jdgdfoicfpnkognieikhadhahnoeobef"

var browsers = map[string]bool{"chrome": true, "edge": true, "brave": true, "opera": true, "vivaldi": true, "firefox": true, "safari": true}

// 子網域較明確的放前面。
var knownSites = []struct{ host, name, color string }{
	{"music.youtube.com", "YouTube Music", "#ff4e45"},
	{"youtube.com", "YouTube", "#ff4e45"},
	{"youtu.be", "YouTube", "#ff4e45"},
	{"bilibili.com", "Bilibili", "#00aeec"},
	{"twitch.tv", "Twitch", "#a970ff"},
	{"open.spotify.com", "Spotify", "#1ed760"},
	{"soundcloud.com", "SoundCloud", "#ff7733"},
	{"nicovideo.jp", "niconico", "#d9d9d9"},
	{"netflix.com", "Netflix", "#ff4e57"},
	{"disneyplus.com", "Disney+", "#6fb1ff"},
	{"ani.gamer.com.tw", "動畫瘋", "#3fc8d4"},
	{"music.apple.com", "Apple Music", "#ff6b81"},
	{"deezer.com", "Deezer", "#b77bff"},
	{"tidal.com", "TIDAL", "#e8e8e8"},
	{"kkbox.com", "KKBOX", "#3fc8f4"},
	{"bandcamp.com", "Bandcamp", "#4cc3d9"},
	{"vimeo.com", "Vimeo", "#4cc9ff"},
	{"kick.com", "Kick", "#7dff4d"},
	{"x.com", "X", "#e8e8e8"},
	{"instagram.com", "Instagram", "#ff6fa5"},
	{"facebook.com", "Facebook", "#6fa8ff"},
	{"tiktok.com", "TikTok", "#ff5a7d"},
}

func siteInfo(host string) (name, color string) {
	for _, s := range knownSites {
		if host == s.host || strings.HasSuffix(host, "."+s.host) {
			return s.name, s.color
		}
	}
	return strings.TrimPrefix(strings.TrimPrefix(host, "www."), "m."), "#c9c9c9"
}

// assignSites 把分頁對應到正在播放的瀏覽器。呼叫時要持有 mu。
func (c *core) assignSites() {
	for id, s := range c.srcs {
		if !browsers[id] {
			continue
		}
		if s.t.Site != "" { // 系統自己就有提供（Linux）
			s.site = s.t.Site
			continue
		}
		if !s.t.Playing { // 暫停後分頁就不出聲了，保留原本的
			continue
		}
		found := ""
		tabs := c.sites[id]
		for _, t := range tabs {
			if t.is(s.t.Title) {
				found = t.Host
				break
			}
		}
		if found == "" && s.site == "" && len(tabs) == 1 { // 對不上標題時才用猜的，不蓋掉已經知道的
			found = tabs[0].Host
		}
		if found != "" {
			s.site = found
		}
	}
}
