package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

func openBrowser(url string) {
	if exec.Command("xdg-open", url).Start() != nil {
		fmt.Println(tr("Settings page:"), url)
	}
}

func fatal(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	exec.Command("notify-send", tr("OBS Now Playing"), msg).Run()
	os.Exit(1)
}

func autostartFile() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "autostart", appID+".desktop")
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
	q := strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "`", "\\\\`", "$", `\\$`, "%", "%%").Replace(exe)
	return os.WriteFile(f, []byte("[Desktop Entry]\nType=Application\nName=OBS Now Playing\nExec=\""+q+"\" -hidden\nX-GNOME-Autostart-enabled=true\n"), 0o644)
}

func background() *exec.Cmd { return nil }

// detached 讓程式不跟著開它的終端機一起結束。
func detached(exe string) *exec.Cmd {
	c := exec.Command(exe, "-hidden")
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return c
}

func systemLanguage() string {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}
