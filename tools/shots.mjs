// 重拍 README 的圖片：先用 -port 47597 執行程式，再執行 node tools/shots.mjs [要拍的名稱…]
// 畫面是真的程式，歌曲和封面是這裡的假資料。需要 Chrome 和 ffmpeg。
import { spawn, execFileSync } from 'node:child_process';
import { mkdtempSync, rmSync, writeFileSync, mkdirSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const BASE = 'http://127.0.0.1:47597', OUT = 'docs/images';
const CHROME = process.env.CHROME || 'C:/Program Files/Google/Chrome/Application/chrome.exe';
const only = process.argv.slice(2);
const sleep = ms => new Promise(r => setTimeout(r, ms));

const svg = (body, w = 600, h = 600) => `<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}" viewBox="0 0 ${w} ${h}">${body}</svg>`;
const ART = {
  sunset: svg(`<defs><linearGradient id="s" x2="0" y2="1"><stop stop-color="#2d1b4e"/><stop offset=".45" stop-color="#c2436b"/><stop offset=".72" stop-color="#ff9a5a"/></linearGradient><linearGradient id="d" x2="0" y2="1"><stop stop-color="#ffe9a8"/><stop offset="1" stop-color="#ff7a5c"/></linearGradient></defs>
<rect width="600" height="600" fill="url(#s)"/><circle cx="300" cy="330" r="135" fill="url(#d)"/><path d="M0 400h600v200H0z" fill="#3a1c44"/>
${[410, 432, 458, 490, 528].map((y, i) => `<path d="M${215 - i * 32} ${y}h${170 + i * 64}" stroke="#ff9f6b" stroke-width="${4 + i * 1.6}" opacity="${.9 - i * .14}"/>`).join('')}
<path d="M0 400l90-70 70 48 60-34 80 56zM600 400l-60-84-70 56-50-28-70 56z" fill="#251233"/>`),
  lanterns: svg(`<rect width="600" height="600" fill="#0c2b36"/><path d="M0 470q150-70 300-10t300-30v170H0z" fill="#08202a"/>
${[[150, 190, 62], [330, 130, 44], [455, 250, 74], [260, 330, 52], [90, 370, 36], [420, 420, 40]].map(([x, y, r]) => `<circle cx="${x}" cy="${y}" r="${r * 1.9}" fill="#ffc15e" opacity=".1"/><ellipse cx="${x}" cy="${y}" rx="${r * .82}" ry="${r}" fill="#ffb84d"/><ellipse cx="${x}" cy="${y}" rx="${r * .36}" ry="${r}" fill="#ffdf9c"/><path d="M${x - r * .4} ${y - r}h${r * .8}M${x - r * .4} ${y + r}h${r * .8}" stroke="#7a3b1d" stroke-width="7"/><path d="M${x} ${y + r}v${r * .6}" stroke="#ffb84d" stroke-width="4"/>`).join('')}`),
  radio: svg(`<rect width="600" height="600" fill="#1a1440"/>${[270, 220, 170, 120, 70].map((r, i) => `<circle cx="300" cy="360" r="${r}" fill="none" stroke="${['#4b3fbf', '#6a5af0', '#8f7bff', '#b9a5ff', '#efe6ff'][i]}" stroke-width="22"/>`).join('')}<path d="M0 360h600v240H0z" fill="#120d30"/><path d="M300 360l-58 240h116z" fill="#efe6ff"/><circle cx="300" cy="360" r="26" fill="#ff6f91"/><circle cx="110" cy="90" r="5" fill="#fff"/><circle cx="470" cy="70" r="4" fill="#fff"/><circle cx="530" cy="170" r="5" fill="#fff"/><circle cx="60" cy="210" r="4" fill="#fff"/>`),
  video: svg(`<defs><linearGradient id="v" x2="0" y2="1"><stop stop-color="#0f6b6f"/><stop offset="1" stop-color="#b9e3c6"/></linearGradient></defs><rect width="960" height="600" fill="url(#v)"/><circle cx="700" cy="170" r="70" fill="#fff6d8"/><path d="M0 430l190-190 150 130 170-210 210 230 110-80 130 120v170H0z" fill="#14494d"/><path d="M0 500q240-60 480 0t480 0v100H0z" fill="#0b2f33"/>`, 960),
};
const SONGS = {
  en: [['Sunset Express', 'Coastline', 'spotify', 'Spotify', '#1ed760', 'sunset', 228], ['Paper Lanterns', 'Mori & the Tide', 'chrome', 'YouTube', '#ff4e45', 'lanterns', 251], ['Midnight Radio', 'Static Garden', 'foobar2000', 'foobar2000', '#d9d9d9', 'radio', 197], ['Mountain Train, Live Session', 'Northbound', 'chrome', 'YouTube', '#ff4e45', 'video', 305]],
  'zh-TW': [['黃昏列車', '海岸線樂團', 'spotify', 'Spotify', '#1ed760', 'sunset', 228], ['河上的紙燈籠', '森與潮汐', 'chrome', 'YouTube', '#ff4e45', 'lanterns', 251], ['午夜電台', '雜訊花園', 'foobar2000', 'foobar2000', '#d9d9d9', 'radio', 197], ['山間列車 現場版', '北上', 'chrome', 'YouTube', '#ff4e45', 'video', 305]],
};
const CFG = { pick: 'auto', show: {}, names: {}, style: 'card', color: '', size: 100, opacity: 88, align: 'bl', bar: true, time: true, app: true, hide: true, brief: false, briefSec: 8, motion: true, font: '', css: '' };

// 在網頁裡執行：用假的資料取代程式送來的狀態
function fake({ songs, cfg, version, lang }) {
  const q = new URLSearchParams(location.search);
  const now = (i, pos) => { const [title, artist, id, app, dot, art, dur] = songs[i]; return { id, app, dot, title, artist, album: '', playing: true, dur, pos, art }; };
  window.FAKE = true;
  window.EventSource = class {
    constructor(url) {
      const send = o => this.onmessage?.({ data: JSON.stringify({ cfg: { ...cfg, ...JSON.parse(q.get('cfg') || '{}') }, obs: 1, autostart: true, version, lang, ...o }) });
      setTimeout(() => {
        this.onopen?.();
        if (url.includes('settings')) return send({
          now: now(0, 84), profile: 'default', profiles: ['chatting', 'default', 'game'], pickName: 'auto',
          apps: [{ id: 'spotify', name: 'Spotify', orig: 'Spotify', title: songs[0][0], site: '', siteOrig: '', playing: true, show: true },
            { id: 'chrome', name: 'Chrome', orig: 'Chrome', title: songs[1][0], site: 'YouTube', siteOrig: 'YouTube', browser: true, playing: false, show: false },
            { id: 'foobar2000', name: 'foobar2000', orig: 'foobar2000', title: songs[2][0], site: '', siteOrig: '', playing: false, show: true }],
        });
        send({ now: now(+q.get('song') || 0, +q.get('pos') || 84) });
        if (q.has('loop')) [[3200, 1, 12], [6700, 3, 5], [10200, 0, 84]].forEach(([t, i, p]) => setTimeout(() => send({ now: now(i, p) }), t));
      }, 50);
    }
    close() {}
  };
}

const overlay = o => `/overlay?${new URLSearchParams({ ...o, cfg: JSON.stringify(o.cfg || {}) })}`;
const SCENE = `<style>*{box-sizing:border-box}body{margin:0;overflow:hidden;background:#101426}
.sky{position:absolute;inset:0;background:linear-gradient(#141a3a,#3b3a78 45%,#a65f8e 72%,#f0a07c)}
svg{position:absolute;inset:0;width:100%;height:100%}
.cam{position:absolute;right:28px;top:28px;width:212px;height:140px;border-radius:12px;background:linear-gradient(160deg,#2c3158,#59406f);box-shadow:0 0 0 3px #ffffff26,0 12px 30px #0006;overflow:hidden}
.live{position:absolute;left:28px;top:28px;font:700 15px system-ui;color:#fff;background:#e5304f;border-radius:6px;padding:5px 11px;letter-spacing:.06em}
iframe{position:absolute;left:28px;bottom:28px;width:560px;height:367px;border:0;color-scheme:normal}</style>
<div class="sky"></div><svg viewBox="0 0 960 540" preserveAspectRatio="none"><g fill="#fff">${Array.from({ length: 46 }, (_, i) => `<circle cx="${(i * 211) % 960}" cy="${(i * 67) % 230}" r="${i % 5 ? 1 : 1.8}" opacity="${.35 + (i % 4) * .15}"/>`).join('')}</g>
<circle cx="640" cy="330" r="62" fill="#ffd9a0"/><path d="M0 390l120-90 110 70 140-130 150 140 120-80 130 90 100-60 90 50v160H0z" fill="#54406f"/><path d="M0 450l150-70 170 60 190-90 180 90 140-50 130 40v110H0z" fill="#33284f"/><path d="M0 500q240-60 480-10t480-14v64H0z" fill="#1a1530"/>
<g fill="#0f0c20">${[60, 118, 700, 762, 846, 905].map((x, i) => `<path d="M${x} ${506 - i % 3 * 6}l-26 0 16-34-10 0 20-44 20 44-10 0 16 34z"/>`).join('')}</g></svg>
<div class="live">LIVE</div><div class="cam"><svg viewBox="0 0 212 140"><circle cx="106" cy="66" r="27" fill="#e9c4a6"/><path d="M76 62q2-36 30-36t30 36q-8-18-30-18t-30 18z" fill="#2a1f2f"/><path d="M52 140q4-44 54-44t54 44z" fill="#ff7d95"/><path d="M75 70q-2-46 31-46t31 46" fill="none" stroke="#1c1830" stroke-width="7"/><rect x="67" y="60" width="13" height="24" rx="6" fill="#1c1830"/><rect x="132" y="60" width="13" height="24" rx="6" fill="#1c1830"/></svg></div>`;
const gallery = names => `<style>body{margin:0;padding:22px;display:grid;grid-template-columns:repeat(6,1fr);gap:16px;background:transparent;font:600 17px "Segoe UI",system-ui,sans-serif}
div{position:relative;height:230px;border-radius:14px;overflow:hidden;background:linear-gradient(150deg,#4c4a86,#8d5f8f 70%,#d08b7d);grid-column:span 2}div:nth-child(-n+2){grid-column:span 3}
iframe{position:absolute;border:0;left:50%;top:42%;transform:translate(-50%,-50%);color-scheme:normal}span{position:absolute;left:0;right:0;bottom:0;padding:8px 14px;color:#fff;background:#0005}</style>
${[['card', 0, 100], ['disc', 2, 96], ['pill', 1, 74], ['poster', 1, 46], ['line', 0, 66]].map(([style, song, size], i) => `<div><iframe style="width:640px;height:420px" src="${overlay({ song, pos: 84, cfg: { style, size, motion: false } }).replace(/"/g, '&quot;')}"></iframe><span>${names[i]}</span></div>`).join('')}`;

