import {
  Drives, PickFolder, Scan, CancelScan, GetView, Info, Open, Reveal, Recycle, LargestFiles,
  CheckVersion, CreateReport, NoteError,
} from '../wailsjs/go/main/App';
import { EventsOn, ClipboardSetText, BrowserOpenURL } from '../wailsjs/runtime/runtime';

const $ = (id) => document.getElementById(id);
const IS_MAC = /Mac/.test(navigator.platform || navigator.userAgent);
const BIN = IS_MAC ? 'Trash' : 'Recycle Bin';
const FAMILY = '"Segoe UI", -apple-system, BlinkMacSystemFont, system-ui, sans-serif';
const FONT = '11px ' + FAMILY, FONT_B = '600 11px ' + FAMILY;
const canvas = $('map'), overlay = $('overlay');
const ctx = canvas.getContext('2d'), octx = overlay.getContext('2d');

let view = null;          // current View from the backend
let rects = [];           // drawn rectangles in paint order (parents before children)
let hover = null, selected = null, menuTarget = null;
let scanPath = null, scanTotalUsed = 0;
let colorMode = 'depth';
let W = 0, H = 0, dpr = 1, lastArea = 0;

// ---------- formatting ----------
function fmtBytes(b) {
  if (b < 1024) return b + ' B';
  const u = ['KB', 'MB', 'GB', 'TB', 'PB'];
  let i = -1;
  do { b /= 1024; i++; } while (b >= 1024 && i < u.length - 1);
  return (b >= 100 ? b.toFixed(0) : b >= 10 ? b.toFixed(1) : b.toFixed(2)) + ' ' + u[i];
}
const fmtNum = (n) => n.toLocaleString();

// ---------- colours ----------
const HUES = [205, 135, 42, 280, 12, 170, 325, 88, 235, 28];
const hue = (d) => HUES[((d % HUES.length) + HUES.length) % HUES.length];
const dirFill = (d) => `hsl(${hue(d)},28%,24%)`;
const dirHead = (d) => `hsl(${hue(d)},38%,40%)`;
const dirEdge = (d) => `hsl(${hue(d)},30%,14%)`;

const TYPES = [
  ['Video', 32, 'mp4 mkv avi mov wmv m4v webm mpg mpeg ts m2ts flv vob'],
  ['Audio', 290, 'mp3 wav flac aac ogg m4a wma opus aiff alac'],
  ['Images', 140, 'jpg jpeg png gif bmp tif tiff webp heic raw cr2 cr3 nef arw dng psd svg ico'],
  ['Archives', 0, 'zip rar 7z gz tgz bz2 xz tar cab zst lz4'],
  ['Programs', 210, 'exe dll sys msi msix appx ocx drv so dylib efi'],
  ['Disk images', 340, 'iso img vhd vhdx vmdk vdi qcow2 wim esd dmg'],
  ['Documents', 55, 'pdf doc docx xls xlsx ppt pptx txt rtf odt ods md csv epub'],
  ['Code', 175, 'go js ts c h cpp cs py java rs html css json xml yaml yml sh ps1 bat'],
  ['Data / DB', 100, 'db sqlite mdf ldf bak dat bin pak cache log tmp etl edb pst ost'],
];
const extType = new Map();
TYPES.forEach(([, h, exts], i) => exts.split(' ').forEach((e) => extType.set(e, i)));
function typeOf(name) {
  const dot = name.lastIndexOf('.');
  if (dot < 1) return -1;
  const t = extType.get(name.slice(dot + 1).toLowerCase());
  return t === undefined ? -1 : t;
}
function fileColor(n, depth) {
  if (colorMode === 'type') {
    const t = typeOf(n.n);
    return t < 0 ? 'hsl(220,6%,52%)' : `hsl(${TYPES[t][1]},55%,56%)`;
  }
  return `hsl(${hue(depth - 1)},48%,60%)`;
}

