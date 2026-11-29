'use strict';
// ---------------------------------------------------------------- i18n
let T = {}, TEN = {};
const t = k => T[k] || TEN[k] || k;
async function loadLang(code) {
  TEN = await (await fetch('/i18n/en.json')).json();
  T = code === 'en' ? TEN : await (await fetch('/i18n/' + code + '.json')).json().catch(() => ({}));
  document.documentElement.lang = code;
  document.querySelectorAll('[data-i18n]').forEach(e => e.textContent = t(e.dataset.i18n));
  document.querySelectorAll('[data-i18n-ph]').forEach(e => e.placeholder = t(e.dataset.i18nPh));
}

// ---------------------------------------------------------------- map and layers
const map = L.map('map', { preferCanvas: true, zoomControl: true }).setView([49.29, 10.70], 13);
const BVV = () => t('attr.bvv');
const wmts = (layer, maxNative) => L.tileLayer('https://wmtsod{s}.bayernwolke.de/wmts/' + layer + '/smerc/{z}/{x}/{y}',
  { subdomains: '123456789', maxZoom: 21, maxNativeZoom: maxNative || 19, attribution: BVV() });
const wms = (url, layer, opts) => L.tileLayer.wms(url, Object.assign({ layers: layer, format: 'image/png', version: '1.3.0',
  maxZoom: 21, attribution: BVV() }, opts || {}));
const G = 'https://geoservices.bayern.de/od/wms/';
const BASES = {
  osm: () => L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', { maxZoom: 21, maxNativeZoom: 19, attribution: '&copy; OpenStreetMap' }),
  by_webkarte: () => wmts('by_webkarte'),
  by_topo: () => wmts('by_amtl_karte'),
  by_dop: () => wmts('by_dop'),
  by_dop20: () => wms(G + 'dop/v1/dop20', 'by_dop20c', { format: 'image/jpeg' }),
  by_dop40: () => wms(G + 'dop/v1/dop40', 'by_dop40c', { format: 'image/jpeg' }),
  by_cir: () => wmts('by_dop_cir'),
  by_hist: () => wms(G + 'histdop/v1/histdop', 'by_dop_' + document.getElementById('year').value + '_h', { format: 'image/jpeg' }),
};
const OVERLAYS = {
  orm: () => L.tileLayer('https://{s}.tiles.openrailwaymap.org/standard/{z}/{x}/{y}.png', { maxZoom: 21, maxNativeZoom: 19, opacity: .8, attribution: 'OpenRailwayMap' }),
  labels: () => wmts('by_label'),
  relief: () => wms(G + 'dgm/v1/relief', 'by_relief_schraeglicht', { opacity: .45 }),
  contours: () => wms(G + 'dgm/v1/hl', 'by_hl_b', { transparent: true }),
  landuse: () => wms(G + 'alkis/v1/tn', 'by_alkis_tn_komplett', { transparent: true, opacity: .55 }),
};
// our route's own data (GeoJSON exported from the route build)
const ROUTE_STYLE = {
  tracks: { color: '#c00000', weight: 2 },
  roads: f => ({ color: f.properties.kind === 'bridge' ? '#7a3cff' : '#555', weight: 2, opacity: .8 }),
  buildings: { color: '#e07000', weight: 1, fillOpacity: .15 },
  platforms: f => ({ color: f.properties.kind === 'strip' ? '#6fa8ff' : '#0050c8', weight: 3 }),
  ponds: { color: '#0077cc', weight: 1, fillColor: '#3399ff', fillOpacity: .5 },
  catenary: { color: '#008a5e', weight: 2 },
  markers: { color: '#00a000', weight: 6, opacity: .7 },
};
const routeLayers = {};
let routeId = null;
function routeLayer(name) {
  if (routeLayers[name]) return routeLayers[name];
  const g = L.geoJSON(null, {
    style: ROUTE_STYLE[name],
    pointToLayer: (f, ll) => name === 'axis'
      ? L.marker(ll, { icon: L.divIcon({ className: 'km', html: (f.properties.s / 1000).toFixed(1), iconSize: [30, 12] }) })
      : L.circleMarker(ll, { radius: name === 'crossings' ? 7 : 3, color: name === 'furniture' ? '#0050c8' : (name === 'crossings' ? '#c00' : '#008a5e'), weight: 1, fillOpacity: .8 }),
    onEachFeature: (f, l) => l.bindTooltip(Object.entries(f.properties).map(([k, v]) => k + ': ' + v).join('<br>')),
  });
  g.on('add', async () => {
    if (g._loaded || !routeId) return;
    g._loaded = true;
    const r = await fetch('/routes/' + routeId + '/' + name + '.geojson');
    if (r.ok) g.addData(await r.json());
  });
  return routeLayers[name] = g;
}

