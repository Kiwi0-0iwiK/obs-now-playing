package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
)

// 程式裡的文字都寫英文，其他語言是 web/i18n/<代碼>.json 的「英文 → 譯文」對照表。
// 設定頁的 HTML 用 {{英文}}，JavaScript 用 t('英文')，Go 用 tr("英文")；{0}、{1} 是要填的內容。

type language struct {
	Code  string            `json:"code"`
	Name  string            `json:"name"`
	Words map[string]string `json:"-"`
}

var languages = []*language{{Code: "en", Name: "English"}, {Code: "zh-TW", Name: "繁體中文"}}

var current atomic.Pointer[language]

func init() {
	for _, l := range languages[1:] {
		b, err := webFS.ReadFile("web/i18n/" + l.Code + ".json")
		if err == nil {
			err = json.Unmarshal(b, &l.Words)
		}
		if err != nil {
			panic(err)
		}
	}
	current.Store(languages[0])
}

func setLanguage(code string) bool {
	for _, l := range languages {
		if l.Code == code {
			current.Store(l)
			return true
		}
	}
	return false
}

func languageFile(state string) string { return filepath.Join(state, "language.txt") }

// loadLanguage 用上次的語言。第一次執行跟著系統；從 0.6 以前更新的維持中文，因為那時只有中文。
func loadLanguage(state string) {
	b, _ := os.ReadFile(languageFile(state))
	if setLanguage(strings.TrimSpace(string(b))) {
		return
	}
	code := matchLanguage(systemLanguage())
	for _, f := range []string{"current.txt", "config.json"} {
		if stampOf(filepath.Join(state, f)) != "" {
			code = "zh-TW"
		}
	}
	setLanguage(code)
	saveLanguage(state, code) // 記下來，下次才不會被當成舊版的使用者
}

func saveLanguage(state, code string) error {
	if err := os.MkdirAll(state, 0o755); err != nil {
		return err
	}
	return os.WriteFile(languageFile(state), []byte(code+"\n"), 0o644)
}

// matchLanguage 把系統的語言代碼（zh-Hant-TW、zh_TW.UTF-8…）對到有的語言。
func matchLanguage(sys string) string {
	if strings.HasPrefix(strings.ToLower(sys), "zh") {
		return "zh-TW"
	}
	return "en"
}

func tr(s string, args ...any) string {
	if w := current.Load().Words[s]; w != "" {
		s = w
	}
	for i, a := range args {
		s = strings.ReplaceAll(s, fmt.Sprintf("{%d}", i), fmt.Sprint(a))
	}
	return s
}

var marks = regexp.MustCompile(`\{\{(.+?)\}\}`)

// translatePage 填好網頁裡的 {{英文}}，並附上給 JavaScript 用的對照表。
func translatePage(b []byte) []byte {
	l := current.Load()
	return marks.ReplaceAllFunc(b, func(m []byte) []byte {
		switch s := string(m[2 : len(m)-2]); s {
		case "lang":
			return []byte(l.Code)
		case "words":
			words := l.Words
			if words == nil {
				words = map[string]string{}
			}
			j, _ := json.Marshal(map[string]any{"code": l.Code, "words": words, "all": languages})
			return j // json.Marshal 會把 < 寫成 \u003c，放在 <script> 裡是安全的
		default:
			return []byte(tr(s))
		}
	})
}