// ---------- squarified treemap layout ----------
function squarify(items, x, y, w, h, place) {
  let total = 0;
  for (const it of items) total += it.s;
  if (total <= 0 || w < 1 || h < 1) return;
  const scale = (w * h) / total;
  let i = 0;
  while (i < items.length && w >= 1 && h >= 1) {
    const short = Math.min(w, h);
    let rowSum = 0, best = Infinity, j = i;
    const first = items[i].s * scale;
    while (j < items.length) {
      const a = items[j].s * scale;
      if (a <= 0) { j++; continue; }
      const s = rowSum + a;
      const worst = Math.max((short * short * first) / (s * s), (s * s) / (short * short * a));
      if (j > i && worst > best) break;
      best = worst; rowSum = s; j++;
    }
    const thick = rowSum / short;
    if (w >= h) {
      let cy = y;
      for (let k = i; k < j; k++) {
        const hh = (items[k].s * scale) / thick;
        if (hh > 0) place(items[k], x, cy, thick, hh);
        cy += hh;
      }
      x += thick; w -= thick;
    } else {
      let cx = x;
      for (let k = i; k < j; k++) {
        const ww = (items[k].s * scale) / thick;
        if (ww > 0) place(items[k], cx, y, ww, thick);
        cx += ww;
      }
      y += thick; h -= thick;
    }
    i = j;
  }
}

// ---------- drawing ----------
function fitText(c, text, max) {
  if (max <= 6) return '';
  const w = c.measureText(text).width;
  if (w <= max) return text;
  let n = Math.floor((text.length * max) / w) - 1;
  while (n > 0 && c.measureText(text.slice(0, n) + '…').width > max) n--;
  return n > 0 ? text.slice(0, n) + '…' : '';
}

function childItems(n) {
  const items = n.c ? n.c.slice() : [];
  if (n.os > 0) {
    items.push({ id: -1, n: `${fmtNum(n.oc)} small item${n.oc === 1 ? '' : 's'}`, s: n.os, pseudo: 'other', owner: n });
    items.sort((a, b) => b.s - a.s);
  }
  return items;
}

function drawNode(n, x, y, w, h, depth, parent) {
  const x0 = Math.round(x), y0 = Math.round(y);
  const rw = Math.round(x + w) - x0, rh = Math.round(y + h) - y0;
  if (rw < 1 || rh < 1) return;
  rects.push({ x: x0, y: y0, w: rw, h: rh, n, depth, parent });

  if (n.pseudo) {
    drawPseudo(n, x0, y0, rw, rh);
    return;
  }
  if (n.d) {
    ctx.fillStyle = dirFill(depth);
    ctx.fillRect(x0, y0, rw, rh);
    if (rw >= 3 && rh >= 3) {
      ctx.strokeStyle = dirEdge(depth);
      ctx.lineWidth = 1;
      ctx.strokeRect(x0 + 0.5, y0 + 0.5, rw - 1, rh - 1);
    }
    const hdr = rw >= 36 && rh >= 30 ? 16 : 0;
    if (hdr) {
      ctx.fillStyle = dirHead(depth);
      ctx.fillRect(x0 + 1, y0 + 1, rw - 2, hdr - 1);
      ctx.fillStyle = '#fff';
      ctx.font = FONT_B;
      const size = fmtBytes(n.s);
      const sw = ctx.measureText(size).width;
      const room = rw - 10;
      let name = n.n + (n.x ? '  (access denied)' : '');
      if (sw + 40 < room) {
        name = fitText(ctx, name, room - sw - 10);
        ctx.fillText(name, x0 + 5, y0 + 12);
        ctx.fillStyle = 'rgba(255,255,255,.75)';
        ctx.font = FONT;
        ctx.fillText(size, x0 + rw - 5 - sw, y0 + 12);
      } else {
        ctx.fillText(fitText(ctx, name, room), x0 + 5, y0 + 12);
      }
    }
    const pad = rw > 10 && rh > 10 ? 2 : 0;
    const iy = y0 + (hdr || pad), ih = rh - (hdr || pad) - pad;
    if (rw - 2 * pad >= 2 && ih >= 2) {
      squarify(childItems(n), x0 + pad, iy, rw - 2 * pad, ih,
        (it, a, b, c, d) => drawNode(it, a, b, c, d, depth + 1, n));
    }
    return;
  }
  // file
  ctx.fillStyle = fileColor(n, depth);
  ctx.fillRect(x0, y0, rw, rh);
  if (rw >= 4 && rh >= 4) {
    ctx.fillStyle = 'rgba(255,255,255,.22)';
    ctx.fillRect(x0, y0, rw, 1); ctx.fillRect(x0, y0, 1, rh);
    ctx.fillStyle = 'rgba(0,0,0,.35)';
    ctx.fillRect(x0, y0 + rh - 1, rw, 1); ctx.fillRect(x0 + rw - 1, y0, 1, rh);
  }
  if (rw >= 34 && rh >= 15) {
    ctx.fillStyle = 'rgba(0,0,0,.85)';
    ctx.font = FONT;
    const t = fitText(ctx, n.n, rw - 8);
    const twoLines = rh >= 30;
    const ty = twoLines ? y0 + rh / 2 - 2 : y0 + rh / 2 + 4;
    if (t) ctx.fillText(t, x0 + 4, ty);
    if (twoLines) {
      ctx.fillStyle = 'rgba(0,0,0,.6)';
      ctx.fillText(fitText(ctx, fmtBytes(n.s), rw - 8), x0 + 4, ty + 13);
    }
  }
}

