'use strict';
// Apps: the apps in a list (In the list), and where to add them from (Add): the apps
// on this computer, or Homebrew's.

const MAX_CASKS = 150; // Homebrew rows drawn at once, searching finds the rest

// The same key as AppRule.Key in Go, to leave out the apps already in the list.
function appKey(c) {
  switch (c.Kind) {
    case 'signingID': return `signing:${c.TeamID || '?'}:${c.BundleID || '?'}`;
    case 'teamID': return `team:${c.TeamID || '?'}`;
    case 'path': return `path:${c.Path || c.Name}`;
    case 'platform': return `platform:${c.BundleID || '?'}`;
    default: return `unsigned:${c.Path || c.BundleID || c.Name}`;
  }
}

const fromBrew = () => S.src === 'brew' && isMac();

function appsColumns(l) {
  return `<div class="cols">${appsInList(l)}${appsToAdd(l)}</div>`;
}

function appsInList(l) {
  const st = S.state;
  const note = st.AppsNote ? `<div class="notice">${esc(st.AppsNote)}${st.SantaWaiting ? `<div><button class="btn small" data-act="santasettings">${t('btn.openSettings')}</button></div>` : ''}</div>` : '';
  const rows = l.AppItems.map(a => `<div class="row tall">${appIcon(a.Name, a.Icon)}
      <div class="grow">${esc(a.Name)}${a.Robust ? '' : `<div class="meta" style="color:var(--orange)">${esc(a.Detail)}</div>`}</div>
      ${st.Unlocked ? `<button class="iconbtn" data-act="rmapp" data-key="${esc(a.Key)}" title="${t('apps.unblock')}">${I.trash}</button>` : ''}</div>`).join('');
  return `<div class="col"><div class="colhead"><h2>${t('apps.inList')} <span class="muted">· ${num(l.AppItems.length)}</span></h2></div><div class="muted small intro colintro">${t('apps.inListIntro')}</div>${note}
    <div class="rows" data-scroll="apps-in:${esc(l.ID)}">${rows || emptyRow(t('apps.noneYet'))}</div></div>`;
}

function appsToAdd(l) {
  const brew = fromBrew();
  const seg = isMac() ? `<div class="srcswitch"><button data-act="src" data-src="local" class="${brew ? '' : 'on'}">${t('apps.local')}</button><button data-act="src" data-src="brew" class="${brew ? 'on' : ''}">${t('apps.brew')}</button></div>` : '';
  return `<div class="col"><div class="colhead"><h2>${t('btn.add')}</h2>${seg}</div>
    <div class="muted small intro colintro">${t(brew ? 'apps.brewIntro' : 'apps.localIntro')}</div>
    <input class="field search" data-search="${brew ? 'brew' : 'apps'}" placeholder="${t(brew ? 'apps.brewSearch' : 'apps.search')}" value="${esc(S.q[brew ? 'brew' : 'apps'] || '')}">
    <div class="rows" id="cands" data-scroll="apps-cands-${brew ? 'brew' : 'local'}">${brew ? brewRows(l) : candidateRows(l)}</div></div>`;
}

// The apps on this computer that are not in the list yet.
function candidateRows(l) {
  if (!S.apps) return emptyRow(t('apps.loading'));
  const taken = new Set((l.AppItems || []).map(a => a.Key));
  const q = (S.q.apps || '').toLowerCase();
  const list = S.apps.map((c, i) => [c, i]).filter(([c]) => !taken.has(appKey(c)) && (!q || c.Name.toLowerCase().includes(q)));
  if (!list.length) return emptyRow(t(S.apps.length ? 'apps.noMore' : 'apps.noneFound'));
  return list.map(([c, i]) => `<div class="row tall">${appIcon(c.Name, c.Path)}
    <div class="grow">${esc(c.Name)}${c.Kind === 'signingID' || c.Kind === 'teamID' ? '' : `<div class="meta">${esc(c.Detail)}</div>`}</div>
    <button class="iconbtn add" data-act="addapp" data-i="${i}" title="${t('btn.block')}">${I.plus}</button></div>`).join('');
}