let baseLayer = null, layerCtl = null, active = {};
const overlayInst = {};
function buildLayerControl(routeInfo) {
  if (layerCtl) layerCtl.remove();
  const bases = {}, ovl = {};
  for (const k of Object.keys(BASES)) if (k !== 'by_hist') bases[t('layer.' + k)] = getBase(k);
  for (const k of Object.keys(OVERLAYS)) ovl[t('layer.' + k)] = overlayInst[k] || (overlayInst[k] = trackLoading(OVERLAYS[k]()));
  if (routeInfo) for (const n of routeInfo.layers) ovl['🚆 ' + t('layer.' + n)] = routeLayer(n);
  ovl['⚑ ' + t('layer.reports')] = repLayer;
  ovl['〰 ' + t('layer.trail')] = trail;
  ovl['📷 ' + t('layer.shots')] = shotLayer;
  ovl['📷 ' + t('layer.photos')] = photoLayer;
  layerCtl = L.control.layers(bases, ovl, { collapsed: false }).addTo(map);
}
const baseInst = {};
let loadingN = 0;
function trackLoading(l) {
  l.on('loading', () => { loadingN++; showLoading(); });
  l.on('load', () => { loadingN = Math.max(0, loadingN - 1); showLoading(); });
  return l;
}
function showLoading() { document.getElementById('loading').style.display = loadingN > 0 ? 'block' : 'none'; }
function getBase(k) { return baseInst[k] || (baseInst[k] = trackLoading(BASES[k]())); }

// ---------------------------------------------------------------- compare slider ("swipe")
map.createPane('compare').style.zIndex = 250;
let cmpLayer = null, ratio = 0.5;
const divider = document.getElementById('divider');
function clip() {
  if (!cmpLayer) return;
  const nw = map.containerPointToLayerPoint([0, 0]), se = map.containerPointToLayerPoint(map.getSize());
  const x = nw.x + map.getSize().x * ratio;
  map.getPane('compare').style.clip = 'rect(' + [nw.y, se.x, se.y, x].join('px,') + 'px)';
  divider.style.left = (map.getSize().x * ratio) + 'px';
}
function setCompare(k) {
  if (cmpLayer) { map.removeLayer(cmpLayer); cmpLayer = null; }
  document.getElementById('histrow').hidden = k !== 'by_hist';
  divider.style.display = k ? 'block' : 'none';
  if (!k) return;
  cmpLayer = trackLoading(BASES[k]());
  cmpLayer.options.pane = 'compare';
  cmpLayer.addTo(map);
  clip();
}
map.on('move zoom resize', clip);
let dragging = false;
document.getElementById('handle').addEventListener('mousedown', e => { dragging = true; map.dragging.disable(); e.preventDefault(); });
document.addEventListener('mouseup', () => { if (dragging) { dragging = false; map.dragging.enable(); } });
document.addEventListener('mousemove', e => {
  if (!dragging) return;
  const r = map.getContainer().getBoundingClientRect();
  ratio = Math.min(0.98, Math.max(0.02, (e.clientX - r.left) / r.width));
  clip();
});

