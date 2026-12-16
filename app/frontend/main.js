'use strict';
// The events, and the start. A button says what it does with data-act, and ACTIONS
// (filled in by each page's script) does it.

document.addEventListener('click', e => {
  const b = e.target.closest('[data-act]');
  const menus = [...document.querySelectorAll('.menu')];
  menus.forEach(m => m.remove()); // any click closes a menu
  if (b && menus.some(m => m.anchor === b)) return; // and a click on its button only that
  const action = b && ACTIONS[b.dataset.act];
  if (action) return action(b);
});

$('#lock').addEventListener('click', async () => {
  if (S.state.Unlocked) return act(api().Lock());
  if (S.state.DevAdmin && !await adminBox(tx('padlock.prompt', { n: 15 }))) return;
  act(api().Unlock());
});


document.addEventListener('input', e => {
  const t = e.target;
  if (t.id === 'why') { S.why = t.value; whyLookup(true); }
  if (t.id === 'text') { syncResetText(); checkText(); }
  if (t.id === 'in-b' || t.id === 'in-e') ruleHint(t);
  if (t.dataset && t.dataset.search) searchTyped(t);
});

// A search field: S.q keeps what is typed, and only its rows are drawn again.
function searchTyped(t) {
  S.q[t.dataset.search] = t.value;
  if (t.dataset.search === 'apps' || t.dataset.search === 'brew') return redrawCandidates();
  updateRules(t.dataset.search.startsWith('e:'));
}

// The list of times in Schedule.
document.addEventListener('change', e => {
  const t = e.target;
  if (!t.dataset || !S.week) return;
  if (t.dataset.allday !== undefined) setAllDay(+t.dataset.allday, t.checked);
  else if (t.dataset.time) setTime(+t.dataset.i, t.dataset.time, t.value);
});

document.addEventListener('keydown', e => {
  if (e.isComposing) return;
  if (e.key === 'Escape' && drag) { cancelDrag(); return; }
  // Escape closes a menu, and its button has the focus again.
  const menus = e.key === 'Escape' ? [...document.querySelectorAll('.menu')] : [];
  if (menus.length) {
    menus.forEach(m => { m.remove(); if (m.anchor) m.anchor.focus(); });
    return;
  }
  if (!$('#modal').hidden) {
    if (e.key === 'Escape') {
      e.preventDefault();
      const cancel = $('#sheet #no');
      if (cancel) cancel.click();
      else closeModal();
    }
    return;
  }
  if ((e.metaKey || e.ctrlKey) && S.page === 'schedule' && S.state.Unlocked && S.week && !drag) {
    const key = e.key.toLowerCase();
    if (key === 's') { e.preventDefault(); return ACTIONS.saveweek(); }
    if (!typing() && (key === 'z' || key === 'y')) {
      e.preventDefault();
      return stepWeek(e.shiftKey || key === 'y' ? 'redo' : 'undo');
    }
  }
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'f') {
    const field = $('#why') || (e.shiftKey && $('#in-e')) || $('#in-b');
    if (field) { e.preventDefault(); field.focus(); field.select(); }
  }
  if ((e.key === 'Delete' || e.key === 'Backspace') && S.page === 'schedule' && S.state.Unlocked && S.week && S.week.sel && !typing()) { e.preventDefault(); removeBlock(S.week.sel.d, S.week.sel.s); return; }
  // Enter adds what was typed, like Block or Add. Adding stays easy, removing is what
  // needs the padlock. A held key adds once.
  if (e.key === 'Enter' && (e.target.id === 'in-b' || e.target.id === 'in-e')) {
    e.preventDefault();
    if (!e.repeat) addRule(e.target.id === 'in-e');
  }
  if (e.key === 's' && (e.metaKey || e.ctrlKey) && S.page === 'text') { e.preventDefault(); saveText(); }
});

// Drawing in the week (schedule.js).
document.addEventListener('pointerdown', weekPointerDown);
document.addEventListener('pointermove', e => { if (drag) dragTo(e); });
document.addEventListener('pointerup', () => { if (drag) endDrag(); });
document.addEventListener('pointercancel', () => { if (drag) cancelDrag(); });

// A status menu can be opened while the window is hidden or editing a draft.
async function shieldNavigate(action, id) {
  if (!$('#modal').hidden || drag || !S.state) return;
  if (action === 'new') return ACTIONS.newlist();
  if (action !== 'list' && action !== 'add') return;
  // Validate before asking to discard a draft. Use the same snapshot to render
  // so a removed list cannot silently fall back to the first list.
  const before = revision;
  const state = await api().State();
  if (before !== revision || !$('#modal').hidden || drag) return;
  if (!(state.Lists || []).some(l => l.ID === id)) return toast(tx('msg.noList'));
  if (!await leaveEditor()) return;
  const request = ++revision;
  S.state = state;
  S.listID = id;
  S.page = 'sites';
  renderChrome();
  await renderPage(request);
  if (request !== revision) return;
  if (S.list?.ID !== id) return toast(tx('msg.noList'));
  if (action === 'add') {
    const field = $('#in-b');
    field?.focus();
    field?.select();
  }
}

// Start once the Go side is ready, in the language chosen with the picker, which the
// window keeps, or the computer's. In the preview, ?lang=sv (or ar, zh and so on)
// shows another without keeping it.
async function start() {
  if (!window.go || !window.go.main) { setTimeout(start, 30); return; }
  const asked = typeof location !== 'undefined' && new URLSearchParams(location.search).get('lang');
  useLanguage(await api().SetLanguage(asked || S.language));
  if (S.language && !L.Choices.some(c => c.Code === S.language)) {
    S.language = ''; // none of the languages, so the computer's
    try { localStorage.setItem('language', ''); } catch { /* storage may be unavailable */ }
    if (!asked) useLanguage(await api().SetLanguage(''));
  }
  $('#brand').innerHTML = `${LOGO}Extra Blocker`;
  if (window.runtime) {
    if (window.runtime.Environment) window.runtime.Environment().then(env => document.body.classList.add('os-' + env.platform)).catch(() => {});
    if (window.runtime.EventsOn) {
      window.runtime.EventsOn('shield', shieldNavigate);
      window.runtime.EventsOn('layout', setLayout);
      window.runtime.EventsOn('theme', setTheme);
    }
  }
  applyTheme(); // tells Go the choice, for the View menu and the window
  refresh();
  // Refresh lock status even while a configuration draft is open.
  // renderPage preserves the editor, including the selection and scroll position.
  setInterval(() => {
    if (!drag && $('#modal').hidden && (!typing() || textEdited())) refresh();
  }, 20000);
}
start();