const LANGS = { en: '', 'zh-TW': '.zh-TW' };
const NAMES = { en: ['Card', 'Vinyl', 'Pill', 'Poster', 'Text only'], 'zh-TW': ['封面卡片', '黑膠唱片', '小膠囊', '直式海報', '純文字'] };

const dir = mkdtempSync(join(tmpdir(), 'shots-'));
const chrome = spawn(CHROME, ['--headless=new', '--remote-debugging-port=0', '--no-first-run', '--hide-scrollbars', '--disable-extensions', `--user-data-dir=${dir}`, 'about:blank'], { stdio: ['ignore', 'ignore', 'pipe'] });
const wsURL = await new Promise(r => { let b = ''; chrome.stderr.on('data', d => { const m = (b += d).match(/ws:\/\/\S+/); if (m) r(m[0]); }); });
const port = new URL(wsURL).port;
const version = await (await fetch(BASE + '/api/version')).text();

async function open(path, { lang, width, height, scale = 2, dark = false, html }) {
  await fetch(BASE + '/api/language', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ lang }) });
  const target = await (await fetch(`http://127.0.0.1:${port}/json/new?about:blank`, { method: 'PUT' })).json();
  const ws = new WebSocket(target.webSocketDebuggerUrl);
  await new Promise(r => ws.onopen = r);
  let id = 0;
  const wait = new Map(), send = (method, params = {}) => new Promise((ok, no) => { wait.set(++id, [ok, no]); ws.send(JSON.stringify({ id, method, params })); });
  ws.onmessage = e => {
    const m = JSON.parse(e.data);
    if (m.id) { const [ok, no] = wait.get(m.id); m.error ? no(Error(m.error.message)) : ok(m.result); }
    if (m.method === 'Runtime.exceptionThrown') console.error('網頁錯誤', m.params.exceptionDetails.exception?.description);
    if (m.method === 'Fetch.requestPaused') {
      const u = new URL(m.params.request.url), art = ART[u.pathname.replace('/art/', '')];
      if (!art && !u.pathname.endsWith('/demo')) { console.error('不是假資料的封面，停止', u.href); chrome.kill(); process.exit(1); }
      send('Fetch.fulfillRequest', { requestId: m.params.requestId, responseCode: 200, body: Buffer.from(art || html).toString('base64'), responseHeaders: [{ name: 'Content-Type', value: art ? 'image/svg+xml' : 'text/html; charset=utf-8' }] });
    }
  };
  await send('Page.enable'); // 沒有這行，下面的假資料不會生效
  await send('Runtime.enable');
  await send('Fetch.enable', { patterns: [{ urlPattern: '*/art/*' }, { urlPattern: '*/demo' }] });
  await send('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: scale, mobile: false });
  await send('Emulation.setEmulatedMedia', { features: [{ name: 'prefers-color-scheme', value: dark ? 'dark' : 'light' }] });
  await send('Emulation.setDefaultBackgroundColorOverride', { color: { r: 0, g: 0, b: 0, a: 0 } });
  await send('Page.addScriptToEvaluateOnNewDocument', { source: `(${fake})(${JSON.stringify({ songs: SONGS[lang], cfg: CFG, version, lang })})` });
  await send('Page.navigate', { url: BASE + path });
  await sleep(300);
  const real = (await send('Runtime.evaluate', { expression: '!window.FAKE || [...document.querySelectorAll("iframe")].some(f => !f.contentWindow.FAKE)', returnByValue: true })).result.value;
  if (real !== false) { chrome.kill(); throw Error('假資料沒有生效，停止拍照，免得拍到真正在播的內容'); }
  return { send, run: async s => (await send('Runtime.evaluate', { expression: s, returnByValue: true, awaitPromise: true })).result.value,
    shot: async (o = {}) => Buffer.from((await send('Page.captureScreenshot', { format: 'png', ...o })).data, 'base64'),
    close: () => { ws.close(); return fetch(`http://127.0.0.1:${port}/json/close/${target.id}`); } };
}