// ---------------------------------------------------------------- train
const arrowIcon = L.divIcon({ className: '', html: '<div class="arrow" id="arrow"></div>', iconSize: [18, 28], iconAnchor: [9, 14] });
let train = null, lastTrail = null, nRep = -1;
const trail = L.polyline([], { color: '#d00', weight: 3, opacity: .6 }).addTo(map);
async function poll() {
  let d;
  try { d = await (await fetch('/api/state')).json(); } catch (e) { document.getElementById('st').textContent = t('status.offline'); return; }
  const v = d.view;
  document.getElementById('update').hidden = !d.update;
  try { showDrive(d.drive, d.job, d.pos); } catch (e) { console.error(e); }
  for (const c of d.ui || []) try { applyUI(c); } catch (e) { console.error(e); }
  if (d.reports !== nRep) { nRep = d.reports; loadReports(); }
  const st = document.getElementById('st');
  if (!v.ok) { st.textContent = t('status.nodata'); return; }
  const p = [v.lat, v.lon], pm = [v.mlat, v.mlon];
  if (!lastTrail || map.distance(lastTrail, pm) > 5) { trail.addLatLng(pm); lastTrail = pm; }
  if (!train) { train = L.marker(p, { icon: arrowIcon, zIndexOffset: 1000 }).addTo(map); map.setView(p, 16); } else train.setLatLng(p);
  const a = document.getElementById('arrow');
  if (a && v.hdg !== null) a.style.transform = 'rotate(' + v.hdg + 'deg)';
  if (document.getElementById('follow').checked) map.panTo(p, { animate: false });
  st.textContent = v.time + '  ' + (v.kmh !== null ? Math.round(v.kmh) + ' km/h  ' : '') + t('status.gradient') + ' ' + v.gradient + ' %';
}
setInterval(poll, 500);
addEventListener('pagehide', () => navigator.sendBeacon('/api/bye'));

// ---------------------------------------------------------------- reports
const repLayer = L.layerGroup().addTo(map);
const esc = s => (s || '').replace(/&/g, '&amp;').replace(/</g, '&lt;');
async function loadReports() {
  const rs = await (await fetch('/api/reports')).json() || [];
  const showDone = document.getElementById('showdone').checked;
  const list = document.getElementById('list');
  list.innerHTML = '';
  repLayer.clearLayers();
  rs.slice().reverse().forEach(r => {
    if (r.erledigt && !showDone) return;
    L.marker([r.lat, r.lon], { icon: L.divIcon({ className: '', html: '<div class="rep' + (r.erledigt ? ' done' : '') + '">' + r.id + '</div>', iconSize: [22, 22], iconAnchor: [11, 11] }) })
      .bindTooltip('#' + r.id + ' ' + esc(r.notiz)).addTo(repLayer);
    const el = document.createElement('div');
    el.className = 'r' + (r.erledigt ? ' done' : '');
    el.innerHTML = '<b>#' + r.id + '</b> ' + esc(r.spielzeit) + (r.kmh !== null ? ' · ' + Math.round(r.kmh) + ' km/h' : '') +
      (r.foto ? '<a href="/photos/' + encodeURIComponent(r.foto) + '" target="_blank">' + t('report.photo') + '</a>' : '') +
      '<br><small>' + r.lat.toFixed(5) + ', ' + r.lon.toFixed(5) + '</small>' +
      '<textarea rows="2" placeholder="' + esc(t('report.note_placeholder')) + '">' + esc(r.notiz) + '</textarea>' +
      '<label><input type="checkbox"' + (r.erledigt ? ' checked' : '') + '> ' + t('report.done') + '</label>' +
      ' <button class="go" title="' + esc(t('report.drive_hint')) + '">' + t('report.drive') + '</button>';
    el.onclick = e => { if (!['TEXTAREA', 'INPUT', 'A', 'BUTTON'].includes(e.target.tagName)) { document.getElementById('follow').checked = false; map.setView([r.lat, r.lon], 18); } };
    const ta = el.querySelector('textarea');
    ta.onchange = () => fetch('/api/reports/update?id=' + r.id + '&note=' + encodeURIComponent(ta.value));
    el.querySelector('button.go').onclick = async () => {
      const p = await (await fetch('/api/project?lat=' + r.lat + '&lon=' + r.lon)).json();
      if (!p.ok) { alert(t('report.not_on_line')); return; }
      document.getElementById('follow').checked = true;
      fetch('/api/drive?line=' + encodeURIComponent(p.line) + '&km=' + p.km.toFixed(4) + '&speed=' + document.getElementById('dspeed').value);
    };
    const cb = el.querySelector('input');
    cb.onchange = () => fetch('/api/reports/update?id=' + r.id + '&done=' + (cb.checked ? 1 : 0)).then(loadReports);
    list.appendChild(el);
  });
}
document.getElementById('showdone').onchange = loadReports;
document.getElementById('mark').onclick = async () => {
  const r = await (await fetch('/api/reports/new')).json();
  if (!r.ok) alert(t('report.no_position'));
};

