'use strict';
// 疊加畫面和設定頁的縮圖共用這份繪製程式。
const NOTE = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><circle cx="7" cy="18" r="3"/><circle cx="18" cy="16" r="3"/><path d="M10 18V6l11-2v12"/></svg>';
const FONT = '"Noto Sans TC","Microsoft JhengHei UI","PingFang TC","Noto Sans CJK TC",system-ui,sans-serif';
// 查對照表，沒有就用英文原文；{0}、{1} 換成後面的參數。OBS 上的畫面沒有要翻譯的字，不會有 LANG。
const t = (s, ...a) => (LANG.words[s] || s).replace(/\{(\d)\}/g, (_, i) => a[i]);
const esc = s => String(s).replace(/[&<>"']/g, c => `&#${c.charCodeAt(0)};`);

function clock(s) {
  s = Math.max(0, Math.floor(s));
  const h = Math.floor(s / 3600), m = Math.floor(s / 60) % 60, x = String(s % 60).padStart(2, '0');
  return h ? `${h}:${String(m).padStart(2, '0')}:${x}` : `${m}:${x}`;
}

function widgetHTML(cfg, now, colors, style = cfg.style) {
  const r = now.art && colors[2] || 1, sleeve = style === 'disc' && r !== 1;
  const art = `<div class="art-box">${now.art ? `<img src="${esc(now.art)}" alt="">` : NOTE}</div>`;
  const text = `<div class="t"><span>${esc(now.title)}</span></div><div class="a">${esc(now.artist)}</div>`;
  const bar = cfg.bar && now.dur ? '<div class="bar"><i></i></div>' : '';
  const time = cfg.time && now.dur ? '<span class="time"></span>' : '';
  const app = cfg.app ? `<div class="app"><span>${esc(now.app)}</span></div>` : '';
  const foot = bar || time ? `<div class="row">${bar}${time}</div>` : '';
  const body = {
    card: `${art}<div class="txt">${app}${text}${foot}</div>`,
    pill: `${art}<div class="txt">${text}${bar}</div>`,
    disc: sleeve ? `${art}<div class="lp"></div><div class="txt">${app}${text}${foot}</div>` : `<div class="lp">${art}</div><div class="txt">${app}${text}${foot}</div>`,
    poster: `${art}<div class="txt">${text}${foot}${app}</div>`,
    line: app + text + foot,
  }[style];
  const cls = `w ${style}${now.playing ? ' play' : ''}${cfg.motion ? ' move' : ''}${sleeve ? ' sleeve' : ''}`;
  return `<div class="${cls}" style="--r:${r};--c1:${cfg.color || colors[0]};--c2:${colors[1]};--dot:${esc(now.dot)};--op:${cfg.opacity / 100}">${body}</div>`;
}

// 歌名放不下才捲動：先停一下讓人看清楚，再往左跑一圈接回開頭。
// 用固定步數把重畫限制在每秒約 30 次；關掉動畫時改成結尾加「…」。
function fitTitle(root, motion) {
  for (const e of root.querySelectorAll('.t')) {
    const span = e.firstElementChild, text = span.dataset.text ??= span.textContent;
    span.getAnimations().forEach(a => a.cancel());
    e.classList.remove('run');
    span.textContent = text;
    if (!motion || span.offsetWidth <= e.clientWidth + 1) continue;
    e.classList.add('run');
    const em = parseFloat(getComputedStyle(e).fontSize), gap = 2.5 * em, dist = span.offsetWidth + gap;
    const copy = document.createElement('span');
    copy.textContent = text;
    copy.style.marginLeft = gap + 'px';
    span.append(copy);
    const hold = 2000, travel = dist / (2.2 * em) * 1000, total = hold + travel;
    span.animate([
      { transform: 'none', offset: 0 },
      { transform: 'none', offset: hold / total, easing: `steps(${Math.max(2, Math.round(travel / 1000 * 30))})` },
      { transform: `translateX(${-dist}px)`, offset: 1 },
    ], { duration: total, iterations: Infinity });
  }
}

function setProgress(root, now, pos) {
  const w = root.querySelector('.w'), t = root.querySelector('.time');
  if (!w || !now.dur) return;
  w.style.setProperty('--k', (Math.min(pos, now.dur) / now.dur).toFixed(4));
  if (t) t.textContent = `${clock(pos)} / ${clock(now.dur)}`;
}

const GREY = ['#e6dfe4', '#29242b'];
const colorCache = new Map();
// 封面的寬高比。接近正方形的當正方形；太寬太長的還是會裁掉一點，免得擠掉文字。
function ratio(img) {
  const r = img.naturalWidth / img.naturalHeight;
  return !r || Math.abs(r - 1) < .05 ? 1 : +Math.min(1.8, Math.max(.75, r)).toFixed(3);
}
// 從封面取出代表色（亮的給進度條，暗的當底色）和寬高比。
async function coverColors(url) {
  if (!url) return GREY;
  if (colorCache.has(url)) return colorCache.get(url);
  let out = GREY;
  try {
    const img = new Image();
    img.src = url;
    await img.decode();
    out = [...GREY, ratio(img)];
    const c = document.createElement('canvas');
    c.width = c.height = 32;
    const g = c.getContext('2d', { willReadFrequently: true });
    g.drawImage(img, 0, 0, 32, 32);
    const p = g.getImageData(0, 0, 32, 32).data, bins = Array.from({ length: 18 }, () => [0, 0, 0, 0]);
    for (let i = 0; i < p.length; i += 4) {
      const r = p[i] / 255, gr = p[i + 1] / 255, b = p[i + 2] / 255;
      const hi = Math.max(r, gr, b), lo = Math.min(r, gr, b), d = hi - lo;
      if (d < .08 || p[i + 3] < 128) continue;
      let h = hi === r ? ((gr - b) / d + 6) % 6 : hi === gr ? (b - r) / d + 2 : (r - gr) / d + 4;
      h *= 60;
      const wgt = d * hi, bin = bins[Math.floor(h / 20) % 18], a = h * Math.PI / 180;
      bin[0] += wgt; bin[1] += Math.cos(a) * wgt; bin[2] += Math.sin(a) * wgt; bin[3] += d / hi * wgt;
    }
    const best = bins.reduce((a, b) => b[0] > a[0] ? b : a);
    if (best[0] > 8) {
      const h = Math.round((Math.atan2(best[2], best[1]) * 180 / Math.PI + 360) % 360), s = best[3] / best[0];
      out = [`hsl(${h} ${Math.round(60 + s * 35)}% 74%)`, `hsl(${h} ${Math.round(24 + s * 30)}% 17%)`, ratio(img)];
    }
  } catch { /* 封面壞掉就用灰色 */ }
  if (colorCache.size > 40) colorCache.clear();
  colorCache.set(url, out);
  return out;
}
