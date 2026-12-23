# OBS 正在播放

在 OBS 顯示電腦正在播放的音樂。Windows、Mac、Linux 都是單一檔案，不用安裝其他東西，也不用登入 Spotify。

*Now-playing overlay for OBS. Single executable for Windows, macOS and Linux; the interface is in Traditional Chinese.*

**[下載最新版](https://github.com/Kiwi0-0iwiK/obs-now-playing/releases/latest)**：Windows 選 `windows.zip`，Mac 選 `mac.zip`，Linux 選 `linux-x64` 或 `linux-arm64`。

Windows 11 已實際搭配 OBS 使用。Mac 在 macOS 14.5（Apple 晶片）試過讀取歌曲和設定頁，還沒有搭配 OBS。Linux 只跑過自動測試。遇到問題歡迎開 issue。

## 安裝

1. 解壓縮，執行程式。瀏覽器會自動打開設定頁。
2. 把設定頁上的按鈕拖進 OBS 畫面。
3. 開始播放音樂。

以後想改設定，再點一次程式就會回到設定頁。

**Windows**（10 的 1809 版以上）：執行 `obs-now-playing.exe`。跳出「Windows 已保護您的電腦」時，按「其他資訊」再按「仍要執行」，因為程式沒有付費簽章。

**Mac**（13 以上）：把 `OBS Now Playing.app` 放進「應用程式」。之後會遇到兩個系統視窗：

1. **第一次打開會被擋**，因為程式沒有付費簽章。打開「系統設定」→「隱私權與安全性」（Privacy & Security），往下捲到「安全性」，按「強制打開」（Open Anyway），再輸入電腦的密碼。習慣用終端機的話，也可以改成執行 `xattr -cr "/Applications/OBS Now Playing.app"`。
2. **詢問能不能控制 Spotify 或「音樂」**，請按「允許」（Allow）。視窗上寫的「取用文件和資料」是系統的固定說法，這個程式只會讀取正在播放的歌名、封面和進度。不允許也能用，但會沒有封面，而且其他程式同時播放時可能抓不到。之後想改，在「隱私權與安全性」→「自動化」（Automation）。

**Linux**：解壓縮後執行 `./obs-now-playing`。

## 更新

在設定頁最下面按「檢查更新」，有新版時再按一次就會自動下載、換上並重新打開，設定會保留。過程中出錯會留在原本的版本。Mac 用這個按鈕更新，不用再到「隱私權與安全性」按一次「強制打開」。

- 程式平常不會檢查更新，只有按下按鈕才會連到 GitHub。GitHub 看得到你的 IP 位址，但不會收到歌名或設定。
- 0.5.5 以前的版本沒有這個按鈕，要手動下載新版。打開新版就會自動取代還在執行的舊版。
- Chrome 擴充功能有新版時會提醒你，要自己到 `chrome://extensions` 按重新載入。擴充功能的資料夾不要刪，Chrome 是直接從那裡讀的。

## 選擇要顯示的程式

- 「自動」會跟著最近開始播放的程式，也可以固定只看某一個。
- Spotify 這類音樂程式預設就會顯示。瀏覽器和不認得的程式預設不顯示，免得私人影片的標題出現在直播上，要顯示就在設定頁勾起來。

## 設定檔

想在不同場合用不同外觀，就在設定頁按「另存成新的」，之後從「設定檔」選單切換。

- 每組設定是 `profiles` 資料夾裡的一個 `.txt`，在設定頁按「打開資料夾」就找得到。
- 複製出去就是匯出；把別人的檔案放進來，選單裡就會出現。
- 用記事本改完存檔，畫面會馬上跟著變，例如 `size = 130`。能填什麼都寫在檔案裡。
- 要改名或刪除，直接在資料夾裡處理。正在用的那個被改名或刪掉時，會換回 `default`。

`profiles` 資料夾在執行檔旁邊。Mac，或執行檔所在的地方不能寫入時，會放在下面「移除」列出的位置。

## 只在換歌時出現

在設定頁勾選後，換歌時才會出現幾秒（3 到 30 秒），然後自己收起來。設定頁的預覽會一直顯示，方便調整外觀。

## 改顯示名稱

設定頁的程式清單，每一列右邊都有「改名」。例如把「媒體播放器」改成自己想要的名字；留空就用回原本的名稱。

## MPC-HC 沒有出現

MPC-HC 預設不把播放資訊交給 Windows，要自己打開：「選項」→「播放器」→「使用者介面」→ 勾選「透過 Windows 介面控制（SMTC）」，再重開 MPC-HC。

## Chrome 擴充功能：網站名稱、同時播放多個分頁

系統只會說「Chrome 在播放」，而且只知道最後開始播放的那個分頁。裝了附的擴充功能，就會顯示網站名稱（YouTube、Bilibili 等）；那個分頁暫停時，也會換成其他還在播的分頁。Chrome、Edge、Brave 都可以用：

1. 打開 `chrome://extensions`，把右上角的「開發人員模式」打開。
2. 按「載入未封裝項目」，選 `chrome-extension` 資料夾。資料夾之後不要搬走或刪掉。

它只看正在出聲的分頁，而且只送到這台電腦上的程式，無痕視窗不會讀。一般網站只讀網域和標題；YouTube、Bilibili、Twitch 等影音網站（完整清單在 `manifest.json` 的 `host_permissions`）會多讀歌名、作者、封面網址和播放進度，程式會用那個網址下載封面。

## 已知限制

- 沒裝擴充功能時，YouTube 會顯示成瀏覽器的名字，因為系統沒有提供是哪個網站。
- 沒有歌曲資訊的聲音（遊戲、語音通話）不會出現。
- Mac 除了 Spotify 和「音樂」之外，系統一次只提供一個正在播放的程式。裝了擴充功能的 Chrome 不受影響，影音網站也會有封面；Safari 沒有封面和網站名稱，其他程式接著播放時就會從清單消失，所以在 Mac 上建議用 Chrome 播放。
- OBS 比這個程式早開的話，要在 OBS 對來源按「重新整理」。打開「開機時自動在背景啟動」可以避免。

## 移除

在設定頁取消「開機時自動在背景啟動」，按「結束程式」，再刪掉程式的資料夾。其餘資料存在：

- Windows：`%AppData%\obs-now-playing`
- Mac：`~/Library/Application Support/obs-now-playing`
- Linux：`~/.config/obs-now-playing`

## 自己編譯

需要 Go 1.27 以上。

```
go test .
go run ./tools/pack 0.6.0
```

檔案會放在 `dist`。`obs-now-playing -dump` 可以列出目前讀得到的播放資訊，回報問題時很有用。

## 授權

這個專案目前沒有附授權條款，著作權由作者保留。用到的其他軟體與授權列在 `THIRD-PARTY-LICENSES.txt`。