// ---------------------------------------------------------------- start
(async function start() {
  const c = await (await fetch('/api/config')).json();
  const langs = c.languages;
  const nav = (navigator.language || 'en').slice(0, 2);
  const lang = c.config.language || (langs[nav] ? nav : 'en');
  const ls = document.getElementById('lang');
  for (const [k, v] of Object.entries(langs).sort()) ls.add(new Option(v || k, k, false, k === lang));
  await loadLang(lang);
  const off = document.getElementById('off');
  off.value = c.config.frontOffset;
  off.onchange = () => fetch('/api/config?frontOffset=' + encodeURIComponent(off.value));
  const years = document.getElementById('year');
  for (let y = 2025; y >= 2004; y--) years.add(new Option(y, y));
  years.onchange = () => setCompare('by_hist');
  const routes = await (await fetch('/api/routes')).json() || [];
  const route = routes.find(r => r.id === c.config.route) || routes[0];
  if (route) { routeId = route.id; routeLayer('tracks').addTo(map); routeLayer('markers').addTo(map); setTimeout(loadStops, 500); }
  getBase('osm').addTo(map);
  const cmp = document.getElementById('compare');
  function fillCompare() {
    const cur = cmp.value;
    cmp.innerHTML = '';
    cmp.add(new Option(t('panel.compare_off'), ''));
    for (const k of Object.keys(BASES)) cmp.add(new Option(t('layer.' + k), k));
    cmp.value = cur;
  }
  fillCompare();
  cmp.onchange = () => setCompare(cmp.value);
  await initAutomation(c);
  buildLayerControl(route);
  ls.onchange = async () => {
    await fetch('/api/config?language=' + ls.value);
    await loadLang(ls.value);
    fillCompare(); buildLayerControl(route); loadReports(); initAutomation(c); loadJobs();
  };
})();

