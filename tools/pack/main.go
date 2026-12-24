// 編譯並打包三個平台。用法：go run ./tools/pack [版本]
package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/flate"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const name = "obs-now-playing"

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "失敗：", err)
		os.Exit(1)
	}
}

func build(goos, arch, out, ver string) []byte {
	ld := "-s -w -X main.version=" + ver
	if u := os.Getenv("UPDATE_URL"); u != "" { // 測試更新時換成假的 GitHub
		ld += " -X main.updateURL=" + u
	}
	if goos == "windows" {
		ld += " -H windowsgui"
	}
	c := exec.Command("go", "build", "-trimpath", "-ldflags", ld, "-o", out, "./app")
	c.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS="+goos, "GOARCH="+arch)
	c.Stderr = os.Stderr
	must(c.Run())
	b, err := os.ReadFile(out)
	must(err)
	return b
}

// fat 把 Intel 與 Apple 晶片的執行檔合成一個 universal binary。
func fat(amd, arm []byte) []byte {
	const align = 14 // 16 KB
	var b bytes.Buffer
	w := func(v ...uint32) { must(binary.Write(&b, binary.BigEndian, v)) }
	up := func(n int) int { return (n + 1<<align - 1) &^ (1<<align - 1) }
	o1 := up(8 + 2*20)
	o2 := up(o1 + len(amd))
	w(0xcafebabe, 2)
	w(0x01000007, 3, uint32(o1), uint32(len(amd)), align)
	w(0x0100000c, 0, uint32(o2), uint32(len(arm)), align)
	b.Write(make([]byte, o1-b.Len()))
	b.Write(amd)
	b.Write(make([]byte, o2-b.Len()))
	b.Write(arm)
	return b.Bytes()
}

// icns 只放一張 256x256 的 PNG，macOS 會自己縮放。
func icns(png []byte) []byte {
	var b bytes.Buffer
	b.WriteString("icns")
	binary.Write(&b, binary.BigEndian, uint32(16+len(png)))
	b.WriteString("ic08")
	binary.Write(&b, binary.BigEndian, uint32(8+len(png)))
	b.Write(png)
	return b.Bytes()
}

type entry struct {
	path string
	mode os.FileMode
	data []byte
}

func writeZip(out string, es ...entry) {
	f, err := os.Create(out)
	must(err)
	z := zip.NewWriter(f)
	z.RegisterCompressor(zip.Deflate, func(w io.Writer) (io.WriteCloser, error) { return flate.NewWriter(w, 9) })
	for _, e := range es {
		h := &zip.FileHeader{Name: e.path, Method: zip.Deflate, Modified: time.Now()}
		h.SetMode(e.mode)
		w, err := z.CreateHeader(h)
		must(err)
		_, err = w.Write(e.data)
		must(err)
	}
	must(z.Close())
	must(f.Close())
}

func writeTar(out string, es ...entry) {
	f, err := os.Create(out)
	must(err)
	g, _ := gzip.NewWriterLevel(f, 9)
	t := tar.NewWriter(g)
	for _, e := range es {
		must(t.WriteHeader(&tar.Header{Name: e.path, Mode: int64(e.mode), Size: int64(len(e.data)), ModTime: time.Now()}))
		_, err := t.Write(e.data)
		must(err)
	}
	must(t.Close())
	must(g.Close())
	must(f.Close())
}

func main() {
	ver := "0.0.0"
	if len(os.Args) > 1 {
		ver = os.Args[1]
	}
	tmp, err := os.MkdirTemp("", "pack")
	must(err)
	defer os.RemoveAll(tmp)
	must(os.MkdirAll("dist", 0o755))
	readme, err := os.ReadFile("tools/pack/package-readme.md") // 壓縮檔裡放簡短版，完整的有圖片，在 GitHub 上看
	must(err)
	legal, err := os.ReadFile("THIRD-PARTY-LICENSES.txt")
	must(err)
	png, err := os.ReadFile("tools/icon256.png")
	must(err)

	type job struct{ goos, arch string }
	jobs := []job{{"windows", "amd64"}, {"linux", "amd64"}, {"linux", "arm64"}, {"darwin", "amd64"}, {"darwin", "arm64"}}
	bin := map[job][]byte{}
	for _, j := range jobs {
		bin[j] = build(j.goos, j.arch, filepath.Join(tmp, j.goos+j.arch), ver)
	}
	rest := []entry{{"README.md", 0o644, readme}, {"THIRD-PARTY-LICENSES.txt", 0o644, legal}}
	exts, err := os.ReadDir("app/chrome-extension")
	must(err)
	for _, e := range exts {
		b, err := os.ReadFile(filepath.Join("app/chrome-extension", e.Name()))
		must(err)
		rest = append(rest, entry{"chrome-extension/" + e.Name(), 0o644, b})
	}
	with := func(es ...entry) []entry { return append(es, rest...) }
	writeZip("dist/"+name+"-windows.zip", with(entry{name + ".exe", 0o755, bin[jobs[0]]})...)
	writeTar("dist/"+name+"-linux-x64.tar.gz", with(entry{name, 0o755, bin[jobs[1]]})...)
	writeTar("dist/"+name+"-linux-arm64.tar.gz", with(entry{name, 0o755, bin[jobs[2]]})...)
	app := "OBS Now Playing.app/Contents/"
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleName</key><string>OBS Now Playing</string>
<key>CFBundleIdentifier</key><string>local.obs-now-playing</string>
<key>CFBundleExecutable</key><string>` + name + `</string>
<key>CFBundleIconFile</key><string>icon</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>` + ver + `</string>
<key>CFBundleVersion</key><string>` + ver + `</string>
<key>LSMinimumSystemVersion</key><string>13.0</string>
<key>LSUIElement</key><true/>
<key>NSAppleEventsUsageDescription</key><string>Only used to read the title, cover and position of the current song.</string>
<key>CFBundleDevelopmentRegion</key><string>en</string>
<key>CFBundleLocalizations</key><array><string>en</string><string>zh-Hant</string></array>
</dict></plist>
`
	writeZip("dist/"+name+"-mac.zip", with(
		entry{app + "Info.plist", 0o644, []byte(plist)},
		entry{app + "MacOS/" + name, 0o755, fat(bin[jobs[3]], bin[jobs[4]])},
		entry{app + "Resources/zh-Hant.lproj/InfoPlist.strings", 0o644, []byte("NSAppleEventsUsageDescription = \"只用來讀取正在播放的歌名、封面和進度。\";\n")},
		entry{app + "Resources/icon.icns", 0o644, icns(png)})...)
	es, _ := os.ReadDir("dist")
	for _, e := range es {
		if i, _ := e.Info(); i != nil && !e.IsDir() {
			fmt.Printf("%-36s %5.1f MB\n", e.Name(), float64(i.Size())/1e6)
		}
	}
}
