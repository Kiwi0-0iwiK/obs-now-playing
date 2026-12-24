// obs-now-playing：在 OBS 顯示電腦正在播放的音樂。
package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var version = "dev"

func main() {
	port := flag.Int("port", 47474, "port of the local web page")
	hidden := flag.Bool("hidden", false, "start without opening the settings page")
	data := flag.String("data", "", "keep settings in this folder")
	dump := flag.Bool("dump", false, "print what is playing and exit")
	ver := flag.Bool("version", false, "print the version")
	flag.Parse()

	if *ver {
		fmt.Println(version)
		return
	}
	if *dump {
		dumpTracks()
		return
	}

	state := *data
	if state == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			dir = "."
		}
		state = filepath.Join(dir, appID)
	}
	loadLanguage(state)

	host := fmt.Sprintf("127.0.0.1:%d", *port)
	url := "http://" + host + "/"
	if !*hidden {
		if cmd := background(); cmd != nil {
			launch(cmd, url)
			return
		}
	}
	ln, err := net.Listen("tcp", host)
	if err != nil && alreadyRunning(url) {
		if runningVersion(url) == version { // 再點一次執行檔就是打開設定頁
			if !*hidden {
				openBrowser(url)
			}
			return
		}
		if ln, err = replace(url, host); err != nil {
			fatal(tr("Another version is still running and could not be closed. Press Quit on its settings page, then open this one again.") + "\n" + err.Error())
		}
	}
	if err != nil {
		fatal(tr("Cannot start: port {0} is used by another program.", *port) + "\n" + err.Error())
	}

	profiles := filepath.Join(state, "profiles")
	if *data == "" {
		profiles = profilesDir(state)
	}
	c := newCore(openConfig(profiles, state), newProvider())
	c.auto = autostartOn()
	if c.auto && *data == "" {
		setAutostart(true) // 執行檔被搬過位置時順便更新路徑
	}
	go c.run()
	if exe, err := exePath(); err == nil {
		go cleanUpdate(exe)
	}

	s := &server{core: c, host: host, state: state, quit: func() { os.Exit(0) }}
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

// launch 把真正的程式放到背景，等它準備好就打開設定頁。只有 Mac 的 .app 需要，見 background。
func launch(cmd *exec.Cmd, url string) {
	if runningVersion(url) != version {
		cmd.Args = append(cmd.Args, os.Args[1:]...)
		if err := cmd.Start(); err != nil {
			fatal(tr("Cannot start.") + "\n" + err.Error())
		}
		done := make(chan bool)
		go func() { cmd.Wait(); close(done) }()
		for end := time.Now().Add(15 * time.Second); runningVersion(url) != version; {
			select {
			case <-done: // 啟動失敗，它自己會跳出原因
				return
			case <-time.After(100 * time.Millisecond):
			}
			if time.Now().After(end) {
				fatal(tr("The app took too long to start. Please open it again."))
			}
		}
	}
	openBrowser(url)
}

// runningVersion 問執行中的程式是哪個版本；0.5.3 以前沒有這個網址，會得到空字串。
func runningVersion(url string) string {
	cl := http.Client{Timeout: 2 * time.Second}
	r, err := cl.Get(url + "api/version")
	if err != nil {
		return ""
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return ""
	}
	b, _ := io.ReadAll(io.LimitReader(r.Body, 100))
	return strings.TrimSpace(string(b))
}

// replace 請執行中的另一個版本結束，再接手它的連接埠。不這樣做的話，更新後打開新版只會叫出舊版的設定頁。
func replace(url, host string) (ln net.Listener, err error) {
	cl := http.Client{Timeout: 2 * time.Second}
	r, err := cl.Post(url+"api/quit", "application/json", strings.NewReader("{}"))
	if err != nil {
		return nil, err
	}
	r.Body.Close()
	for range 50 {
		if ln, err = net.Listen("tcp", host); err == nil {
			return ln, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil, err
}

func dumpTracks() {
	ts, err := newProvider().Poll()
	if err != nil {
		fmt.Println("error:", err)
	}
	for _, t := range ts {
		n := 0
		if t.Art != nil {
			n = len(t.Art())
		}
		fmt.Printf("%s (%s) playing=%v pos=%.1f dur=%.1f art=%d bytes\n  %q / %q / %q\n",
			identify(t.RawApp, t.AppName).Name, t.RawApp, t.Playing, t.Pos, t.Dur, n, t.Title, t.Artist, t.Album)
	}
	fmt.Println(len(ts), "found")
}
