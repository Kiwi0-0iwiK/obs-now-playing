package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"0.6.0", "0.5.5", true}, {"0.10.0", "0.9.9", true}, {"0.6.0", "0.6.0", false}, {"0.5.9", "0.6.0", false}, {"1.0", "0.9.1", true}, {"0.6.0", "dev", true}} {
		if newer(c.a, c.b) != c.want {
			t.Errorf("newer(%s, %s) 要 %v", c.a, c.b, c.want)
		}
	}
}

func TestUnpackRejectsEscape(t *testing.T) {
	for _, name := range []string{"../evil", "/etc/evil", "a/../../evil"} {
		if _, err := unpack(testPackage(t, "x.zip", map[string][]byte{name: []byte("x")})); err == nil {
			t.Error("要擋下", name)
		}
	}
}

func testPackage(t *testing.T, name string, files map[string][]byte) []byte {
	t.Helper()
	var b bytes.Buffer
	if strings.HasSuffix(name, ".zip") {
		z := zip.NewWriter(&b)
		for n, d := range files {
			w, err := z.Create(n)
			if err != nil {
				t.Fatal(err)
			}
			w.Write(d)
		}
		z.Close()
		return b.Bytes()
	}
	g := gzip.NewWriter(&b)
	w := tar.NewWriter(g)
	for n, d := range files {
		w.WriteHeader(&tar.Header{Name: n, Mode: 0o644, Size: int64(len(d)), Typeflag: tar.TypeReg})
		w.Write(d)
	}
	w.Close()
	g.Close()
	return b.Bytes()
}

