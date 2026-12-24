package main

import (
	"os"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

func TestParseMPRIS(t *testing.T) {
	v := dbus.MakeVariant
	g := parseMPRIS("org.mpris.MediaPlayer2.chromium.instance42", "Chrome", map[string]dbus.Variant{
		"PlaybackStatus": v("Playing"), "Position": v(int64(5e6)),
		"Metadata": v(map[string]dbus.Variant{"xesam:title": v("T"), "xesam:artist": v([]string{"A", "B"}),
			"mpris:length": v(uint64(60e6)), "xesam:url": v("https://www.youtube.com/watch?v=x")}),
	})
	if !g.Playing || g.Pos != 5 || g.Dur != 60 || g.Artist != "A, B" || g.Site != "www.youtube.com" || g.RawApp != "chromium" {
		t.Fatalf("%+v", g)
	}
	parseMPRIS("org.mpris.MediaPlayer2.x", "", nil) // 什麼都沒給也不能當掉
}

// 在真的 D-Bus 上放一個假播放器；沒有工作階段匯流排就略過。CI 用 dbus-run-session 執行。
func TestRealBus(t *testing.T) {
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" {
		t.Skip("沒有 D-Bus 工作階段")
	}
	c, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	v := dbus.MakeVariant
	_, err = prop.Export(c, mprisPath, prop.Map{
		"org.mpris.MediaPlayer2": {"Identity": {Value: "Spotify"}},
		"org.mpris.MediaPlayer2.Player": {
			"PlaybackStatus": {Value: "Playing"}, "Position": {Value: int64(7e6)},
			"Metadata": {Value: map[string]dbus.Variant{"xesam:title": v("歌"), "mpris:length": v(int64(90e6))}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.RequestName(mprisPrefix+"spotify", dbus.NameFlagDoNotQueue); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	ts, err := newProvider().Poll()
	if err != nil || len(ts) != 1 || ts[0].Title != "歌" || ts[0].Dur != 90 || ts[0].Pos != 7 {
		t.Fatalf("%+v %v", ts, err)
	}
}
