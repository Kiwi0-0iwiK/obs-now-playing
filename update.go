package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// 更新只在使用者按下按鈕時才會連線，平常完全不檢查。測試時用 -ldflags 換掉網址。
var updateURL = "https://api.github.com/repos/Kiwi0-0iwiK/obs-now-playing/releases/latest"

const (
	binName      = "obs-now-playing"
	appPrefix    = "OBS Now Playing.app/Contents/"
	updatePrefix = ".obs-now-playing-update-"
	maxPackage   = 100 << 20
)

//go:embed chrome-extension/manifest.json
var extManifest []byte

type release struct {
	Tag    string `json:"tag_name"`
	Page   string `json:"html_url"`
	Assets []struct {
		Name   string `json:"name"`
		URL    string `json:"browser_download_url"`
		Digest string `json:"digest"`
	} `json:"assets"`
}

type updater struct {
	mu    sync.Mutex
	found *release
}

func packageName() string {
	switch {
	case runtime.GOOS == "windows":
		return binName + "-windows.zip"
	case runtime.GOOS == "darwin":
		return binName + "-mac.zip"
	case runtime.GOARCH == "arm64":
		return binName + "-linux-arm64.tar.gz"
	}
	return binName + "-linux-x64.tar.gz"
}

// newer 比較 1.2.3 這種版本號；看不懂的部分當成 0。
func newer(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range 3 {
		var n, m int
		if i < len(x) {
			n, _ = strconv.Atoi(x[i])
		}
		if i < len(y) {
			m, _ = strconv.Atoi(y[i])
		}
		if n != m {
			return n > m
		}
	}
	return false
}

func fetch(url string, limit int64, timeout time.Duration) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", binName)
	r, err := (&http.Client{Timeout: timeout}).Do(req)
	if err != nil {
		return nil, errors.New("連不上 GitHub，請確認網路後再試一次。")
	}
	defer r.Body.Close()
	switch {
	case r.StatusCode == http.StatusForbidden || r.StatusCode == http.StatusTooManyRequests:
		return nil, errors.New("GitHub 暫時不接受查詢，請過一小時再試。")
	case r.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("GitHub 回應 %s", r.Status)
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if err != nil {
		return nil, errors.New("下載到一半斷線了，請再試一次。")
	}
	if int64(len(b)) > limit {
		return nil, errors.New("下載的檔案太大，不像是正確的更新檔。")
	}
	return b, nil
}

func (u *updater) check() (*release, error) {
	b, err := fetch(updateURL, 1<<20, 15*time.Second)
	if err != nil {
		return nil, err
	}
	var r release
	if json.Unmarshal(b, &r) != nil || r.Tag == "" {
		return nil, errors.New("看不懂 GitHub 的回應。")
	}
	u.found = &r
	return &r, nil
}

func (r *release) download() ([]byte, error) {
	for _, a := range r.Assets {
		if a.Name != packageName() {
			continue
		}
		b, err := fetch(a.URL, maxPackage, 5*time.Minute)
		if err != nil {
			return nil, err
		}
		if h := sha256.Sum256(b); a.Digest != "sha256:"+hex.EncodeToString(h[:]) {
			return nil, errors.New("下載的檔案不完整，沒有更新。請再試一次。")
		}
		return b, nil
	}
	return nil, errors.New("這個版本沒有提供你的系統用的檔案。")
}

// unpack 解開 zip 或 tar.gz，只留名稱安全的一般檔案。
func unpack(b []byte) (map[string][]byte, error) {
	out := map[string][]byte{}
	add := func(name string, r io.Reader) error {
		if !filepath.IsLocal(filepath.FromSlash(name)) {
			return errors.New("更新檔裡有不正常的路徑，沒有更新。")
		}
		d, err := io.ReadAll(io.LimitReader(r, maxPackage))
		out[name] = d
		return err
	}
	if z, err := zip.NewReader(bytes.NewReader(b), int64(len(b))); err == nil {
		for _, f := range z.File {
			if !f.Mode().IsRegular() {
				continue
			}
			r, err := f.Open()
			if err != nil {
				return nil, err
			}
			err = add(f.Name, r)
			r.Close()
			if err != nil {
				return nil, err
			}
		}
		return out, nil
	}
	g, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	for t := tar.NewReader(g); ; {
		h, err := t.Next()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag == tar.TypeReg {
			if err := add(h.Name, t); err != nil {
				return nil, err
			}
		}
	}
}