function drawPseudo(n, x, y, w, h) {
  const colors = { other: ['#3b3f47', '#4a4f59'], free: ['#1f3326', '#2c4a36'], unscanned: ['#3a2a2a', '#4d3636'] };
  const [bg, fg] = colors[n.pseudo];
  ctx.fillStyle = bg;
  ctx.fillRect(x, y, w, h);
  if (w >= 6 && h >= 6) {
    ctx.save();
    ctx.beginPath(); ctx.rect(x, y, w, h); ctx.clip();
    ctx.strokeStyle = fg; ctx.lineWidth = 1;
    ctx.beginPath();
    for (let k = -h; k < w; k += 8) { ctx.moveTo(x + k, y + h); ctx.lineTo(x + k + h, y); }
    ctx.stroke();
    ctx.restore();
  }
  if (w >= 50 && h >= 15) {
    ctx.fillStyle = 'rgba(255,255,255,.8)';
    ctx.font = (n.pseudo === 'other' ? '' : '600 ') + FONT;
    const label = fitText(ctx, n.n, w - 8);
    ctx.fillText(label, x + 4, y + Math.min(h / 2 + 4, 14));
    if (h >= 30 && n.pseudo !== 'other') {
      ctx.font = FONT;
      ctx.fillText(fitText(ctx, fmtBytes(n.s), w - 8), x + 4, y + Math.min(h / 2 + 4, 14) + 14);
    }
  }
}

function render() {
  if (!view) return;
  rects = [];
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  ctx.fillStyle = '#181a1f';
  ctx.fillRect(0, 0, W, H);
  ctx.textBaseline = 'alphabetic';
  const root = view.root;
  if (view.isVolume && view.atTop && $('showFree').checked) {
    const items = [root, { id: -2, n: 'Free space', s: view.free, pseudo: 'free' }];
    const unscanned = view.total - view.free - root.s;
    if (unscanned > view.total * 0.005) {
      items.push({ id: -3, n: 'Not scanned (system / no access)', s: unscanned, pseudo: 'unscanned' });
    }
    items.sort((a, b) => b.s - a.s);
    squarify(items, 0, 0, W, H, (it, x, y, w, h) => drawNode(it, x, y, w, h, 0, null));
  } else {
    drawNode(root, 0, 0, W, H, 0, null);
  }
  drawOverlay();
  updateLegend();
}

function drawOverlay() {
  octx.setTransform(dpr, 0, 0, dpr, 0, 0);
  octx.clearRect(0, 0, W, H);
  const mark = (r, color, width) => {
    if (!r) return;
    octx.strokeStyle = color; octx.lineWidth = width;
    octx.strokeRect(r.x + width / 2, r.y + width / 2, r.w - width, r.h - width);
  };
  if (hover && hover.n.d === undefined && hover.parent) {
    // outline the containing folder faintly when hovering a file
    const pr = rects.find((r) => r.n === hover.parent);
    mark(pr, 'rgba(255,255,255,.35)', 1);
  }
  mark(selected, '#4fb3c8', 3);
  mark(hover, '#ffffff', 2);
}