// ---------------------------------------------------------------- driving automation, camera, survey, jobs
const $ = id => document.getElementById(id);
let routeLines = [], lastJobSig = '';
async function initAutomation(cfg) {
  routeLines = await (await fetch('/api/route')).json() || [];
  for (const sel of [$('dline'), $('sline')]) {
    sel.innerHTML = '';
    for (const l of routeLines) sel.add(new Option(l.id + ' (km ' + l.from.toFixed(1) + '–' + l.to.toFixed(1) + ')', l.id));
  }
  const fillRange = () => {
    const l = routeLines.find(x => x.id === $('sline').value);
    if (l) { $('sfrom').value = Math.ceil(l.from * 10) / 10; $('sto').value = Math.floor(l.to * 10) / 10; }
  };
  $('sline').onchange = fillRange; fillRange();
  const views = cfg.views || [];
  $('view').innerHTML = '';
  $('sviews').innerHTML = '';
  for (const v of views) {
    $('view').add(new Option(t('cam.view.' + v), v));
    const lb = document.createElement('label');
    lb.innerHTML = '<input type="checkbox" value="' + v + '"' + (v === 'cab' ? ' checked' : '') + '> ' + t('cam.view.' + v) + ' ';
    $('sviews').appendChild(lb);
  }
}
$('dgo').onclick = () => fetch('/api/drive?line=' + encodeURIComponent($('dline').value) + '&km=' + $('dkm').value + '&speed=' + $('dspeed').value);
$('dstop').onclick = () => fetch('/api/stop');
$('camgo').onclick = () => fetch('/api/camera?view=' + $('view').value);
$('shot').onclick = () => fetch('/api/shot');
$('sgo').onclick = () => {
  const views = [...$('sviews').querySelectorAll('input:checked')].map(i => i.value).join(',');
  fetch('/api/survey?line=' + encodeURIComponent($('sline').value) + '&from=' + $('sfrom').value + '&to=' + $('sto').value +
    '&every=' + $('severy').value + '&speed=' + $('sspeed').value + '&views=' + views);
};
$('pick').onchange = () => map.getContainer().classList.toggle('picking', $('pick').checked);
map.on('click', async e => {
  if (!$('pick').checked) return;
  const r = await (await fetch('/api/project?lat=' + e.latlng.lat + '&lon=' + e.latlng.lng)).json();
  if (!r.ok) return;
  $('dline').value = r.line; $('dkm').value = r.km.toFixed(3);
  $('pick').checked = false; map.getContainer().classList.remove('picking');
  if (window.targetMk) map.removeLayer(window.targetMk);
  window.targetMk = L.circleMarker(e.latlng, { radius: 8, color: '#0a0', weight: 3 }).addTo(map);
});
$('ctlload').onclick = async () => {
  const r = await (await fetch('/api/controls')).json();
  $('ctllist').textContent = r.error || (r.controls || []).map(c => c.name + '  ' + c.value.toFixed(2) + '  [' + c.min + '…' + c.max + ']').join('\n');
};
let lastPos = null, wasDriving = false;
function showDrive(d, job, pos) {
  lastPos = pos;
  // when the automation starts moving the train, the map follows it again
  if (d.active && !wasDriving) $('follow').checked = true;
  wasDriving = !!d.active;
  $('pos').textContent = pos ? t('drive.line') + ' ' + pos.line + ' · km ' + pos.km.toFixed(3) : '';
  let s = d.active || d.phase ? t('drive.phase.' + (d.phase || 'start')) : t('drive.idle');
  if (d.active) s += ' · km ' + d.km.toFixed(3) + ' · ' + t('drive.remaining') + ' ' + Math.round(d.remaining) + ' m';
  if (d.error) s += ' – ' + d.error;
  $('dstatus').textContent = s;
  $('dstatus').classList.toggle('err', !!d.error);
  $('jobcur').textContent = job ? (job.title || job.id) + ': ' + t('jobs.status.' + job.status) + ', ' + t('jobs.step') + ' ' + job.step + '/' + job.steps +
    ((job.log || []).length ? ' – ' + job.log[job.log.length - 1] : '') : '';
  $('sstatus').textContent = job ? $('jobcur').textContent + (d.active ? ' · ' + s : '') : (lastJobErr || '');
  $('sstatus').classList.toggle('err', !job && !!lastJobErr);
  const sig = job ? job.id + job.step + (job.shots || []).length : 'none';
  if (sig !== lastJobSig) { lastJobSig = sig; loadJobs(); }
}
let lastJobErr = '';
const shotLayer = L.layerGroup().addTo(map);
async function loadJobs() {
  const r = await (await fetch('/api/jobs')).json();
  const list = $('joblist');
  list.innerHTML = '';
  shotLayer.clearLayers();
  const last = (r.recent || [])[0];
  lastJobErr = last && last.error ? (last.title || last.id) + ': ' + last.error : '';
  for (const j of (r.recent || [])) {
    const el = document.createElement('div');
    el.className = 'job';
    el.innerHTML = '<b>' + esc(j.title || 'job') + '</b> ' + esc(j.id) + ' – ' + t('jobs.status.' + j.status) +
      (j.error ? '<br><span style="color:#c00">' + esc(j.error) + '</span>' : '') +
      '<div class="shots">' + (j.shots || []).map(s => '<a target="_blank" href="/jobs/' + encodeURIComponent(j.id) + '/' + encodeURIComponent(s.file) + '">' +
        esc(s.view || s.name) + (s.line ? ' ' + s.km.toFixed(2) : '') + '</a>').join('') + '</div>';
    list.appendChild(el);
    for (const s of (j.shots || [])) if (s.lat) L.circleMarker([s.lat, s.lon], { radius: 5, color: '#0a7', weight: 2 })
      .bindTooltip(esc(s.name)).on('click', () => window.open('/jobs/' + encodeURIComponent(j.id) + '/' + encodeURIComponent(s.file))).addTo(shotLayer);
  }
  if (!list.children.length) list.textContent = t('jobs.none');
}
// own photos (JPEG with GPS + direction) as view cones
const photoLayer = L.layerGroup();
photoLayer.on('add', async () => {
  photoLayer.clearLayers();
  const ps = await (await fetch('/api/photos')).json() || [];
  for (const p of ps) {
    const rot = p.direction !== null ? p.direction : 0;
    L.marker([p.lat, p.lon], { icon: L.divIcon({ className: '', html: '<div class="cam own" style="transform:rotate(' + rot + 'deg)"></div>', iconSize: [14, 16], iconAnchor: [7, 11] }) })
      .bindTooltip(esc(p.file) + (p.time ? '<br>' + esc(p.time) : '') + (p.direction !== null ? '<br>' + Math.round(p.direction) + '°' : ''))
      .on('click', () => window.open('/userphotos/' + encodeURIComponent(p.file))).addTo(photoLayer);
  }
});