// swap 記住要換掉的東西：Windows 和 Linux 是執行檔，Mac 是整個 .app。
type swap struct {
	cur, fresh, old string
	bin             string // 新版的執行檔，換上去之前先試跑
	tmp             string // Mac 的暫存資料夾
}

func sibling(exe, tag string) string {
	ext := ""
	if strings.HasSuffix(strings.ToLower(exe), ".exe") {
		ext = exe[len(exe)-4:]
	}
	return strings.TrimSuffix(exe, ext) + "-" + tag + ext
}

func bundleOf(exe string) string {
	if i := strings.LastIndex(exe, ".app/Contents/MacOS/"); i >= 0 {
		return exe[:i+4]
	}
	return ""
}

var errReadOnly = errors.New("程式所在的資料夾不能寫入，沒辦法自動更新。請到下載頁手動更新。")

// stage 把新版放到旁邊，還不動原本的。
func stage(exe string, files map[string][]byte) (s swap, err error) {
	app := bundleOf(exe)
	if app == "" {
		s = swap{cur: exe, fresh: sibling(exe, "new"), old: sibling(exe, "old")}
		s.bin = s.fresh
		b := files[binName]
		if runtime.GOOS == "windows" {
			b = files[binName+".exe"]
		}
		if len(b) == 0 {
			return s, errors.New("更新檔裡沒有程式，沒有更新。")
		}
		if os.WriteFile(s.fresh, b, 0o755) != nil {
			s.clean()
			return s, errReadOnly
		}
		return s, nil
	}
	if strings.Contains(exe, "/AppTranslocation/") {
		return s, errors.New("請先把程式移到「應用程式」，再從那裡打開，才能自動更新。")
	}
	if len(files[appPrefix+"MacOS/"+binName]) == 0 {
		return s, errors.New("更新檔裡沒有程式，沒有更新。")
	}
	tmp, err := os.MkdirTemp(filepath.Dir(app), updatePrefix)
	if err != nil {
		return s, errReadOnly
	}
	s = swap{cur: app, fresh: filepath.Join(tmp, "new.app"), old: filepath.Join(tmp, "old.app"), tmp: tmp}
	s.bin = filepath.Join(s.fresh, "Contents", "MacOS", binName)
	for name, b := range files {
		rel, ok := strings.CutPrefix(name, appPrefix)
		if !ok {
			continue
		}
		f := filepath.Join(s.fresh, "Contents", filepath.FromSlash(rel))
		mode := os.FileMode(0o644)
		if f == s.bin {
			mode = 0o755
		}
		if err = os.MkdirAll(filepath.Dir(f), 0o755); err == nil {
			err = os.WriteFile(f, b, mode)
		}
		if err != nil {
			s.clean()
			return s, errReadOnly
		}
	}
	return s, nil
}

func (s swap) clean() {
	if s.tmp != "" {
		os.RemoveAll(s.tmp)
		return
	}
	os.Remove(s.fresh)
}

// try 先執行新版問版本，確定在這台電腦跑得起來才換上去。
func (s swap) try(want string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, s.bin, "-version").Output()
	if err != nil || strings.TrimSpace(string(out)) != want {
		return errors.New("新版在這台電腦上跑不起來，沒有更新。可能是被防毒軟體擋下，請到下載頁手動更新。")
	}
	return nil
}

// rename 多試幾次：防毒軟體掃描新檔案時會暫時鎖住。
func rename(from, to string) (err error) {
	for range 20 {
		if err = os.Rename(from, to); err == nil || errors.Is(err, os.ErrNotExist) {
			return err
		}
		time.Sleep(100 * time.Millisecond)
	}
	return err
}

func (s swap) apply() error {
	if s.tmp == "" {
		os.Remove(s.old)
	}
	if rename(s.cur, s.old) != nil {
		return errReadOnly
	}
	if err := rename(s.fresh, s.cur); err != nil {
		if rename(s.old, s.cur) != nil {
			return fmt.Errorf("更新失敗，而且沒辦法放回舊版。舊版在 %s，請把它改回原本的名稱。", s.old)
		}
		return errReadOnly
	}
	return nil
}

func (s swap) undo() {
	if rename(s.cur, s.fresh) == nil && rename(s.old, s.cur) == nil {
		s.clean()
	}
}