function updateLegend() {
  const lg = $('legend');
  if (colorMode !== 'type' || !view) { lg.hidden = true; return; }
  lg.innerHTML = TYPES.map(([name, h]) => `<div><i style="background:hsl(${h},55%,56%)"></i>${name}</div>`).join('')
    + '<div><i style="background:hsl(220,6%,52%)"></i>Other</div>';
  lg.hidden = false;
}

// ---------- hit testing & interaction ----------
function hit(px, py) {
  for (let i = rects.length - 1; i >= 0; i--) {
    const r = rects[i];
    if (px >= r.x && py >= r.y && px < r.x + r.w && py < r.y + r.h) return r;
  }
  return null;
}
const local = (e) => { const b = overlay.getBoundingClientRect(); return [e.clientX - b.left, e.clientY - b.top]; };

const tip = $('tip');
let infoReq = 0;
overlay.addEventListener('mousemove', (e) => {
  const [x, y] = local(e);
  const r = hit(x, y);
  if (r !== hover) {
    hover = r;
    drawOverlay();
    showStatus(r);
  }
  if (r) {
    const n = r.n;
    const pct = view.root.s ? ((n.s * 100) / view.root.s).toFixed(1) : '0';
    let extra = '';
    if (n.d) extra = ` · ${fmtNum(n.f || 0)} files`;
    if (n.pseudo === 'other') extra = ' · too small to draw — zoom in to see';
    tip.innerHTML = `<div class="tn"></div><div class="ts">${fmtBytes(n.s)} · ${pct}% of view${extra}</div>`;
    tip.firstChild.textContent = n.n;
    tip.hidden = false;
    const tw = tip.offsetWidth, th = tip.offsetHeight;
    let tx = e.clientX + 16, ty = e.clientY + 18;
    if (tx + tw > innerWidth - 4) tx = e.clientX - tw - 12;
    if (ty + th > innerHeight - 4) ty = e.clientY - th - 12;
    tip.style.left = tx + 'px'; tip.style.top = ty + 'px';
  } else tip.hidden = true;
});
overlay.addEventListener('mouseleave', () => { hover = null; tip.hidden = true; drawOverlay(); });

async function showStatus(r) {
  if (!r) { $('stMain').textContent = view ? view.path : ''; return; }
  if (r.n.id < 0) { $('stMain').textContent = r.n.n + ' — ' + fmtBytes(r.n.s); return; }
  const my = ++infoReq;
  try {
    const info = await Info(r.n.id);
    if (my !== infoReq) return;
    let s = `${info.path}   —   ${fmtBytes(info.size)} (${fmtNum(info.size)} bytes)`;
    if (info.isDir) s += `   ·   ${fmtNum(info.files)} files, ${fmtNum(info.dirs)} folders`;
    s += `   ·   ${info.pct.toFixed(2)}% of scan`;
    $('stMain').textContent = s;
  } catch { /* item gone */ }
}

overlay.addEventListener('click', (e) => {
  hideMenu();
  selected = hit(...local(e));
  drawOverlay();
});
overlay.addEventListener('dblclick', (e) => {
  const r = hit(...local(e));
  if (!r) return;
  if (r.n.pseudo === 'other') navigate(r.n.owner.id);
  else if (r.n.id < 0) return;
  else if (r.n.d) navigate(r.n.id);
  else Open(r.n.id).catch(err);
});
overlay.addEventListener('mouseup', (e) => { if (e.button === 3) goUp(); });

