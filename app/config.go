package main

import (
	"regexp"
	"strings"
)

type Config struct {
	Pick     string            `json:"pick"`  // "auto" 或某個程式的 ID
	Show     map[string]bool   `json:"show"`  // 自動模式下可以顯示的程式
	Names    map[string]string `json:"names"` // 自訂的顯示名稱；網站用 "site:" 開頭
	Style    string            `json:"style"` // card pill disc poster line
	Color    string            `json:"color"` // 空字串代表跟著封面
	Size     int               `json:"size"`
	Opacity  int               `json:"opacity"`
	Align    string            `json:"align"` // bl br tl tr
	Bar      bool              `json:"bar"`
	Time     bool              `json:"time"`
	App      bool              `json:"app"`
	Hide     bool              `json:"hide"`
	Brief    bool              `json:"brief"`    // 只在換歌時出現
	BriefSec int               `json:"briefSec"` // 出現幾秒
	Motion   bool              `json:"motion"`
	Font     string            `json:"font"`
	CSS      string            `json:"css"`
}

func defaultConfig() Config {
	return Config{Pick: "auto", Show: map[string]bool{}, Names: map[string]string{}, Style: "card", Size: 100, Opacity: 88,
		Align: "bl", Bar: true, Time: true, App: true, Hide: true, BriefSec: 8, Motion: true}
}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func oneOf(v, def string, opts ...string) string {
	for _, o := range opts {
		if v == o {
			return v
		}
	}
	return def
}

func (c *Config) clean() {
	if c.Pick == "" {
		c.Pick = "auto"
	}
	if c.Show == nil {
		c.Show = map[string]bool{}
	}
	if c.Names == nil {
		c.Names = map[string]string{}
	}
	for id, n := range c.Names { // 空白代表用回原本的名稱
		n = strings.Join(strings.Fields(n), " ")
		if r := []rune(n); len(r) > 40 {
			n = string(r[:40])
		}
		if c.Names[id] = n; n == "" {
			delete(c.Names, id)
		}
	}
	c.Style = oneOf(c.Style, "card", "card", "pill", "disc", "poster", "line")
	c.Align = oneOf(c.Align, "bl", "bl", "br", "tl", "tr")
	if !hexColor.MatchString(c.Color) {
		c.Color = ""
	}
	c.Size = min(max(c.Size, 50), 200)
	c.Opacity = min(max(c.Opacity, 0), 100)
	c.BriefSec = min(max(c.BriefSec, 3), 30)
	c.Font = strings.TrimSpace(c.Font)
	if len(c.Font) > 200 {
		c.Font = ""
	}
	if len(c.CSS) > 20000 {
		c.CSS = c.CSS[:20000]
	}
}