// restart 打開新版。新版準備好之後會請我們結束；它如果自己先結束了，就換回舊版。
func (s swap) restart(exe string) {
	cmd := detached(exe)
	for _, a := range os.Args[1:] {
		if a != "-hidden" { // detached 已經加了
			cmd.Args = append(cmd.Args, a)
		}
	}
	if cmd.Start() != nil {
		s.undo()
		return
	}
	cmd.Wait()
	s.undo()
}

// cleanUpdate 在新版啟動後刪掉換下來的舊版。舊版可能還沒完全結束，所以多試幾次。
func cleanUpdate(exe string) {
	var left []string
	if app := bundleOf(exe); app != "" {
		dirs, _ := os.ReadDir(filepath.Dir(app))
		for _, d := range dirs {
			if d.IsDir() && strings.HasPrefix(d.Name(), updatePrefix) {
				left = append(left, filepath.Join(filepath.Dir(app), d.Name()))
			}
		}
	} else {
		left = []string{sibling(exe, "old"), sibling(exe, "new")}
	}
	for _, f := range left {
		for range 50 {
			if os.RemoveAll(f) == nil {
				break
			}
			time.Sleep(200 * time.Millisecond)
		}
	}
}

func extVersion(manifest []byte) string {
	var m struct{ Version string }
	json.Unmarshal(manifest, &m)
	return m.Version
}

// extras 更新執行檔旁邊的說明和擴充功能；失敗也不影響程式。
// 回傳擴充功能要不要處理：空字串不用、reload 要重新載入、manual 要自己換資料夾。
func extras(exe string, files map[string][]byte) string {
	dir := filepath.Dir(exe)
	ext := filepath.Join(dir, "chrome-extension")
	_, err := os.Stat(filepath.Join(ext, "manifest.json"))
	here, plain := err == nil, bundleOf(exe) == ""
	ok := true
	for name, b := range files {
		base, isExt := strings.CutPrefix(name, "chrome-extension/")
		switch {
		case isExt && here:
			ok = os.WriteFile(filepath.Join(ext, filepath.Base(base)), b, 0o644) == nil && ok
		case plain && (name == "README.md" || name == "THIRD-PARTY-LICENSES.txt"):
			os.WriteFile(filepath.Join(dir, name), b, 0o644)
		}
	}
	v := extVersion(files["chrome-extension/manifest.json"])
	switch {
	case v == "" || v == extVersion(extManifest):
		return ""
	case here && ok:
		return "reload"
	}
	return "manual"
}

// install 下載並換上剛才查到的版本，成功後回傳要用來重新啟動的函式。
func (u *updater) install(exe string) (ext string, restart func(), err error) {
	r := u.found
	if r == nil || !newer(r.Tag, version) {
		return "", nil, errors.New("沒有可以更新的版本，請先按「檢查更新」。")
	}
	b, err := r.download()
	if err != nil {
		return "", nil, err
	}
	files, err := unpack(b)
	if err != nil {
		return "", nil, err
	}
	s, err := stage(exe, files)
	if err != nil {
		return "", nil, err
	}
	if err = s.try(r.Tag); err == nil {
		err = s.apply()
	}
	if err != nil {
		s.clean()
		return "", nil, err
	}
	u.found = nil
	return extras(exe, files), func() { s.restart(exe) }, nil
}

func (s *server) checkUpdate(w http.ResponseWriter, r *http.Request) {
	if !s.upd.mu.TryLock() {
		http.Error(w, "正在更新，請稍等。", http.StatusConflict)
		return
	}
	defer s.upd.mu.Unlock()
	rel, err := s.upd.check()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"latest": rel.Tag, "page": rel.Page, "newer": newer(rel.Tag, version)})
}

func (s *server) installUpdate(w http.ResponseWriter, r *http.Request) {
	if !s.upd.mu.TryLock() {
		http.Error(w, "正在更新，請稍等。", http.StatusConflict)
		return
	}
	done := false
	defer func() {
		if !done { // 成功時不解鎖，免得重新啟動的空檔又按一次
			s.upd.mu.Unlock()
		}
	}()
	tag := ""
	if s.upd.found != nil {
		tag = s.upd.found.Tag
	}
	exe, err := exePath()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	ext, restart, err := s.upd.install(exe)
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"version": tag, "ext": ext})
	done = true
	time.AfterFunc(300*time.Millisecond, func() { // 先讓設定頁收到結果
		restart()
		s.upd.mu.Unlock() // 還走得到這裡，代表新版沒有接手，已經換回舊版
	})
}

func exePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}