overlay.addEventListener('contextmenu', (e) => {
  e.preventDefault();
  const r = hit(...local(e));
  if (!r || r.n.id < 0) return hideMenu();
  selected = r; drawOverlay();
  menuTarget = r.n;
  const m = $('menu');
  m.querySelector('[data-cmd=zoom]').classList.toggle('disabled', !r.n.d || r.n === view.root);
  m.hidden = false;
  const mw = m.offsetWidth, mh = m.offsetHeight;
  m.style.left = Math.min(e.clientX, innerWidth - mw - 4) + 'px';
  m.style.top = Math.min(e.clientY, innerHeight - mh - 4) + 'px';
});
function hideMenu() { $('menu').hidden = true; }
document.addEventListener('mousedown', (e) => { if (!$('menu').contains(e.target)) hideMenu(); });
$('menu').addEventListener('click', async (e) => {
  const cmd = e.target.dataset.cmd;
  if (!cmd || !menuTarget) return;
  hideMenu();
  const n = menuTarget;
  try {
    if (cmd === 'zoom') navigate(n.id);
    else if (cmd === 'open') await Open(n.id);
    else if (cmd === 'reveal') await Reveal(n.id);
    else if (cmd === 'copy') { const i = await Info(n.id); await ClipboardSetText(i.path); flash('Path copied.'); }
    else if (cmd === 'recycle') {
      if (await Recycle(n.id)) { flash(`Moved ${n.n} to the ${BIN} (freed ${fmtBytes(n.s)}).`); selected = null; await navigate(view.root.id); }
    }
  } catch (ex) { err(ex); }
});

let wheelLock = 0;
overlay.addEventListener('wheel', (e) => {
  e.preventDefault();
  const now = Date.now();
  if (now - wheelLock < 250) return;
  wheelLock = now;
  if (e.deltaY > 0) return goUp();
  // zoom toward pointer: the top-level folder (child of view root) under the mouse
  const r = hit(...local(e));
  if (!r) return;
  let target = r.n.d ? r.n : r.parent;
  let cur = r;
  while (cur && cur.parent && cur.parent !== view.root) {
    cur = rects.find((q) => q.n === cur.parent);
  }
  if (cur && cur.n.d && cur.n !== view.root) target = cur.n;
  if (target && target !== view.root && target.id >= 0) navigate(target.id);
}, { passive: false });

document.addEventListener('keydown', (e) => {
  if (e.key === 'Escape') { hideMenu(); $('bigPanel').hidden = true; $('about').hidden = $('report').hidden = true; }
  if (!$('about').hidden || !$('report').hidden) return;
  if (!view || !$('progress').hidden) return;
  if (e.key === 'Backspace') { e.preventDefault(); goUp(); }
  if (e.key === 'Home') navigate(view.crumbs[0].id);
  if (e.key === 'F5') { e.preventDefault(); rescan(); }
});

// ---------- navigation ----------
async function navigate(id) {
  if ($('mapWrap').hidden) {
    $('home').hidden = true;
    $('mapWrap').hidden = false;
    fitCanvas();
  }
  try {
    lastArea = W * H;
    view = await GetView(id, lastArea);
  } catch (ex) { return err(ex); }
  hover = null; selected = null; tip.hidden = true;
  render();
  renderCrumbs();
  $('btnUp').disabled = $('btnTop').disabled = view.crumbs.length < 2;
  $('stMain').textContent = view.path;
  $('stRight').textContent = `${fmtBytes(view.root.s)} · ${fmtNum(view.root.f || 0)} files · ${fmtNum(view.dirs)} folders`;
  if (!$('bigPanel').hidden) loadBig();
}
function goUp() {
  if (view && view.crumbs.length > 1) navigate(view.crumbs[view.crumbs.length - 2].id);
}
function renderCrumbs() {
  const nav = $('crumbs');
  nav.innerHTML = '';
  view.crumbs.forEach((c, i) => {
    if (i) { const s = document.createElement('span'); s.textContent = '›'; nav.append(s); }
    const a = document.createElement('a');
    a.textContent = c.name;
    a.title = c.name;
    a.onclick = () => navigate(c.id);
    nav.append(a);
  });
}

