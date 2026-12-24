package main

import (
	"encoding/base64"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const maxArt = 8 << 20

// loadArt 讀取播放器給的封面網址：http(s)、本機檔案或 data URI。
func loadArt(u string) []byte {
	switch {
	case strings.HasPrefix(u, "http://"), strings.HasPrefix(u, "https://"):
		cl := http.Client{Timeout: 4 * time.Second}
		r, err := cl.Get(u)
		if err != nil {
			return nil
		}
		defer r.Body.Close()
		if r.StatusCode != http.StatusOK {
			return nil
		}
		b, _ := io.ReadAll(io.LimitReader(r.Body, maxArt))
		return b
	case strings.HasPrefix(u, "file://"):
		p, err := url.Parse(u)
		if err != nil {
			return nil
		}
		f, err := os.Open(p.Path)
		if err != nil {
			return nil
		}
		defer f.Close()
		b, _ := io.ReadAll(io.LimitReader(f, maxArt))
		return b
	case strings.HasPrefix(u, "data:"):
		if _, d, ok := strings.Cut(u, ";base64,"); ok {
			b, _ := base64.StdEncoding.DecodeString(d)
			return b
		}
	}
	return nil
}