// Homebrew's apps: names and descriptions only. Nothing is downloaded until one is
// added, so the list has no icons. Apps already on the computer are left out.
function brewRows(l) {
  if (S.brewError) return emptyRow(esc(S.brewError));
  if (!S.casks) return emptyRow(t('apps.brewLoading'));
  const installed = new Set((S.apps || []).map(c => c.Name.toLowerCase() + '.app'));
  const taken = new Set((l.AppItems || []).map(a => a.Cask).filter(Boolean));
  const q = (S.q.brew || '').toLowerCase().trim();
  const hits = S.casks.filter(c => !taken.has(c.t) && !(c.a || []).some(a => installed.has(a.toLowerCase()))
    && (!q || c.n.toLowerCase().includes(q) || c.t.includes(q)));
  if (!hits.length) return emptyRow(t(q ? 'rows.noMatch' : 'apps.none'));
  return hits.slice(0, MAX_CASKS).map(c => {
    const busy = S.adding[c.t];
    return `<div class="row tall"><div class="grow">${esc(c.n)}<div class="meta">${esc(c.d || c.t)}</div></div>
      ${busy ? `<span class="busy" data-busy="${esc(c.t)}">${esc(busy)}</span>` : `<button class="iconbtn add" data-act="addcask" data-t="${esc(c.t)}" title="${t('btn.block')}">${I.plus}</button>`}</div>`;
  }).join('') + (hits.length > MAX_CASKS ? moreRow(hits.length - MAX_CASKS) : '');
}

// Draws the apps to add from again, from the source that is chosen.
function redrawCandidates() {
  const c = $('#cands');
  if (!c || !S.list) return;
  c.innerHTML = fromBrew() ? brewRows(S.list) : candidateRows(S.list);
  loadIcons();
}

async function loadApps() {
  if (S.apps) return;
  S.apps = await api().InstalledApps();
  redrawCandidates();
}

async function loadCasks() {
  if (S.casks || S.brewError) return;
  try { S.casks = await api().HomebrewApps(); } catch (e) { S.brewError = String(e && e.message || e); }
  redrawCandidates();
}

// Adding a Homebrew app downloads it, so the row shows how far it has come.
async function addCask(token) {
  S.adding[token] = tx('apps.downloading');
  redrawCandidates();
  const poll = setInterval(async () => {
    const p = await api().CaskProgress(token);
    const el = document.querySelector(`[data-busy="${token}"]`);
    if (p && S.adding[token]) { S.adding[token] = p; if (el) el.textContent = p; }
  }, 500);
  try { const r = await api().AddCask(S.list.ID, token); toast(r.Message); } catch (e) { toast(String(e)); }
  clearInterval(poll);
  delete S.adding[token];
  await refresh();
}

// App icons: a letter in the app's colour at once, the real icon when it has loaded.
const iconCache = new Map();
function appIcon(name, ref) {
  const url = ref && iconCache.get(ref);
  if (url) return `<span class="icon img"><img src="${url}" alt=""></span>`;
  return `<span class="icon" ${ref && !iconCache.has(ref) ? `data-icon="${esc(ref)}"` : ''} style="background:${tint(name)}">${esc((name || '?')[0])}</span>`;
}

function tint(name) {
  const p = ['#c75c33', '#3373cc', '#734db3', '#268c73', '#b38c26', '#40404d'];
  let h = 0;
  for (const ch of name) h = (h * 31 + ch.codePointAt(0)) & 0xffff;
  return p[h % p.length];
}

// Icons load one at a time, so a long list never floods Go.
let iconQueue = Promise.resolve();
function loadIcons() {
  const els = [...document.querySelectorAll('[data-icon]')];
  if (!els.length || !api().AppIcon) return;
  els.forEach(el => {
    const ref = el.dataset.icon;
    el.removeAttribute('data-icon');
    iconQueue = iconQueue.then(async () => {
      if (!iconCache.has(ref)) iconCache.set(ref, await api().AppIcon(ref));
      const url = iconCache.get(ref);
      if (url && el.isConnected) { el.classList.add('img'); el.style.background = ''; el.innerHTML = `<img src="${url}" alt="">`; }
    }).catch(() => {});
  });
}

Object.assign(ACTIONS, {
  addapp: b => act(api().AddApp(S.list.ID, S.apps[Number(b.dataset.i)])),
  rmapp: b => act(api().RemoveApp(S.list.ID, b.dataset.key)),
  src: b => { S.src = b.dataset.src; return refresh(); }, // drawing the page loads Homebrew's list
  addcask: b => addCask(b.dataset.t),
  santasettings: async () => { const r = await api().OpenSantaSettings(); if (!r.OK) toast(r.Message); },
});
