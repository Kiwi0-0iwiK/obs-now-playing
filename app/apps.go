package main

import "strings"

// appInfo 描述一個認得的播放程式。Music 為 true 的預設就會顯示，
// 其餘（瀏覽器、影片播放器、不認得的）要使用者自己打開，避免把私人影片標題播出去。
type appInfo struct {
	ID    string
	Name  string
	Color string
	Music bool
	match []string
}

// 順序有意義：越明確的放越前面。
var knownApps = []appInfo{
	{"spotify", "Spotify", "#1ed760", true, []string{"spotify"}},
	{"ytmusic", "YouTube Music", "#ff4e45", true, []string{"youtubemusic", "youtube-music", "youtube music", "ytmdesktop"}},
	{"applemusic", "Apple Music", "#ff6b81", true, []string{"applemusic", "com.apple.music", "itunes", "cider"}},
	{"tidal", "TIDAL", "#e8e8e8", true, []string{"tidal"}},
	{"deezer", "Deezer", "#b77bff", true, []string{"deezer"}},
	{"kkbox", "KKBOX", "#3fc8f4", true, []string{"kkbox"}},
	{"qqmusic", "QQ Music", "#ffd84d", true, []string{"qqmusic"}},
	{"netease", "NetEase Cloud Music", "#ff5a5a", true, []string{"cloudmusic", "netease"}},
	{"foobar2000", "foobar2000", "#d9d9d9", true, []string{"foobar"}},
	{"musicbee", "MusicBee", "#ffb84d", true, []string{"musicbee"}},
	{"aimp", "AIMP", "#ff9a3d", true, []string{"aimp"}},
	{"winamp", "Winamp", "#ffb84d", true, []string{"winamp"}},
	{"rhythmbox", "Rhythmbox", "#ffd166", true, []string{"rhythmbox"}},
	{"strawberry", "Strawberry", "#ff6b81", true, []string{"strawberry"}},
	{"vlc", "VLC", "#ff9a3d", false, []string{"vlc", "videolan"}},
	{"mpchc", "MPC-HC", "#9fc4ff", false, []string{"mpc-hc", "mpc-be"}},
	{"mpv", "mpv", "#c58bff", false, []string{"mpv"}},
	{"mediaplayer", "Media Player", "#ff9a5c", false, []string{"zunemusic", "zunevideo"}},
	{"edge", "Edge", "#4cc2ff", false, []string{"msedge", "microsoft.edge", "edgemac", "microsoft-edge"}},
	{"brave", "Brave", "#ff7a4d", false, []string{"brave"}},
	{"opera", "Opera", "#ff5a6b", false, []string{"opera"}},
	{"vivaldi", "Vivaldi", "#ff6b6b", false, []string{"vivaldi"}},
	{"firefox", "Firefox", "#ff9a3d", false, []string{"firefox", "308046b0af4a39cb"}},
	{"chrome", "Chrome", "#6fa8ff", false, []string{"chrome", "chromium"}},
	{"safari", "Safari", "#5cc0ff", false, []string{"safari", "com.apple.webkit"}},
}

// identify 把系統給的識別字串（AUMID、bundle ID、MPRIS 名稱）轉成固定的 ID 與好讀的名稱。
func identify(raw, display string) appInfo {
	l := strings.ToLower(raw)
	for _, a := range knownApps {
		for _, m := range a.match {
			if strings.Contains(l, m) {
				a.Name = tr(a.Name)
				return a
			}
		}
	}
	name := display
	if name == "" {
		name = prettify(raw)
	}
	return appInfo{ID: l, Name: name, Color: "#c9c9c9"}
}

// appName 由 ID 查名稱，不認得就整理成好讀的樣子。
func appName(id string) string {
	for _, a := range knownApps {
		if a.ID == id {
			return tr(a.Name)
		}
	}
	return prettify(id)
}

func prettify(raw string) string {
	s := raw
	if i := strings.LastIndex(s, "!"); i >= 0 && !strings.EqualFold(s[i+1:], "app") {
		s = s[i+1:]
	} else if i >= 0 {
		s = s[:i]
	}
	if i := strings.LastIndexAny(s, `\/`); i >= 0 {
		s = s[i+1:]
	}
	if strings.HasSuffix(strings.ToLower(s), ".exe") {
		s = s[:len(s)-4]
	}
	if i := strings.Index(s, "_"); i > 0 { // Publisher.App_hash
		s = s[:i]
	}
	if i := strings.LastIndex(s, "."); i >= 0 && i < len(s)-1 {
		s = s[i+1:]
	}
	if s == "" {
		return raw
	}
	return s
}
