package main

import (
	"net/url"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

// 透過 MPRIS（D-Bus）讀取，Linux 桌面上的播放器和瀏覽器幾乎都支援。
const (
	mprisPrefix = "org.mpris.MediaPlayer2."
	mprisPath   = "/org/mpris/MediaPlayer2"
)

type linuxProvider struct {
	conn  *dbus.Conn
	names map[string]string // 匯流排名稱 -> 播放器顯示名稱
}

func newProvider() provider { return &linuxProvider{names: map[string]string{}} }

func (p *linuxProvider) Interval() time.Duration { return 500 * time.Millisecond }

func (p *linuxProvider) Poll() ([]Track, error) {
	if p.conn == nil || !p.conn.Connected() {
		c, err := dbus.ConnectSessionBus()
		if err != nil {
			return nil, err
		}
		p.conn = c
	}
	var all []string
	if err := p.conn.BusObject().Call("org.freedesktop.DBus.ListNames", 0).Store(&all); err != nil {
		p.conn.Close()
		p.conn = nil
		return nil, err
	}
	var out []Track
	for _, n := range all {
		if !strings.HasPrefix(n, mprisPrefix) || strings.HasSuffix(n, ".playerctld") {
			continue
		}
		o := p.conn.Object(n, mprisPath)
		if _, ok := p.names[n]; !ok {
			v, _ := o.GetProperty("org.mpris.MediaPlayer2.Identity")
			s, _ := v.Value().(string)
			p.names[n] = s
		}
		var props map[string]dbus.Variant
		if o.Call("org.freedesktop.DBus.Properties.GetAll", 0, "org.mpris.MediaPlayer2.Player").Store(&props) != nil {
			continue
		}
		out = append(out, parseMPRIS(n, p.names[n], props))
	}
	return out, nil
}

func parseMPRIS(bus, identity string, props map[string]dbus.Variant) Track {
	id := strings.TrimPrefix(bus, mprisPrefix)
	id, _, _ = strings.Cut(id, ".instance")
	t := Track{RawApp: id, AppName: identity}
	st, _ := props["PlaybackStatus"].Value().(string)
	t.Playing = st == "Playing"
	md, _ := props["Metadata"].Value().(map[string]dbus.Variant)
	str := func(k string) string { s, _ := md[k].Value().(string); return s }
	t.Title, t.Album = str("xesam:title"), str("xesam:album")
	if a, ok := md["xesam:artist"].Value().([]string); ok {
		t.Artist = strings.Join(a, ", ")
	} else {
		t.Artist = str("xesam:artist") // 少數播放器給的是單一字串
	}
	t.Dur = num(md["mpris:length"].Value()) / 1e6
	t.Pos = num(props["Position"].Value()) / 1e6
	if t.Dur < 1 || t.Dur > 7*24*3600 {
		t.Dur, t.Pos = 0, 0
	}
	if u, err := url.Parse(str("xesam:url")); err == nil {
		t.Site = u.Hostname()
	}
	if u := str("mpris:artUrl"); u != "" {
		t.ArtID = u
		t.Art = func() []byte { return loadArt(u) }
	}
	return t
}

func num(v any) float64 {
	switch n := v.(type) {
	case int64:
		return float64(n)
	case uint64:
		return float64(n)
	case int32:
		return float64(n)
	case uint32:
		return float64(n)
	case float64:
		return n
	}
	return 0
}
