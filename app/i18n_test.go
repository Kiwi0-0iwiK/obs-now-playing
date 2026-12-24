package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// 程式裡用到的每一句都要有翻譯，翻譯檔也不能留下沒人用的句子。
func TestTranslations(t *testing.T) {
	used := map[string]bool{}
	read := func(f string) string {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	han := regexp.MustCompile(`\p{Han}`)
	comment := regexp.MustCompile(`(?m)(^|\s)//.*$|/\*.*?\*/`)
	goCall := regexp.MustCompile(`\btr\(("(?:[^"\\]|\\.)*")`)
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || f == "i18n.go" {
			continue
		}
		s := read(f)
		for _, m := range goCall.FindAllStringSubmatch(s, -1) {
			k, err := strconv.Unquote(m[1])
			if err != nil {
				t.Fatal(f, m[1], err)
			}
			used[k] = true
		}
		if f != "sites.go" { // 網站名稱是專有名詞
			if m := han.FindString(comment.ReplaceAllString(s, "")); m != "" {
				t.Error(f, "還有沒翻成英文的字", m)
			}
		}
	}
	for _, a := range knownApps {
		if l := languages[1].Words[a.Name]; l != "" {
			used[a.Name] = true
		}
	}
	jsCall := regexp.MustCompile(`\bt\('((?:[^'\\]|\\.)*)'`)
	for _, f := range []string{"web/settings.html", "web/overlay.html"} {
		s := read(f)
		for _, m := range jsCall.FindAllStringSubmatch(s, -1) {
			used[m[1]] = true
		}
		for _, m := range marks.FindAllStringSubmatch(s, -1) {
			if m[1] != "lang" && m[1] != "words" {
				used[m[1]] = true
			}
		}
		if m := han.FindString(comment.ReplaceAllString(s, "")); m != "" {
			t.Error(f, "還有沒翻成英文的字", m)
		}
	}
	args := regexp.MustCompile(`\{\d\}`)
	for _, l := range languages[1:] {
		for k := range used {
			if l.Words[k] == "" {
				t.Errorf("%s 沒有翻譯：%q", l.Code, k)
			}
		}
		for k, v := range l.Words {
			if !used[k] {
				t.Errorf("%s 沒有人用：%q", l.Code, k)
			}
			a, b := args.FindAllString(k, -1), args.FindAllString(v, -1)
			slices.Sort(a)
			slices.Sort(b)
			if !slices.Equal(a, b) {
				t.Errorf("%s 參數不一樣：%q", l.Code, k)
			}
			if strings.ContainsAny(k+v, `"<`) && !strings.Contains(k, "contain") {
				t.Errorf("%s 會弄壞網頁：%q", l.Code, k)
			}
		}
	}
}

func TestLanguage(t *testing.T) {
	defer setLanguage("en")
	for in, want := range map[string]string{"zh-Hant-TW": "zh-TW", "zh_TW.UTF-8": "zh-TW", "zh-CN": "zh-TW", "en-US": "en", "ja-JP": "en", "": "en"} {
		if got := matchLanguage(in); got != want {
			t.Errorf("%q 得到 %s", in, got)
		}
	}
	dir := filepath.Join(t.TempDir(), "state")
	if err := saveLanguage(dir, "zh-TW"); err != nil {
		t.Fatal(err)
	}
	setLanguage("en")
	loadLanguage(dir)
	if got := tr("Update to {0}", "1.0"); got != "更新到 1.0" {
		t.Fatal(got)
	}
	old, fresh := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(old, "current.txt"), []byte("default\n"), 0o644)
	if loadLanguage(old); current.Load().Code != "zh-TW" {
		t.Fatal("從舊版更新要維持中文")
	}
	want := matchLanguage(systemLanguage())
	for range 2 { // 第二次已經有 current.txt，還是要維持第一次的語言
		if loadLanguage(fresh); current.Load().Code != want {
			t.Fatal("新安裝要跟著系統", current.Load().Code, want)
		}
		os.WriteFile(filepath.Join(fresh, "current.txt"), []byte("default\n"), 0o644)
	}
	if setLanguage("xx") {
		t.Fatal("不認得的語言要拒絕")
	}
	for _, code := range []string{"en", "zh-TW"} {
		setLanguage(code)
		for _, f := range []string{"settings.html", "overlay.html"} {
			b, _ := webFS.ReadFile("web/" + f)
			if p := string(translatePage(b)); strings.Contains(p, "{{") || !strings.Contains(p, `<html lang="`+code+`">`) {
				t.Error(code, f, "沒有填好")
			}
		}
	}
}
