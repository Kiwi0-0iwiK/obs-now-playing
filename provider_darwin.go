package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// macOS 15.4 起，一般程式不能直接讀系統的播放資訊，但系統內建的 osascript 可以。
//
//go:embed nowplaying_darwin.js
var macScript string

type macProvider struct{}

func newProvider() provider { return macProvider{} }

// 每次都要開一個 osascript，間隔拉長一點；進度條由畫面自己推算。
func (macProvider) Interval() time.Duration { return 3 * time.Second }

type macTrack struct {
	ID, Name, Title, Artist, Album, Art string
	Playing                             bool
	Pos, Dur                            float64
}

func (macProvider) Poll() ([]Track, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/osascript", "-l", "JavaScript", "-")
	cmd.Stdin = strings.NewReader(macScript)
	b, err := cmd.Output()
	if err != nil {
		if e, ok := err.(*exec.ExitError); ok {
			err = fmt.Errorf("%s", strings.TrimSpace(string(e.Stderr)))
		}
		return nil, err
	}
	return parseMac(b)
}

func parseMac(b []byte) ([]Track, error) {
	var ms []macTrack
	if err := json.Unmarshal(b, &ms); err != nil {
		return nil, err
	}
	var out []Track
	for _, m := range ms {
		t := Track{RawApp: m.ID, AppName: m.Name, Title: m.Title, Artist: m.Artist, Album: m.Album,
			Playing: m.Playing, Pos: m.Pos, Dur: m.Dur}
		if t.Dur < 1 || t.Dur > 7*24*3600 {
			t.Dur, t.Pos = 0, 0
		}
		switch {
		case m.Art != "":
			t.ArtID = m.Art
			t.Art = func() []byte { return loadArt(m.Art) }
		case m.ID == "com.apple.Music":
			t.ArtID = m.Title + "\x00" + m.Album
			t.Art = musicArt
		}
		out = append(out, t)
	}
	return out, nil
}

// musicArt 請「音樂」把目前歌曲的封面寫到暫存檔再讀回來。
func musicArt() []byte {
	dir, err := os.MkdirTemp("", appID)
	if err != nil {
		return nil
	}
	defer os.RemoveAll(dir)
	f := filepath.Join(dir, "cover")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	exec.CommandContext(ctx, "/usr/bin/osascript", "-e", `on run argv
tell application id "com.apple.Music" to set d to raw data of artwork 1 of current track
set h to open for access POSIX file (item 1 of argv) with write permission
write d to h
close access h
end run`, f).Run()
	return loadArt("file://" + f)
}
