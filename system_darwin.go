package main

import (
	"bytes"
	"encoding/xml"
	"os"
	"os/exec"
	"path/filepath"
)

func openBrowser(url string) { exec.Command("open", url).Start() }

func fatal(msg string) {
	os.Stderr.WriteString(msg + "\n")
	exec.Command("osascript", "-e", "on run argv", "-e",
		`display alert "OBS 正在播放" message (item 1 of argv)`, "-e", "end run", msg).Run()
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