const webp = (png, out) => { const f = join(dir, 'x.png'); writeFileSync(f, png); execFileSync('ffmpeg', ['-v', 'error', '-y', '-i', f, '-c:v', 'libwebp', '-lossless', '1', out]); console.log(out); };
const want = n => !only.length || only.includes(n);
mkdirSync(OUT, { recursive: true });
try {
  for (const lang in LANGS) {
    const sfx = LANGS[lang];
    if (want('styles')) {
      const p = await open('/demo', { lang, width: 1100, height: 520, html: gallery(NAMES[lang]) });
      await sleep(2000);
      await p.run(`for (const f of document.querySelectorAll('iframe')) { const w = f.contentDocument.querySelector('.w'); f.style.width = w.offsetWidth + 2 + 'px'; f.style.height = w.offsetHeight + 2 + 'px'; }`); // 縮到剛好，才能置中
      await sleep(700);
      webp(await p.shot(), `${OUT}/styles${sfx}.webp`);
      await p.close();
    }
    if (want('settings')) for (const dark of [false, true]) {
      const p = await open('/', { lang, width: 1160, height: 940, dark });
      await sleep(2500);
      webp(await p.shot(), `${OUT}/settings${dark ? '-dark' : ''}${sfx}.webp`);
      if (process.env.FULL) {
        const h = await p.run('document.documentElement.scrollHeight');
        writeFileSync(join(process.env.FULL, `full-${lang}-${dark ? 'dark' : 'light'}.png`), await p.shot({ captureBeyondViewport: true, clip: { x: 0, y: 0, width: 1160, height: h, scale: .6 } }));
      }
      await p.close();
    }
    if (want('demo')) {
      const p = await open('/demo', { lang, width: 960, height: 540, scale: 1, html: SCENE + `<iframe src="${overlay({ loop: 1, cfg: { size: 104 } }).replace(/"/g, '&quot;')}"></iframe>` });
      await sleep(1600);
      const frames = [], start = performance.now();
      while (performance.now() - start < 11400) {
        const at = performance.now();
        frames.push([at, await p.shot()]);
        await sleep(Math.max(0, 50 - (performance.now() - at)));
      }
      const list = frames.map(([at, b], i) => { const f = join(dir, `f${i}.png`); writeFileSync(f, b); return `file '${f.replaceAll('\\', '/')}'\nduration ${(((frames[i + 1]?.[0] ?? at + 60) - at) / 1000).toFixed(3)}`; });
      writeFileSync(join(dir, 'list.txt'), list.join('\n'));
      execFileSync('ffmpeg', ['-v', 'error', '-y', '-f', 'concat', '-safe', '0', '-i', join(dir, 'list.txt'), '-vf', 'fps=20', '-c:v', 'libwebp_anim', '-q:v', '94', '-compression_level', '4', '-cr_threshold', '0', '-loop', '0', `${OUT}/demo${sfx}.webp`]);
      console.log(`${OUT}/demo${sfx}.webp`, frames.length, 'frames');
      await p.close();
    }
  }
} finally {
  const done = new Promise(r => chrome.on('exit', r));
  chrome.kill();
  await done;
  await sleep(500);
  try { rmSync(dir, { recursive: true, force: true, maxRetries: 5 }); } catch { console.error('暫存資料夾沒刪乾淨', dir); }
}
process.exit(0);
