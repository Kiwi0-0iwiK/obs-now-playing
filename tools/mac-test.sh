#!/bin/bash
# 在 Mac 上實際打開 .app：重複點、結束後再開、舊版還在跑時換新版。
# 用法：tools/mac-test.sh 舊版.zip 舊版號 新版.zip 新版號。舊版要用 UPDATE_URL=http://127.0.0.1:8099/latest.json 打包。
# 會取代「應用程式」裡的 app，只給 CI 用。
app="/Applications/OBS Now Playing.app"; url=http://127.0.0.1:47474; bad=0
check() { if [ "$2" = "$3" ]; then echo "通過  $1"; else echo "失敗  $1：得到「$2」，要「$3」"; bad=1; fi; }
install() { rm -rf "$app"; unzip -q "$1" 'OBS Now Playing.app/*' -d /Applications; xattr -cr "$app"; }
version() { curl -s -m 2 $url/api/version; }
wait_version() { for _ in $(seq 40); do [ "$(version)" = "$1" ] && break; sleep .25; done; version; }
count() { pgrep -f "$app/Contents/MacOS" | wc -l | tr -d ' '; }
# 設定頁打開時會一直連著，用連線數判斷瀏覽器有沒有真的打開
pages() { lsof -nP -iTCP:47474 -sTCP:ESTABLISHED | grep -c -- "->127.0.0.1:47474"; }

install "$1"
open "$app"; check "第一次打開" "$? $(wait_version "$2")" "0 $2"
for _ in $(seq 60); do [ "$(pages)" -gt 0 ] && break; sleep .5; done
check "有打開設定頁" "$([ "$(pages)" -gt 0 ] && echo 有)" 有
sleep 3
check "只有一個程式在跑" "$(count)" 1
osascript -e 'tell application "Safari" to close every window' 2>/dev/null; sleep 1
open "$app"; check "執行中再點一次" "$? $(wait_version "$2")" "0 $2"
sleep 3
check "還是只有一個程式" "$(count)" 1
curl -s -X POST -H 'Content-Type: application/json' -d '{}' $url/api/quit; sleep 1
check "結束程式" "$(count)" 0
open "$app"; check "結束後再打開" "$? $(wait_version "$2")" "0 $2"
sleep 3
install "$3"
open "$app"; check "舊版還在跑時打開新版" "$? $(wait_version "$4")" "0 $4"
sleep 3
check "舊版已經結束" "$(count)" 1

# 從設定頁一鍵更新
post() { curl -s -m 60 -X POST -H 'Content-Type: application/json' -d '{}' "$url/$1"; }
web=$(mktemp -d); cp "$3" "$web/pkg"
echo "{\"tag_name\":\"$4\",\"html_url\":\"x\",\"assets\":[{\"name\":\"obs-now-playing-mac.zip\",\"browser_download_url\":\"http://127.0.0.1:8099/pkg\",\"digest\":\"sha256:$(shasum -a 256 "$3" | cut -d' ' -f1)\"}]}" > "$web/latest.json"
python3 -m http.server 8099 --bind 127.0.0.1 --directory "$web" 2>/dev/null & srv=$!
t=$SECONDS # Python 的伺服器在 Mac 上可能要查很久的主機名稱才開始接連線
until curl -sf -m 2 -o /dev/null http://127.0.0.1:8099/latest.json || [ $((SECONDS - t)) -ge 90 ]; do sleep 1; done
echo "測試伺服器等了 $((SECONDS - t)) 秒"
post api/quit; sleep 1; install "$1"; open "$app"; wait_version "$2" >/dev/null
echo "查詢：$(post api/update/check)"; echo "更新：$(post api/update/install)"
check "一鍵更新" "$(wait_version "$4")" "$4"
sleep 4
check "更新後只有一個程式" "$(count)" 1
check "沒有留下暫存檔" "$(ls -A /Applications | grep -c obs-now-playing-update)" 0
open "$app"; check "更新後再點一次" "$? $(version)" "0 $4"
kill $srv
curl -s -X POST -H 'Content-Type: application/json' -d '{}' $url/api/quit
exit $bad