// ---------- scanning ----------
async function startScan(path, used = 0) {
  scanPath = path; scanTotalUsed = used;
  $('home').hidden = true;
  $('mapWrap').hidden = false;
  $('pRoot').textContent = path;
  $('pBar').style.width = '0';
  $('progress').hidden = false;
  fitCanvas();
  try { await Scan(path); } catch (ex) { $('progress').hidden = true; err(ex); }
}
EventsOn('scan:progress', (p) => {
  $('pBytes').textContent = fmtBytes(p.bytes);
  $('pFiles').textContent = fmtNum(p.files);
  $('pDirs').textContent = fmtNum(p.dirs);
  $('pTime').textContent = `· ${p.elapsed.toFixed(0)} s`;
  $('pCur').textContent = p.current;
  const frac = scanTotalUsed > 0 ? Math.min(1, p.bytes / scanTotalUsed) : (p.elapsed % 3) / 3;
  $('pBar').style.width = (frac * 100).toFixed(1) + '%';
});
EventsOn('scan:done', async (r) => {
  $('progress').hidden = true;
  if (!r.ok) {
    if (view) $('stMain').textContent = view.path;
    else showHome();
    flash(r.error === 'cancelled' ? 'Scan cancelled.' : 'Scan failed: ' + r.error);
    return;
  }
  $('btnRescan').disabled = $('btnBig').disabled = false;
  await navigate(r.rootId);
  let msg = `Scanned ${fmtNum(r.files)} files in ${fmtNum(r.dirs)} folders (${fmtBytes(r.bytes)}) in ${r.elapsed.toFixed(1)} s`;
  if (r.errors) msg += ` — ${fmtNum(r.errors)} folder${r.errors === 1 ? '' : 's'} couldn't be read (${IS_MAC ? 'give SpaceMap Full Disk Access in System Settings' : 'run as administrator'} to include them)`;
  flash(msg, 8000);
});
function rescan() { if (scanPath) startScan(scanPath, scanTotalUsed); }

// ---------- home / drives ----------
async function showHome() {
  $('home').hidden = false;
  $('mapWrap').hidden = true;
  $('bigPanel').hidden = true;
  const box = $('drives');
  box.innerHTML = '<div class="sub">Loading drives…</div>';
  const drives = await Drives();
  box.innerHTML = '';
  for (const d of drives) {
    const used = d.total - d.free;
    const pct = d.total ? (used * 100) / d.total : 0;
    const el = document.createElement('div');
    el.className = 'drive';
    el.innerHTML = `<div class="dn"></div><div class="dt"></div>
      <div class="use ${pct > 90 ? 'full' : ''}"><div style="width:${pct.toFixed(1)}%"></div></div>
      <div class="ds">${fmtBytes(d.free)} free of ${fmtBytes(d.total)} · ${pct.toFixed(0)}% used</div>`;
    el.querySelector('.dn').textContent = IS_MAC ? (d.label || d.path) : `${d.path.slice(0, 2)}  ${d.label || ''}`;
    el.querySelector('.dt').textContent = [d.type, d.fs].filter(Boolean).join(' · ');
    el.onclick = () => startScan(d.path, used);
    box.append(el);
  }
  $('stMain').textContent = 'Ready.';
  $('stRight').textContent = '';
}

// ---------- largest files panel ----------
async function loadBig() {
  const list = $('bigList');
  list.innerHTML = '';
  try {
    const files = await LargestFiles(view.root.id, 100);
    for (const f of files) {
      const li = document.createElement('li');
      const name = f.path.split(/[\\/]/).pop();
      li.innerHTML = `<span class="bn"></span><span class="bp"></span>`;
      li.querySelector('.bn').textContent = `${fmtBytes(f.size)}  ${name}`;
      li.querySelector('.bp').textContent = f.path;
      li.title = `Click to show in ${IS_MAC ? 'Finder' : 'Explorer'}\n` + f.path;
      li.onclick = () => Reveal(f.id).catch(err);
      list.append(li);
    }
  } catch (ex) { err(ex); }
}

// ---------- misc ----------
let flashTimer = 0;
function flash(msg, ms = 5000) {
  $('stMain').textContent = msg;
  clearTimeout(flashTimer);
  flashTimer = setTimeout(() => { if (view) $('stMain').textContent = view.path; }, ms);
}
function err(ex) { flash('Error: ' + (ex && ex.message ? ex.message : ex)); }