$('updbtn').onclick = async () => {
  $('updbtn').disabled = true;
  await fetch('/api/update').catch(() => {});
  setTimeout(() => location.reload(), 4000);
};

// stops (platform markers of the route) as choices for the drive and survey targets
let stops = [];
async function loadStops() {
  if (!routeId) return;
  const r = await fetch('/routes/' + routeId + '/markers.geojson');
  if (!r.ok) return;
  const fc = await r.json();
  const proj = ll => fetch('/api/project?lat=' + ll[1] + '&lon=' + ll[0]).then(x => x.json());
  stops = [];
  for (const f of fc.features || []) {
    const c = f.geometry.type === 'Point' ? [f.geometry.coordinates] : f.geometry.coordinates;
    const [a, b] = await Promise.all([proj(c[0]), proj(c[c.length - 1])]);
    if (!a.ok || !b.ok || a.line !== b.line) continue;
    stops.push({ name: f.properties.name, line: a.line, a: Math.min(a.km, b.km), b: Math.max(a.km, b.km), off: Math.max(a.dist, b.dist) });
  }
  stops.sort((x, y) => x.line.localeCompare(y.line) || x.a - y.a);
  for (const sel of [$('dstopsel'), $('sfromsel'), $('stosel')]) {
    sel.innerHTML = '';
    sel.add(new Option(t('stops.choose'), ''));
    stops.forEach((st, i) => sel.add(new Option(st.name + ' – ' + st.line + ' km ' + ((st.a + st.b) / 2).toFixed(2) +
      (st.off > 15 ? ' (' + t('stops.side') + ')' : ''), i)));
  }
}
$('dstopsel').onchange = () => {
  const st = stops[$('dstopsel').value];
  if (!st) return;
  $('dline').value = st.line;
  // stop with the train front 10 m before the platform end in the direction of travel
  let km = (st.a + st.b) / 2;
  if (lastPos && lastPos.line === st.line) km = lastPos.km < km ? Math.max(km, st.b - 0.010) : Math.min(km, st.a + 0.010);
  $('dkm').value = km.toFixed(3);
};
for (const [id, field] of [['sfromsel', 'sfrom'], ['stosel', 'sto']]) $(id).onchange = () => {
  const st = stops[$(id).value];
  if (!st) return;
  if ($('sline').value !== st.line) { $('sline').value = st.line; $('sline').onchange(); }
  $(field).value = ((st.a + st.b) / 2).toFixed(2);
};

// view commands from jobs or /api/ui (documentation screenshots, guided checks)
function applyUI(c) {
  if (c.follow !== undefined) $('follow').checked = !!c.follow;
  if (c.view) map.setView([c.view[0], c.view[1]], c.view[2] || map.getZoom());
  if (c.base && BASES[c.base]) {
    for (const k in baseInst) if (map.hasLayer(baseInst[k])) map.removeLayer(baseInst[k]);
    getBase(c.base).addTo(map);
  }
  if (c.compare !== undefined) {
    if (c.ratio) ratio = c.ratio;
    $('compare').value = c.compare || '';
    setCompare(c.compare || '');
  }
  if (c.layers) for (const [k, on] of Object.entries(c.layers)) {
    let l = OVERLAYS[k] ? (overlayInst[k] || (overlayInst[k] = trackLoading(OVERLAYS[k]()))) :
      ({ reports: repLayer, trail: trail, shots: shotLayer, photos: photoLayer })[k] || (routeId ? routeLayer(k) : null);
    if (!l) continue;
    if (on && !map.hasLayer(l)) l.addTo(map);
    if (!on && map.hasLayer(l)) map.removeLayer(l);
  }
  if (c.open) document.querySelectorAll('details').forEach(d => {
    const key = d.querySelector('summary').dataset.i18n || '';
    d.open = c.open.some(o => key.startsWith(o));
  });
  if (c.stop) {
    const sel = $('dstopsel'), o = [...sel.options].find(o => o.text.startsWith(c.stop));
    if (o) { sel.value = o.value; sel.onchange(); }
  }
}
