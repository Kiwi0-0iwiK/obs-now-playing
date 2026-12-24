package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// 要等 open 跑完：從 .app 啟動的程式一結束，系統會把同一組的程序一起關掉。
func openBrowser(url string) { exec.Command("open", url).Run() }

// background 回傳要放到背景執行的指令；不是從 .app 執行時回傳 nil。
// 點已經在執行的 .app 時，macOS 會改成通知原本的程式，但我們沒有視窗、收不到，
// 就會跳出「is not open anymore」。所以 .app 本身啟動完就結束，每次點都會重新執行。
func background() *exec.Cmd {
	exe, err := os.Executable()
	if err != nil || !strings.Contains(exe, ".app/Contents/MacOS/") {
		return nil
	}
	return detached(exe)
}

// detached 讓程式脫離現在的程序群組，不跟著啟動它的 .app 一起被關掉。
func detached(exe string) *exec.Cmd {
	c := exec.Command(exe, "-hidden")
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return c
}

// 從 Finder 打開的程式沒有 LANG，要問系統設定。
func systemLanguage() string {
	b, _ := exec.Command("defaults", "read", "-g", "AppleLanguages").Output()
	return strings.Trim(string(b), "() \n\t\"")
}

func fatal(msg string) {
	os.Stderr.WriteString(msg + "\n")
	exec.Command("osascript", "-e", "on run argv", "-e",
		"display alert (item 1 of argv) message (item 2 of argv)", "-e", "end run", tr("OBS Now Playing"), msg).Run()
	os.Exit(1)
}

func autostartFile() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", appID+".plist")
}

func autostartOn() bool {
	_, err := os.Stat(autostartFile())
	return err == nil
}

func setAutostart(on bool) error {
	f := autostartFile()
	if !on {
		if err := os.Remove(f); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	// 從「下載項目」直接打開時，macOS 會在每次都不同的暫時位置執行，寫進去下次就找不到
	if strings.Contains(exe, "/AppTranslocation/") {
		return errors.New(tr("Move the app to the Applications folder and open it from there first."))
	}
	if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
		return err
	}
	var q bytes.Buffer
	xml.EscapeText(&q, []byte(exe))
	return os.WriteFile(f, []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>`+appID+`</string>
<key>ProgramArguments</key><array><string>`+q.String()+`</string><string>-hidden</string></array>
<key>RunAtLoad</key><true/>
</dict></plist>
`), 0o644)
}
