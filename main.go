// obs-now-playing：在 OBS 顯示電腦正在播放的音樂。
package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var version = "dev"

func main() {
	port := flag.Int("port", 47474, "本機網頁的連接埠")
	hidden := flag.Bool("hidden", false, "啟動時不要打開設定頁（開機啟動用）")
	data := flag.String("data", "", "設定改放在這個資料夾")
	dump := flag.Bool("dump", false, "印出目前讀到的播放資訊就結束")
	ver := flag.Bool("version", false, "印出版本")
	flag.Parse()

	if *ver {
		fmt.Println(version)
		return
	}
	if *dump {
		dumpTracks()
		return
	}

	host := fmt.Sprintf("127.0.0.1:%d", *port)
	url := "http://" + host + "/"
	ln, err := net.Listen("tcp", host)
	if err != nil {
		if alreadyRunning(url) { // 再點一次執行檔就是打開設定頁
			if !*hidden {
				openBrowser(url)
			}
			return
		}
		fatal(fmt.Sprintf("連接埠 %d 被別的程式占用了，沒辦法啟動。\n%v", *port, err))
	}

	state, profiles := *data, filepath.Join(*data, "profiles")
	if state == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			dir = "."
		}
		state = filepath.Join(dir, appID)
		profiles = profilesDir(state)
	}
	c := newCore(openConfig(profiles, state), newProvider())
	c.auto = autostartOn()
	if c.auto {
		setAutostart(true) // 執行檔被搬過位置時順便更新路徑
	}
	go c.run()

	s := &server{core: c, host: host, quit: func() { os.Exit(0) }}
	if !*hidden {
		openBrowser(url)
	}
	srv := &http.Server{Handler: s.handler(), ReadHeaderTimeout: 5 * time.Second}
	fatal(srv.Serve(ln).Error())
}

func alreadyRunning(url string) bool {
	cl := http.Client{Timeout: 2 * time.Second}
	r, err := cl.Get(url + "api/ping")
	if err != nil {
		return false
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(r.Body, 100))
	return strings.TrimSpace(string(b)) == appID
}

func dumpTracks() {
	ts, err := newProvider().Poll()
	if err != nil {
		fmt.Println("錯誤:", err)
	}
	for _, t := range ts {
		n := 0
		if t.Art != nil {
			n = len(t.Art())
		}
		fmt.Printf("%s (%s) playing=%v pos=%.1f dur=%.1f art=%d bytes\n  %q / %q / %q\n",
			identify(t.RawApp, t.AppName).Name, t.RawApp, t.Playing, t.Pos, t.Dur, n, t.Title, t.Artist, t.Album)
	}
	fmt.Println("共", len(ts), "筆")
}