// TestUpdateE2E 編出舊版和新版，讓舊版從假的 GitHub 真的更新一次；再試各種失敗，舊版都要繼續跑。
func TestUpdateE2E(t *testing.T) {
	if testing.Short() {
		t.Skip("要編譯，比較久")
	}
	dir := t.TempDir()
	var pkg []byte
	var digest string
	mux := http.NewServeMux()
	gh := httptest.NewServer(mux)
	defer gh.Close()
	mux.HandleFunc("/latest", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"tag_name":"0.0.2","html_url":"x","assets":[{"name":%q,"browser_download_url":"%s/pkg","digest":%q}]}`, packageName(), gh.URL, digest)
	})
	mux.HandleFunc("/pkg", func(w http.ResponseWriter, r *http.Request) { w.Write(pkg) })

	exeName := binName
	if runtime.GOOS == "windows" {
		exeName += ".exe"
	}
	build := func(out, src, ld string) []byte {
		t.Helper()
		f := filepath.Join(dir, out)
		if b, err := exec.Command("go", "build", "-ldflags", ld, "-o", f, src).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, b)
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	oldBin := build("old.bin", ".", "-X main.version=0.0.1 -X main.updateURL="+gh.URL+"/latest")
	newBin := build("new.bin", ".", "-X main.version=0.0.2")
	stub := filepath.Join(dir, "stub.go") // 版本對，但一打開就結束
	os.WriteFile(stub, []byte("package main\nimport (\"fmt\";\"os\")\nfunc main() { if len(os.Args) == 2 && os.Args[1] == \"-version\" { fmt.Println(\"0.0.2\"); return }; os.Exit(3) }\n"), 0o644)
	dead := build("dead.bin", stub, "")

	files := func(bin []byte) map[string][]byte {
		inside := exeName
		if runtime.GOOS == "darwin" {
			inside = appPrefix + "MacOS/" + binName
		}
		return map[string][]byte{inside: bin, "README.md": []byte("新說明"), "chrome-extension/manifest.json": []byte(`{"version":"99"}`)}
	}
	for _, c := range []struct {
		name     string
		bin      []byte
		badSum   bool
		readOnly bool
		status   int
		want     string
	}{
		{"成功", newBin, false, false, 200, "0.0.2"},
		{"檔案不完整", newBin, true, false, 409, "0.0.1"},
		{"不是程式", []byte("壞掉的檔案"), false, false, 409, "0.0.1"},
		{"一打開就結束", dead, false, false, 200, "0.0.1"},
		{"資料夾不能寫入", newBin, false, true, 409, "0.0.1"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.readOnly && (runtime.GOOS == "windows" || os.Getuid() == 0) {
				t.Skip("這裡沒辦法用權限擋寫入")
			}
			pkg = testPackage(t, packageName(), files(c.bin))
			h := sha256.Sum256(pkg)
			digest = "sha256:" + hex.EncodeToString(h[:])
			if c.badSum {
				pkg = pkg[:len(pkg)-1]
			}
			home := filepath.Join(t.TempDir(), "有空白 的資料夾")
			exe := filepath.Join(home, exeName)
			if runtime.GOOS == "darwin" {
				exe = filepath.Join(home, "OBS Now Playing.app", "Contents", "MacOS", exeName)
			}
			os.MkdirAll(filepath.Dir(exe), 0o755)
			if err := os.WriteFile(exe, oldBin, 0o755); err != nil {
				t.Fatal(err)
			}
			if c.readOnly {
				os.Chmod(home, 0o555)
				defer os.Chmod(home, 0o755)
			}
			before, _ := os.ReadDir(home)

			ln, _ := net.Listen("tcp", "127.0.0.1:0")
			port := fmt.Sprint(ln.Addr().(*net.TCPAddr).Port)
			ln.Close()
			url := "http://127.0.0.1:" + port + "/"
			cmd := exec.Command(exe, "-hidden", "-port", port, "-data", filepath.Join(t.TempDir(), "data"))
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			go cmd.Wait()
			post := func(path string) (int, string) {
				r, err := http.Post(url+path, "application/json", strings.NewReader("{}"))
				if err != nil {
					return 0, err.Error()
				}
				defer r.Body.Close()
				b, _ := io.ReadAll(r.Body)
				return r.StatusCode, strings.TrimSpace(string(b))
			}
			defer func() {
				post("api/quit")
				time.Sleep(500 * time.Millisecond) // 等它放開檔案，暫存資料夾才刪得掉
			}()
			wait := func(ok func() bool) bool {
				for range 100 {
					if ok() {
						return true
					}
					time.Sleep(100 * time.Millisecond)
				}
				return false
			}
			if !wait(func() bool { return runningVersion(url) == "0.0.1" }) {
				t.Fatal("舊版沒有啟動")
			}
			if n, s := post("api/update/install"); n != 409 {
				t.Fatal("沒查過就不能更新", n, s)
			}
			n, s := post("api/update/check")
			var got struct{ Newer bool }
			if json.Unmarshal([]byte(s), &got); n != 200 || !got.Newer {
				t.Fatal("要查到新版", n, s)
			}
			n, s = post("api/update/install")
			t.Log(n, s)
			if n != c.status {
				t.Fatal("狀態碼要", c.status)
			}
			if c.status == 200 && !strings.Contains(s, `"ext":"manual"`) {
				t.Error("擴充功能版本不同要提醒")
			}
			if c.want == "0.0.1" {
				time.Sleep(1500 * time.Millisecond)
			}
			if !wait(func() bool { return runningVersion(url) == c.want }) {
				t.Fatal("在跑的是", runningVersion(url))
			}
			on, _ := os.ReadFile(exe)
			if want := map[string][]byte{"0.0.1": oldBin, "0.0.2": c.bin}[c.want]; !bytes.Equal(on, want) {
				t.Error("磁碟上的程式不對")
			}
			names := func() (l []string) {
				d, _ := os.ReadDir(home)
				for _, f := range d {
					if f.Name() != "README.md" {
						l = append(l, f.Name())
					}
				}
				return
			}
			if !wait(func() bool { return len(names()) == len(before) }) {
				t.Error("留下多餘的檔案", names())
			}
		})
	}
}
