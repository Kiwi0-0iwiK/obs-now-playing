// 把正在出聲的分頁告訴本機的 OBS 正在播放程式。
// 瀏覽器只會把「最後開始播放的分頁」交給系統；它暫停後，其他還在播的分頁要靠這裡補上。
const URL_SITE = 'http://127.0.0.1:47474/api/site';
const BRAND = { 'Microsoft Edge': 'edge', Brave: 'brave', Opera: 'opera', Vivaldi: 'vivaldi' };
const browser = navigator.userAgentData?.brands.map(b => BRAND[b.brand]).find(Boolean) ?? 'chrome';
const { host_permissions } = chrome.runtime.getManifest();
const SITES = host_permissions.map(p => p.match(/^\*:\/\/\*\.(.+)\/\*$/)?.[1]).filter(Boolean);
const known = host => SITES.some(s => host === s || host.endsWith('.' + s));

// 在分頁裡執行：讀網站自己提供的歌曲資訊和播放進度
function probe() {
  const m = navigator.mediaSession?.metadata;
  const e = [...document.querySelectorAll('video,audio')].filter(x => !x.paused && !x.ended && !x.muted)
    .sort((a, b) => b.offsetWidth * b.offsetHeight - a.offsetWidth * a.offsetHeight)[0];
  const area = a => parseInt(a.sizes) || 0;
  return {
    media: !!e || navigator.mediaSession?.playbackState === 'playing',
    song: m?.title || '', artist: m?.artist || '', album: m?.album || '',
    art: [...m?.artwork ?? []].sort((a, b) => area(b) - area(a))[0]?.src ?? '',
    pos: e?.currentTime ?? 0, dur: Number.isFinite(e?.duration) ? e.duration : 0,
  };
}

async function read(t) {
  const host = new URL(t.url).hostname, tab = { id: t.id, host, title: t.title ?? '' };
  if (!known(host)) return tab; // 其他網站只送網域和標題
  try {
    const [r] = await chrome.scripting.executeScript({ target: { tabId: t.id }, world: 'MAIN', func: probe });
    return { ...tab, ...r.result };
  } catch { return tab; }
}

let turn = 0;
async function report() {
  const mine = ++turn;
  try {
    const tabs = await chrome.tabs.query({ audible: true });
    const list = await Promise.all(tabs.filter(t => t.url?.startsWith('http')).map(read));
    if (mine !== turn) return; // 有更新的一次在跑，用那次的
    // 程式可能比較晚開，出聲的時候每 30 秒補送一次；沒聲音就不再醒來
    if (list.length) await chrome.alarms.create('again', { periodInMinutes: .5 });
    else await chrome.alarms.clear('again');
    await fetch(URL_SITE + '?b=' + browser, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(list) });
  } catch { /* 程式沒開，或 Chrome 剛好停掉這個背景程式（No SW）：下次再送 */ }
}
// 標題常比歌曲資訊早一點換，過一會再讀一次
let later;
function changed() {
  report();
  clearTimeout(later);
  later = setTimeout(report, 2000);
}

chrome.tabs.onUpdated.addListener((id, change, tab) => {
  if (change.audible !== undefined || (tab.audible && (change.title || change.url))) changed();
});
chrome.tabs.onRemoved.addListener(report);
chrome.alarms.onAlarm.addListener(report);
chrome.runtime.onInstalled.addListener(report);
chrome.runtime.onStartup.addListener(report);
