<div align="center">

<img src="docs/images/icon.png" width="112" alt="OBS 正在播放的圖示">

# OBS 正在播放

**在 OBS 顯示電腦正在播放的音樂。只有一個小檔案，不用登入 Spotify。**

[![最新版本](https://img.shields.io/github/v/release/Kiwi0-0iwiK/obs-now-playing?label=%E6%9C%80%E6%96%B0%E7%89%88%E6%9C%AC&color=ff7d95)](https://github.com/Kiwi0-0iwiK/obs-now-playing/releases/latest)
[![自動測試](https://img.shields.io/github/actions/workflow/status/Kiwi0-0iwiK/obs-now-playing/build.yml?branch=main&label=%E8%87%AA%E5%8B%95%E6%B8%AC%E8%A9%A6)](https://github.com/Kiwi0-0iwiK/obs-now-playing/actions/workflows/build.yml)
![支援系統](https://img.shields.io/badge/%E7%B3%BB%E7%B5%B1-Windows%20%7C%20macOS%20%7C%20Linux-7a6ff0)

[English](README.md) · 繁體中文

[**下載**](#下載) · [開始使用](#開始使用) · [版型](#版型) · [Chrome 擴充功能](#chrome-extension) · [常見問題](#常見問題)

<img src="docs/images/demo.zh-TW.webp" width="820" alt="直播畫面上的歌曲資訊，換歌時淡入淡出，長歌名會捲動">

</div>

## 特色

- **常用的程式都能顯示**：Spotify、Apple Music、foobar2000、VLC、瀏覽器裡的 YouTube，以及其他會把播放資訊交給系統的程式。
- **拖一下就設定好**：打開程式，把一個按鈕拖進 OBS 就完成。
- **五種版型**，顏色會跟著專輯封面。大小、主色、位置、字型都能調，也能自己寫 CSS。
- **可以指定要顯示哪個程式**，也可以自動跟著最近開始播放的那個。
- **適合直播**：瀏覽器要你允許才會顯示，私人影片的標題不會跑到直播上。
- **設定檔是純文字**：每個場景各存一組、分享給別人，或用記事本邊改邊看。
- **安靜不打擾**：OBS 和設定頁都沒開時就休息。只有下載封面，或你按下「檢查更新」時才會上網。
- **支援英文和繁體中文**，在設定頁右上角切換。

## 下載

| 系統 | 檔案 |
|---|---|
| Windows 10（1809 以上）、11 | [obs-now-playing-windows.zip](https://github.com/Kiwi0-0iwiK/obs-now-playing/releases/latest/download/obs-now-playing-windows.zip) |
| macOS 13 以上（Intel 和 Apple 晶片共用） | [obs-now-playing-mac.zip](https://github.com/Kiwi0-0iwiK/obs-now-playing/releases/latest/download/obs-now-playing-mac.zip) |
| Linux x64 | [obs-now-playing-linux-x64.tar.gz](https://github.com/Kiwi0-0iwiK/obs-now-playing/releases/latest/download/obs-now-playing-linux-x64.tar.gz) |
| Linux arm64 | [obs-now-playing-linux-arm64.tar.gz](https://github.com/Kiwi0-0iwiK/obs-now-playing/releases/latest/download/obs-now-playing-linux-arm64.tar.gz) |

> [!NOTE]
> Windows 11 已實際搭配 OBS 使用。Mac 在 macOS 14.5（Apple 晶片）測試過，但沒有搭配 OBS。Linux 只跑過自動測試。遇到問題歡迎[開 issue](https://github.com/Kiwi0-0iwiK/obs-now-playing/issues)。

## 開始使用

1. 解壓縮並打開程式，瀏覽器會出現設定頁。
2. 把「按住我，拖進 OBS 畫面」拖到 OBS 的畫面上。
3. 開始播放音樂。

以後想改設定，再打開一次程式就會回到設定頁。

程式沒有付費簽章，所以第一次打開時系統會警告：

<details>
<summary><b>Windows</b>：「Windows 已保護您的電腦」</summary>
<br>

按「其他資訊」，再按「仍要執行」。

</details>

<details>
<summary><b>Mac</b>：程式被擋下，以及詢問能不能控制 Spotify</summary>
<br>

1. 把 `OBS Now Playing.app` 放進「應用程式」再打開，這時會被擋下。
2. 打開「系統設定」→「隱私權與安全性」，往下捲到「安全性」，按「強制打開」，再輸入電腦的密碼。習慣用終端機的話，也可以執行 `xattr -cr "/Applications/OBS Now Playing.app"`。
3. 詢問能不能控制 Spotify 或「音樂」時，按「允許」。程式只會讀取歌名、封面和進度。不允許的話沒有封面，而且其他程式同時播放時可能抓不到。之後想改，在「隱私權與安全性」→「自動化」。

</details>

<details>
<summary><b>Linux</b></summary>
<br>

解壓縮後執行 `./obs-now-playing`。支援 MPRIS 的播放器都讀得到。

</details>

## 版型

<img src="docs/images/styles.zh-TW.webp" alt="五種版型：封面卡片、黑膠唱片、小膠囊、直式海報、純文字">

所有設定都在同一頁，調整時預覽會馬上跟著變：

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/settings-dark.zh-TW.webp">
  <img src="docs/images/settings.zh-TW.webp" alt="設定頁">
</picture>

## 設定檔

想在不同場景用不同外觀，按「另存成新的」，之後從「設定檔」選單切換。

每組設定是 `profiles` 資料夾裡的一個 `.txt`。複製出去就能分享，放進來就能選。用記事本改完存檔，OBS 上會馬上跟著變：

```ini
style = disc
size = 130
position = bottom-left
only-on-song-change = on
```

## <a id="chrome-extension"></a>Chrome 擴充功能

系統只知道「Chrome 在播放」，而且只知道最後開始播放的那個分頁。裝了附的擴充功能會多這些：

- 顯示網站名稱，例如 YouTube、Bilibili
- 目前的分頁暫停時，換成其他還在播的分頁
- 在 Mac 上，瀏覽器播放的內容也有封面

Chrome、Edge、Brave 都可以用：

1. 打開 `chrome://extensions`，把「開發人員模式」打開。
2. 按「載入未封裝項目」，選程式附的 `chrome-extension` 資料夾。資料夾之後不要搬走，Chrome 是直接從那裡讀的。

<details>
<summary>擴充功能會讀什麼</summary>
<br>

它只看正在出聲的分頁，不看無痕視窗，而且只把資料送到這台電腦上的程式。一般網站只讀網域和標題。影音網站（列在 [`manifest.json`](app/chrome-extension/manifest.json) 的 `host_permissions`）會多讀歌名、作者、封面網址和播放進度，程式會從那個網址下載封面。

</details>

## 更新

在設定頁最下面按「檢查更新」，有新版時再按一次就會安裝。設定會保留，過程中出錯會留在原本的版本。

程式不會自己檢查更新。按下按鈕時，GitHub 看得到你的 IP 位址，但不會收到歌名或設定。0.6.0 以前的版本沒有這個按鈕，要手動下載一次新版再打開。

## 常見問題

<details>
<summary>瀏覽器正在播放，但沒有顯示</summary>
<br>

瀏覽器和不認得的程式預設不顯示，要在設定頁勾選它旁邊的「自動時可顯示」。

</details>

<details>
<summary>打開 OBS 後沒有畫面</summary>
<br>

OBS 比這個程式早開。在 OBS 對來源按「重新整理」就會出現。打開「開機時自動在背景啟動」可以避免。

</details>

<details>
<summary>MPC-HC 沒有出現</summary>
<br>

在 MPC-HC 的「選項」→「播放器」→「使用者介面」勾選「透過 Windows 介面控制（SMTC）」，再重開 MPC-HC。

</details>

<details>
<summary>Mac 上的限制</summary>
<br>

除了 Spotify 和「音樂」之外，系統一次只提供一個正在播放的程式。裝了擴充功能的 Chrome 不受影響。Safari 沒有封面和網站名稱，其他程式接著播放時就會從清單消失，所以建議用 Chrome 播放。

</details>

<details>
<summary>遊戲聲音和語音通話沒有出現</summary>
<br>

這些聲音沒有歌曲資訊可以顯示。

</details>

<details>
<summary>怎麼移除</summary>
<br>

在設定頁取消「開機時自動在背景啟動」，按「結束程式」，再刪掉程式的資料夾。其餘設定存在：

- Windows：`%AppData%\obs-now-playing`
- Mac：`~/Library/Application Support/obs-now-playing`
- Linux：`~/.config/obs-now-playing`

</details>

## 自己編譯

需要 Go 1.27 以上。

```sh
go test ./app
go run ./tools/pack 0.7.0   # 所有平台的檔案都放在 dist/
```

`obs-now-playing -dump` 可以列出目前讀得到的播放資訊，回報問題時很有用。

想增加語言，複製 [`zh-TW.json`](app/web/i18n/zh-TW.json) 來翻譯，再加進 [`i18n.go`](app/i18n.go) 的清單。有漏翻的話，測試會列出來。

## 授權

目前還沒有選擇授權條款，著作權由作者保留。用到的其他軟體列在 [THIRD-PARTY-LICENSES.txt](THIRD-PARTY-LICENSES.txt)。