function fitCanvas() {
  const wrap = $('mapWrap');
  dpr = window.devicePixelRatio || 1;
  W = wrap.clientWidth; H = wrap.clientHeight;
  for (const c of [canvas, overlay]) { c.width = Math.round(W * dpr); c.height = Math.round(H * dpr); }
}
let resizeTimer = 0;
new ResizeObserver(() => {
  clearTimeout(resizeTimer);
  resizeTimer = setTimeout(() => {
    if ($('mapWrap').hidden) return;
    fitCanvas();
    if (!view) return;
    // refetch when the canvas grew enough that more detail would be visible
    if (W * H > lastArea * 1.3) navigate(view.root.id); else render();
  }, 120);
}).observe($('mapWrap'));

$('btnHome').onclick = () => { if ($('progress').hidden) showHome(); };
// ---------- about and problem report ----------
// The GitHub button needs the latest version, the user's word that the problem
// happened again on it, and a report saved after that.
window.addEventListener('error', (e) => NoteError(`page: ${e.message} (line ${e.lineno})`));
window.addEventListener('unhandledrejection', (e) => NoteError(`page: ${e.reason?.message || e.reason}`));

let report = null;
const showReport = () => { $('rpGo').disabled = !(report && $('rpAgain').checked); };
$('btnAbout').onclick = async () => {
  $('about').hidden = false;
  $('abVer').textContent = (await CheckVersion()).version;
};
$('abClose').onclick = () => { $('about').hidden = true; };
$('rpClose').onclick = () => { $('report').hidden = true; };
$('abIssue').onclick = async () => {
  $('about').hidden = true; $('report').hidden = false;
  report = null;
  $('rpAgain').checked = false; $('rpAgain').disabled = true;
  $('rpUpdate').hidden = true; $('rpPath').textContent = ''; $('rpVer').textContent = 'Checking…';
  showReport();
  const v = await CheckVersion();
  $('rpUpdate').hidden = !v.newer;
  $('rpAgain').disabled = v.newer;
  $('rpAgainText').textContent = `It happened again on version ${v.newer ? v.latest : v.version}`;
  $('rpVer').textContent = v.newer ? `SpaceMap ${v.latest} is available and you have ${v.version}. Update, then try again.`
    : v.latest ? `You have the latest version, ${v.version}.`
    : `You have ${v.version}. SpaceMap could not check for a newer one, so please look on its web page.`;
};
$('rpUpdate').onclick = () => BrowserOpenURL('https://va3mw.github.io/SpaceMap/');
$('rpAgain').onchange = () => { report = null; $('rpPath').textContent = ''; showReport(); }; // the report holds this answer
$('rpSave').onclick = async () => {
  $('rpSave').disabled = true;
  try { report = await CreateReport($('rpAgain').checked); $('rpPath').textContent = 'Saved: ' + report.path; }
  catch (e) { $('rpPath').textContent = String(e); }
  $('rpSave').disabled = false;
  showReport();
};
$('rpGo').onclick = async () => {
  if (!await ClipboardSetText(report.text)) $('rpPath').textContent = 'Could not copy the report. Copy the text from the open file instead.';
  BrowserOpenURL('https://github.com/va3mw/SpaceMap/issues/new');
};

$('btnFolder').onclick = async () => { const p = await PickFolder(); if (p) startScan(p, 0); };
$('btnUp').onclick = goUp;
$('btnTop').onclick = () => view && navigate(view.crumbs[0].id);
$('btnRescan').onclick = rescan;
$('btnCancel').onclick = () => CancelScan();
$('showFree').onchange = () => render();
$('colorMode').onchange = (e) => { colorMode = e.target.value; render(); };
$('btnBig').onclick = () => {
  const p = $('bigPanel');
  p.hidden = !p.hidden;
  if (!p.hidden) loadBig();
};
$('bigClose').onclick = () => { $('bigPanel').hidden = true; };

if (IS_MAC) {
  document.querySelector('#menu [data-cmd=reveal]').textContent = 'Show in Finder';
  document.querySelector('#menu [data-cmd=recycle]').textContent = 'Move to Trash…';
}
showHome();
