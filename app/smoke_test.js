// Renders every page of the interface in Node with real data from the Go side
// (written by app_test.go), using a minimal stand-in for the DOM. Catches the
// JavaScript errors that would otherwise leave the window blank. Every page is drawn
// in English, Swedish and Arabic (right to left), and no text may be missing. Then
// the language picker: choosing, right to left, and the choice kept by the window.
// Usage: node smoke_test.js fixtures.json
'use strict';
const fs = require('fs');
const vm = require('vm');
const fixtures = fs.readFileSync(process.argv[2], 'utf8');
// A display rule in the stylesheet beats the hidden attribute unless this rule exists.
// Without it, closed dialogs cover the window (found in the browser preview).
if (!/\[hidden\]\s*\{\s*display:\s*none\s*!important/.test(fs.readFileSync(__dirname + '/frontend/style.css', 'utf8'))) {
  console.error('style.css must have [hidden] { display: none !important; }');
  process.exit(1);
}

const LANGS = ['en', 'sv', 'ar'];
const langFile = code => ({ ...JSON.parse(fs.readFileSync(`${__dirname}/../locale/lang/${code}.json`, 'utf8')), ...JSON.parse(fs.readFileSync(`${__dirname}/frontend/lang/${code}.json`, 'utf8')) });
// What App.SetLanguage answers: the language's texts over English's, as Go merges
// them, and what the picker offers (Go's choices, from the fixtures).
const CHOICES = JSON.parse(fixtures).Choices;
const language = (code, computer = code) => ({
  Code: code, Tag: code, Dir: ['ar', 'ur'].includes(code) ? 'rtl' : 'ltr',
  Hour12: code === 'en' || code === 'ar', FirstDay: { en: 0, ar: 6 }[code] ?? 1,
  Texts: { ...langFile('en'), ...langFile(code) }, System: computer, Choices: CHOICES,
});
const nameOf = code => CHOICES.find(c => c.Code === code).Name;
const index = fs.readFileSync(__dirname + '/frontend/index.html', 'utf8');
const visible = html => html.replace(/&[a-z#0-9]+;/g, '').replace(/<[^>]*>/g, '');

let failures = 0;
(async () => {
  for (const code of LANGS) await smoke(code);
  await picker();
  console.log(failures ? `${failures} failures` : `frontend smoke test: all pages render in ${LANGS.join(', ')}, the language picker works, 0 failures`);
  process.exit(failures ? 1 : 0);
})();

// A window: the interface's scripts in a fresh context, in the order index.html loads
// them and sharing one global scope as in a browser, with a minimal stand-in for the
// DOM. App is the Go side and stored the window's localStorage, which a window opened
// again gets back.
function boot(App, stored = {}) {
  const elements = {};
  function el(sel) {
    if (!elements[sel]) elements[sel] = { innerHTML: '', textContent: '', hidden: false, value: '', className: '', style: {}, dataset: {}, scrollTop: 0,
      classList: { toggle() {}, add() {}, remove() {}, contains: () => false },
      on: {}, addEventListener(name, fn) { this.on[name] = fn; }, setAttribute() {}, remove() {},
      querySelector: () => el('inner'), querySelectorAll: () => [], focus() {}, getBoundingClientRect: () => ({ left: 0, right: 0, bottom: 0 }) };
    return elements[sel];
  }
  const w = { el, listeners: {}, tick: null }; // tick is the last function given to setInterval
  const ctx = {
    window: { go: { main: { App } } }, console, Intl, URLSearchParams, setTimeout: (f) => 0, setInterval: f => { w.tick = f; return 1; }, clearInterval() {}, clearTimeout() {},
    navigator: { clipboard: { writeText: async () => {} } },
    localStorage: { getItem: k => (k in stored ? stored[k] : null), setItem: (k, v) => { stored[k] = String(v); } },
    document: { documentElement: { dataset: {}, classList: { toggle(c, on) { this[c] = on; } } }, querySelector: el, querySelectorAll: () => [], addEventListener(name, fn) { w.listeners[name] = fn; }, getElementById: el, createElement: () => el('created'), body: { appendChild() {}, classList: { toggle() {}, contains: c => c === 'os-darwin' } } },
  };
  ctx.window.document = ctx.document;
  vm.createContext(ctx);
  for (const [, src] of index.matchAll(/<script src="([^"]+)"><\/script>/g)) {
    vm.runInContext(fs.readFileSync(__dirname + '/frontend/' + src, 'utf8'), ctx, { filename: src });
  }
  vm.runInContext('globalThis.__S = S; globalThis.__refresh = refresh; globalThis.__start = start; globalThis.__missing = MISSING; globalThis.__hourText = hourText; globalThis.__tx = tx;', ctx);
  w.ctx = ctx;
  return w;
}

async function smoke(code) {
  const fx = JSON.parse(fixtures);
  const lang = language(code);
  const fail = msg => { failures++; console.log(`FAIL [${code}] ${msg}`); };
  // A key's text as the page shows it: escaped, the first part before anything filled in.
  const T = key => {
    const v = lang.Texts[key];
    const s = typeof v === 'object' ? v.other : v;
    return s.split('{')[0].replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;').replace(/'/g, '&#39;');
  };

  let state = JSON.parse(JSON.stringify(fx.State));
  const themes = []; // what SetTheme was told
  const App = {
    Language: async () => lang, SetLanguage: async () => lang,
    SetTheme: async (choice, dark) => { themes.push(choice + ' ' + dark); },
    State: async () => state, List: async id => (id === fx.DNSList.ID ? fx.DNSList : fx.List), Weeks: async () => fx.Weeks,
    NowMinute: async () => 2 * 1440 + 850, Why: async () => fx.Why, Text: async () => fx.Text, CheckText: async () => ({ Changed: false }),
    InstalledApps: async () => [{ Name: 'Steam', Path: '/x/CrossOver/Steam.app', Kind: 'path', Detail: 'Via sökväg (CrossOver)' }, { Name: 'Signal', TeamID: 'U68MSDN6DR', BundleID: 'org.whispersystems.signal-desktop', Kind: 'signingID', Detail: 'Team U68MSDN6DR' }],
    Hint: async () => ({ OK: true, Message: 'ok' }),
    AppIcon: async () => 'data:image/png;base64,iVBORw0KGgo=',
    ListWeek: async () => fx.ListWeek, SaveWeek: async () => ({ OK: true }),
    WeekPeriods: async () => [{ ID: '', Days: [1, 2, 3, 4, 5], Start: '22:00', End: '06:00' }],
    HomebrewApps: async () => [{ t: 'discord', n: 'Discord', d: 'Voice and text chat software', a: ['Discord.app'], r: 12 }, { t: 'signal', n: 'Signal', d: 'Messaging', a: ['Signal.app'], r: 20 }],
    CaskProgress: async () => '', AddCask: async () => ({ OK: true, Message: 'ok' }),
    OpenSantaSettings: async () => ({ OK: true }),
    PauseList: async () => ({ OK: true, Message: 'Pausad till kl 06:00.' }), ResumeList: async () => ({ OK: true, Message: 'Listan gäller igen.' }),
    InstallFirewall: async () => ({ OK: true, Message: 'The firewall is on.' }),
    InstallProfile: async () => ({ OK: true, Message: 'Profilen väntar i Systeminställningar under Integritet och säkerhet, Profiler.' }),
    Protections: async () => [{ Key: 'browser', Title: 'Säker DNS avstängd i webbläsarna', State: 'on', Detail: 'Chrome, Edge, Brave, Firefox' }],
  };
  const w = boot(App), { ctx, el, listeners } = w;
  await ctx.__start(); // asks Go for the language, as the app does
  const root = ctx.document.documentElement;
  if (root.lang !== code || root.dir !== lang.Dir) fail(`the page must say lang="${code}" dir="${lang.Dir}", not "${root.lang}" "${root.dir}"`);
  if (!!root.classList.h12 !== !!lang.Hour12) fail('the page must be marked h12 exactly when the clock has AM and PM, so the hour marks get room');
  // The theme: the system's when nothing is chosen (light here, Node has no system
  // preference), a choice from the View menu, and Go told about it for the window.
  if (root.dataset.theme !== 'light' || themes.at(-1) !== 'system false') fail('without a choice the theme follows the system, and Go is told');
  vm.runInContext("setTheme('dark')", ctx);
  if (root.dataset.theme !== 'dark' || themes.at(-1) !== 'dark true') fail('choosing Dark');
  vm.runInContext("setTheme('nonsense')", ctx);
  if (root.dataset.theme !== 'light' || ctx.__S.theme !== 'system') fail('an unknown theme means the same as the system');
  vm.runInContext('ACTIONS.toggletheme()', ctx);
  if (root.dataset.theme !== 'dark' || !el('#themebtn').innerHTML.includes('<svg')) fail('the button at the foot of the sidebar turns the theme dark');
  if (!el('#brand').innerHTML.endsWith('</svg>Extra Blocker')) fail('only the name at the top of the sidebar');
  // At the foot of the sidebar, the language in use by its two letters, with its own name in the tip.
  await ctx.__refresh();
  if (!el('#language').innerHTML.includes(`title="${lang.Texts['lang.label']}: ${nameOf(code)}" aria-label="${lang.Texts['lang.label']}: ${nameOf(code)}"><svg`) || !el('#language').innerHTML.includes(`<span>${code}</span></button>`)) fail('the language button at the foot of the sidebar');
  vm.runInContext("setTheme('system')", ctx);

  const pages = ['overview', 'sites', 'apps', 'schedule', 'dns', 'text'];
  for (const layout of ['lists', 'pages']) {
    ctx.__S.layout = layout;
    for (const unlocked of [false, true]) {
      state.Unlocked = unlocked;
      for (const p of pages) {
        ctx.__S.page = p;
        try {
          await ctx.__refresh();
          const head = el('#head').innerHTML, html = head + el('#page').innerHTML;
          if (html.includes('data-act="langmenu"') || !el('#language').innerHTML.includes('data-act="langmenu"')) fail('language belongs in the sidebar only');
          const want = { overview: T('why.title'), sites: T('sites.exceptions'), apps: T('btn.add'), schedule: T(unlocked ? 'sched.addTime' : 'week.title'), dns: T('dns.known'), text: T('page.text') }[p];
          if (!html.includes(want)) fail(`${p}: missing "${want}"`);
          // The header stays at the top: a list's tabs live there, never in the scrolling page.
          if (layout === 'lists' && ['sites', 'apps', 'schedule'].includes(p) && (!head.includes('utabs') || el('#page').innerHTML.includes('utabs'))) fail(`${p}: the tabs must be in the fixed header`);
          // Now carries its time on the line itself, so the hour marks stay whole.
          if (p === 'schedule' && (!html.includes('class="nowtag"') || !html.includes(`>${ctx.__hourText(15)}</span>`))) fail('schedule: the time of now belongs on its line');
          if (p === 'schedule' && unlocked !== html.includes('weekedit on')) fail('schedule: the week must be drawable exactly when unlocked');
          // Unlocked, every list page has the switch that pauses the list, in both layouts.
          // Locked, an active list has none, since pausing needs the padlock.
          if (['sites', 'apps', 'schedule'].includes(p) && unlocked !== head.includes('data-act="listswitch"')) fail(`${p}: the list's switch must show exactly when unlocked`);
          if (p === 'dns' && head.includes('data-act="howto"')) fail('dns: the explanation lives in the documentation, not in the app');
          if (p === 'sites' && !html.includes('data-scroll=')) fail('sites: the lists must scroll on their own');
          // Locked: only blocking can be added. The exception field is switched off.
          // The field searches either way, but an exception can only be added unlocked.
          if (p === 'sites' && !unlocked && !/data-act="addrule" data-exc="1"[^>]*disabled/.test(html)) fail('sites: adding an exception must be off while locked');
          if (p === 'sites' && unlocked && /data-act="addrule" data-exc="1"[^>]*disabled/.test(html)) fail('sites: adding an exception must work while unlocked');
          if (p === 'sites' && /data-act="addrule" data-exc="0"[^>]*disabled/.test(html)) fail('sites: adding a block is always allowed');
          if (p === 'sites' && /id="in-[be]"[^>]*disabled/.test(html)) fail('sites: searching must always work');
          if (p === 'schedule' && unlocked && !html.includes('data-act="daychip"')) fail('schedule: the list of times must be there when unlocked');
          if (/[;–—；]/.test(visible(html))) fail(`${p}: semicolon or dash in visible text`);
          if (/undefined|NaN|\[object Object\]/.test(html)) fail(`${p}: ${html.match(/.{40}(undefined|NaN|\[object Object\]).{20}/)}`);
          if (unlocked && p === 'sites' && !html.includes('data-act="rmrule"')) fail('unlocked sites have no delete buttons');
          if (!unlocked && p === 'sites' && html.includes('data-act="rmrule"')) fail('locked sites show delete buttons');
        } catch (e) { fail(`${p} (${layout}, unlocked=${unlocked}): ${e.stack}`); }
      }
    }
    const side = el('#sidebar').innerHTML;
    if (layout === 'lists' && !side.includes(T('side.lists'))) fail('lists layout has no Lists section');
    if (layout === 'pages' && !side.includes(T('page.sites'))) fail('pages layout has no Websites');
  }
  if (!el('#sidebar').innerHTML.includes(T('page.dns'))) fail('sidebar');
  // Every language but the two written by hand says it is machine translated.
  ctx.__S.page = 'overview';
  await ctx.__refresh();
  if (el('#page').innerHTML.includes('data-act="reportlang"') !== !!lang.Texts['lang.machine']) fail('the note that the language is machine translated');
  const mode = state.Mode;
  state.Mode = 'prov';
  await ctx.__refresh();
  const overview = el('#page').innerHTML;
  if (el('#statuscard').textContent !== T('card.dev') || overview.includes(T('card.dev'))) fail('development mode belongs in the sidebar only');
  if ((overview.match(/data-act="inspectday"/g) || []).length !== 7) fail('each day must be inspectable');
  vm.runInContext('ACTIONS.inspectday({ dataset: { day: "2" } })', ctx);
  if (el('#agenda').hidden) fail('day did not expand');
  vm.runInContext('ACTIONS.inspectday({ dataset: { day: "2" } })', ctx);
  if (!el('#agenda').hidden) fail('day did not close');
  state.Mode = mode;
  // Following one list: the highlight is drawn into the page, so the redraw every 20
  // seconds keeps it while the pointer stands still. Bars show a quick tip, not a title.
  const first = state.Lists[0].ID;
  vm.runInContext(`highlight(${JSON.stringify(first)})`, ctx);
  await ctx.__refresh();
  const lit = el('#page').innerHTML;
  if (!lit.includes(`listrow hl" data-highlight="${first}"`)) fail('the highlighted list must stay highlighted through a redraw');
  if (fx.Weeks.length > 1 && !lit.includes('lane dim')) fail('the other lists must stay faded through a redraw');
  if (/class="seg"[^>]* title=/.test(lit) || !lit.includes('data-tip=')) fail('bars carry their tip text, not a slow title');
  vm.runInContext('highlight(null)', ctx);
  if ((overview.match(/data-act="listshortcut"/g) || []).length !== state.Lists.length * 3) fail('missing list shortcuts');
  await vm.runInContext("ACTIONS.listshortcut({dataset:{page:'sites',id:S.state.Lists[0].ID}})", ctx);
  if (ctx.__S.page !== 'sites' || ctx.__S.list.ID !== state.Lists[0].ID) fail('website shortcut');
  let adds = 0;
  App.AddRule = async () => { adds++; return {OK:false}; };
  el('#modal').hidden = true;
  const input = el('#in-b');
  let focused = false;
  input.focus = () => { focused = true; };
  input.select = () => {};
  ctx.__S.page = 'overview';
  await ctx.shieldNavigate('add', first);
  if (!focused || ctx.__S.page !== 'sites' || ctx.__S.list.ID !== first || adds) fail('shield website shortcut');
  focused = false;
  await ctx.shieldNavigate('add', 'missing');
  if (focused || adds) fail('shield must not fall back to another list');
  input.id = 'in-b';
  input.value = 'new.example';
  const enter = {key:'Enter',target:input,preventDefault(){}};
  // Enter adds, as Block does. A second Enter while the first is saving, or a held
  // key, must not add again.
  listeners.keydown(enter);
  listeners.keydown(enter);
  listeners.keydown({...enter,repeat:true});
  if (adds !== 1) fail('Enter must add once, with duplicate protection');
  ctx.__S.page = 'overview';
  await ctx.__refresh();
  // The legend opens the corresponding schedule, including from the pages layout.
  if (!el('#page').innerHTML.includes('data-act="openschedule"')) fail('missing schedule shortcut');
  await vm.runInContext('ACTIONS.openschedule({ dataset: { id: S.state.Lists[0].ID } })', ctx);
  if (ctx.__S.page !== 'schedule' || ctx.__S.week.id !== state.Lists[0].ID) fail('schedule shortcut');

  // Cancelling a drag restores the draft as it was before the pointer moved.
  el('#weflag').remove = () => {};
  const recovered = vm.runInContext(`(() => {
    const w = S.week, before = w.cov.slice();
    drag = {week:w, base:before.slice(), selection:{d:1,s:30}};
    w.cov.fill(1);
    cancelDrag();
    return drag === null && w.sel.s === 30 && before.every((v,i) => w.cov[i] === v);
  })()`, ctx);
  if (!recovered) fail('cancelled drag changed the schedule');

  state.Unlocked = true;
  await ctx.__refresh();
  const draft = ctx.__S.week;
  const start = draft.periods[0].Start;
  const beforeDays = draft.periods[0].Days.join();
  const run = script => vm.runInContext(script, ctx);
  run("ACTIONS.daygroup({dataset:{i:0,group:'weekends'}})");
  if (draft.periods[0].Days.join() !== '0,6') fail('weekend preset');
  await run('ACTIONS.undoweek()');
  if (draft.periods[0].Days.join() !== beforeDays || draft.dirty) fail('undo preset');
  await ctx.__refresh();
  await run('ACTIONS.redoweek()');
  if (draft.periods[0].Days.join() !== '0,6') fail('redo after refresh');
  await run('ACTIONS.undoweek()');
  run('setAllDay(0,true); setAllDay(0,false)');
  if (draft.periods[0].Start !== start || draft.redo.length) fail('all day restoration or history branch');
  if (!run("scheduledTime(coverageOf([{Days:[6], Start:'22:00',End:'01:00'}, {Days:[0],Start:'00:00',End:'01:30'}])) === t('dur.h',{n:3})+' '+t('dur.min',{n:30})")) fail('weekly duration across Sunday');
  vm.runInContext("setTime(0,'start','')", ctx);
  if (!draft.invalid || !draft.dirty || draft.periods[0].Start !== '') fail('empty time treated as midnight');
  state.Unlocked = false;
  await ctx.__refresh();
  if (ctx.__S.week !== draft || el('#page').innerHTML.includes('weekedit on')) fail('locked draft');
  state.Unlocked = true;
  await ctx.__refresh();
  if (ctx.__S.week !== draft || !draft.invalid) fail('unlock lost the incomplete draft');
  await run('ACTIONS.undoweek()');
  if (draft.invalid || draft.periods[0].Start !== start) fail('undo invalid row after unlock');
  await run('ACTIONS.redoweek()');
  if (!draft.invalid) fail('redo invalid row');
  draft.periods[0].Start = start;
  vm.runInContext('periodsEdited(false); S.week.cov[0] ^= 1; schedState()', ctx);
  let resolveSave;
  App.SaveWeek = () => new Promise(resolve => { resolveSave = resolve; });
  const saving = vm.runInContext('ACTIONS.saveweek()', ctx);
  draft.cov[1] ^= 1;
  resolveSave({OK:true});
  await saving;
  if (ctx.__S.week !== draft || !draft.dirty || draft.orig[1] === draft.cov[1]) fail('lost edit during save');
  ctx.__S.week = null;

  // Refresh after unlocking preserves unsaved changes in the configuration editor.
  ctx.__S.page = 'text';
  state.Unlocked = false;
  await ctx.__refresh();
  const original = el('#text').value;
  el('#text').value += 'example.org';
  state.Unlocked = true;
  await ctx.__refresh();
  if (el('#text').value !== original + 'example.org') fail('unlock discarded the draft');
  let saves = 0;
  App.SaveText = async (value, base) => {
    if (base !== original || value !== original + 'example.org') fail('wrong editor snapshot');
    saves++;
    return {OK:false};
  };
  await vm.runInContext('Promise.all([saveText(), saveText()])', ctx);
  if (saves !== 1 || el('#text').readOnly || el('#text').value !== original + 'example.org') fail('failed save lost draft or sent twice');
  // Cancel a navigation attempt. The original document and draft must both survive.
  const confirm = vm.runInContext('confirmBox', ctx);
  let asked = false;
  ctx.rejectDiscard = async () => { asked = true; return false; };
  await vm.runInContext("confirmBox = rejectDiscard; ACTIONS.nav({dataset:{page:'overview'}})", ctx);
  if (!asked || ctx.__S.page !== 'text' || el('#text').value !== original + 'example.org') fail('leaving the draft without consent');
  asked = false;
  el('#modal').hidden = true;
  await ctx.shieldNavigate('add', 'missing');
  if (asked) fail('missing menu list must not prompt to discard');
  await ctx.shieldNavigate('add', first);
  if (!asked || ctx.__S.page !== 'text' || el('#text').value !== original + 'example.org') fail('shield discarded the draft');
  ctx.confirmBox = confirm;

  // A domain past the first batch is reachable both by browsing and searching.
  const sample = { ID:'large', BlockRules:Array.from({length:731}, (_,i) => ({Display:'site'+i+'.example', Text:'site'+i+'.example'})) };
  ctx.sample = sample;
  const results = () => vm.runInContext('ruleResults(sample, false)', ctx);
  if (!results().html.includes('data-act="morerules"')) fail('no way to browse the remaining rules');
  vm.runInContext("ruleLimits.set('b:large', 750)", ctx);
  if (!results().html.includes('site730.example')) fail('the last rule cannot be reached');
  ctx.__S.q['b:large'] = ' SITE730 ';
  if (!results().html.includes('<mark>site730</mark>') || !results().count.includes('731')) fail('search must trim and highlight the matching rule');
  ctx.__S.q['b:large'] = 'xn--bcher-kva';
  sample.BlockRules.push({Text:'xn--bcher-kva.example',Display:'bücher.example'});
  if (!results().html.includes('bücher.example')) fail('canonical domain search');

  el('#text').value = original;

  // A stale overview must not overwrite the next page when its week arrives late.
  const weeks = App.Weeks;
  let finish, started;
  const waiting = new Promise(resolve => { started = resolve; });
  App.Weeks = () => new Promise(resolve => { finish = resolve; started(); });
  ctx.__S.page = 'overview';
  const pending = ctx.__refresh();
  await waiting;
  ctx.__S.page = 'text';
  await ctx.__refresh();
  finish(fx.Weeks);
  await pending;
  if (!el('#page').innerHTML.includes('id="text"')) fail('stale page replaced the editor');
  App.Weeks = weeks;

  // From Homebrew: names and descriptions, an app already on the computer left out.
  ctx.__S.layout = 'lists'; ctx.__S.page = 'apps'; ctx.__S.src = 'brew';
  ctx.__S.apps = [{ Name: 'Signal', Kind: 'signingID', TeamID: 'U68MSDN6DR', BundleID: 'org.whispersystems.signal-desktop' }];
  ctx.__S.casks = await App.HomebrewApps();
  await ctx.__refresh();
  const brewHTML = el('#page').innerHTML;
  if (!brewHTML.includes(T('apps.brew')) || !brewHTML.includes('Discord') || !brewHTML.includes('data-act="addcask"')) fail('homebrew list');
  if (brewHTML.includes('>Signal<')) fail('homebrew must leave out apps already on the computer');
  ctx.__S.src = 'local';
  // Santa waiting for approval: the note says so and has the way to System Settings.
  Object.assign(state, { AppsNote: 'Santa väntar på ditt godkännande.', SantaWaiting: true });
  await ctx.__refresh();
  if (!el('#page').innerHTML.includes('data-act="santasettings"')) fail('santa waiting has no settings button');
  Object.assign(state, { AppsNote: 'Appblockering kräver Santa, som inte är installerat.', SantaWaiting: false });
  await ctx.__refresh();
  if (el('#page').innerHTML.includes('data-act="santasettings"') || !el('#page').innerHTML.includes('kräver Santa')) fail('santa missing shows the wrong note');
  if (/[;–—]/.test(visible(el('#page').innerHTML))) fail('semicolon or dash in visible text');
  // DNS protection: only a Mac's browser profile has Install. It opens a guide that
  // hands the profile over and then notices by itself when it is in.
  state.Checks = [
    { Key: 'browser', Title: 'Säker DNS avstängd i webbläsarna', State: 'off', Detail: 'inte installerad', Fix: 'profile' },
    { Key: 'firewall', Title: 'Brandvägg: bara Extra Blocker får fråga DNS', State: 'off', Detail: 'inte på än', Fix: '' }];
  ctx.__S.page = 'dns';
  await ctx.__refresh();
  if ((el('#page').innerHTML.match(/data-act="profileguide"/g) || []).length !== 1) fail('dns: exactly the browser profile must have Install');
  vm.runInContext('ACTIONS.profileguide()', ctx);
  const guide = el('#sheet').innerHTML;
  if (!guide.includes('data-act="installprofile"') || !guide.includes('<b>Extra Blocker: secure DNS off</b>') || !guide.includes(`<b>${T('btn.install')}</b>`)) fail('the profile guide');
  if (/[;–—]/.test(visible(guide))) fail('guide: semicolon or dash in visible text');
  await vm.runInContext('ACTIONS.installprofile()', ctx);
  if (!el('#guidestate').textContent.includes('Profilen väntar')) fail('the guide must say where the profile waits');
  if (w.tick) await w.tick();
  if (el('#guidestate').textContent !== ctx.__tx('guide.done')) fail('the guide must notice the profile by itself');
  // A paused list: grey status, the pause mark in the sidebar and the switch off.
  ctx.__S.layout = 'lists'; ctx.__S.page = 'sites';
  state.Lists = state.Lists.map((l, i) => i === 0 ? { ...l, Paused: true, Active: false, Status: 'Pausad till kl 06:00' } : l);
  fx.List.Paused = true; fx.List.Status = 'Pausad till kl 06:00';
  await ctx.__refresh();
  if (!el('#sidebar').innerHTML.includes('class="paused"') || !el('#head').innerHTML.includes('status paused') || el('#head').innerHTML.includes('switch on')) fail('a paused list must look paused');
  // Unlocked, a simulated time says that blocking follows the real clock.
  Object.assign(state, { Mode: 'tjänst', Sim: 'tue-01:20', SimLabel: 'Tue 01:20', Sims: [{ ID: 'now', Label: 'Now' }, { ID: 'tue-01:20', Label: 'Tue 01:20' }] });
  await ctx.__refresh();
  if (el('#simrow').hidden || !el('#simbtn').innerHTML.includes('Tue 01:20') || el('#simbtn').title !== ctx.__tx('sim.note', { time: 'Tue 01:20' })) fail('simulated time while unlocked');
  if (typeof vm.runInContext('ACTIONS.simmenu', ctx) !== 'function') fail('Simulate opens the day and time picker');
  // Locked there is no Simulate.
  Object.assign(state, { Unlocked: false, Sim: 'now' });
  ctx.__S.page = 'overview';
  await ctx.__refresh();
  if (!el('#simrow').hidden) fail('Simulate must wait for the padlock');
  // Without the service the app shows only the line that installs it, and no practice
  // mode, whichever page the window showed last.
  state = { NeedsSetup: true, Sims: [] };
  ctx.__S.page = 'dns';
  await ctx.__refresh();
  const setup = el('#page').innerHTML;
  if (setup.includes('data-act="langmenu"') || !el('#language').innerHTML.includes('data-act="langmenu"')) fail('language belongs in the sidebar only');
  if (!setup.includes('install.sh | sh') || !setup.includes('data-act="copyinstall"') || /CreateDemo|data-act="setup"/.test(setup)) fail('the page without the service');
  // Every key the pages asked for is in the language files.
  if (ctx.__missing.length) fail(`texts missing: ${[...new Set(ctx.__missing)].join(', ')}`);
}

// The language picker: the computer's language first, then the 15 by their own names.
// A choice changes every text at once, right to left too, and the window keeps it: a
// window opened again asks Go for it before it draws anything.
async function picker() {
  const fx = JSON.parse(fixtures);
  const fail = msg => { failures++; console.log(`FAIL [picker] ${msg}`); };
  const computer = 'sv', stored = {}, asked = [];
  const App = {
    // As Go answers: '' is the computer's language, and a tag it does not know is English.
    SetLanguage: async tag => { asked.push(tag); return language(tag === '' ? computer : CHOICES.some(c => c.Code === tag) ? tag : 'en', computer); },
    SetTheme: async () => {}, State: async () => fx.State, List: async () => fx.List, Weeks: async () => fx.Weeks,
    NowMinute: async () => 2 * 1440 + 850, Why: async () => fx.Why, Text: async () => fx.Text, CheckText: async () => ({ Changed: false }),
  };
  const say = (code, key) => language(code).Texts[key];
  const settle = () => new Promise(resolve => setTimeout(resolve, 20)); // what the window started
  let w;
  // A window starts by itself once its scripts are in, as the app does.
  const open = async () => {
    if (w && w.ctx.__missing.length) fail(`texts missing: ${[...new Set(w.ctx.__missing)].join(', ')}`);
    w = boot(App, stored);
    await settle();
  };
  const root = () => w.ctx.document.documentElement;
  const run = script => vm.runInContext(script, w.ctx);
  const openMenu = () => { run('ACTIONS.langmenu($("#langbtn"))'); return w.el('created').innerHTML; };
  // A click in the menu, and what it starts.
  const choose = async code => {
    openMenu();
    w.el('created').on.click({ stopPropagation() {}, target: { closest: () => ({ dataset: { lang: code } }) } });
    await settle();
  };

  await open();
  if (asked.join() !== '' || root().lang !== computer || run('S.language') !== '') fail(`at first the computer's language: asked ${JSON.stringify(asked)}, lang=${root().lang}`);
  // The menu: the computer's language first and ticked, saying which it is, then the
  // 15 in Go's order, each by its own name.
  const menu = openMenu();
  const order = [...menu.matchAll(/data-lang="(\w*)"/g)].map(m => m[1]);
  if (order.join() !== ['', ...CHOICES.map(c => c.Code)].join()) fail(`the menu's order: ${order.join()}`);
  if (!/aria-checked="true" class="on" data-lang=""/.test(menu) || (menu.match(/aria-checked="true"/g) || []).length !== 1) fail('the computer\'s language must be the one ticked');
  if (!menu.includes(say(computer, 'lang.system')) || !menu.includes(`<small><span lang="${computer}" dir="auto">${nameOf(computer)}</span></small>`)) fail('the computer\'s language must say which it is');
  for (const c of CHOICES) if (!menu.includes(`<span lang="${c.Code}" dir="auto">${c.Name}</span>`)) fail(`${c.Code} by its own name`);

  // Arabic: Go and the window are told, every text changes and the page turns right to left.
  run("S.apps = [{ Name: 'Steam', Detail: 'Via sökväg (CrossOver)' }]");
  await choose('ar');
  if (asked.at(-1) !== 'ar' || stored.language !== 'ar' || run('S.language') !== 'ar') fail(`choosing Arabic: asked ${asked.at(-1)}, kept ${stored.language}`);
  if (root().lang !== 'ar' || root().dir !== 'rtl') fail(`Arabic must turn the page right to left: lang=${root().lang} dir=${root().dir}`);
  if (!w.el('#head').innerHTML.includes(say('ar', 'page.overview')) || !w.el('#sidebar').innerHTML.includes(say('ar', 'page.dns'))) fail('every text must change at once');
  if (!w.el('#language').innerHTML.includes(`title="${say('ar', 'lang.label')}: ${nameOf('ar')}" aria-label="${say('ar', 'lang.label')}: ${nameOf('ar')}"><svg`) || !w.el('#language').innerHTML.includes('<span>ar</span></button>') || !w.el('#themebtn').title.startsWith(say('ar', 'menu.theme'))) fail('the language and theme buttons must change too');
  if (run('S.apps') !== null) fail('what Go wrote in the language before must be asked for again');
  if (!/aria-checked="true" class="on" data-lang="ar"/.test(openMenu())) fail('Arabic must be ticked now');

  // A window opened again asks Go for Arabic before it draws anything.
  let n = asked.length;
  await open();
  if (asked.slice(n).join() !== 'ar' || root().dir !== 'rtl' || !w.el('#head').innerHTML.includes(say('ar', 'page.overview'))) fail(`the choice must survive a restart: asked ${asked.slice(n).join()}`);

  // An edited configuration file keeps what is typed while the page around it changes.
  run("S.page = 'text'");
  await w.ctx.__refresh();
  w.el('#text').value += 'example.org';
  const draft = w.el('#text').value;
  await choose('de');
  if (w.el('#text').value !== draft || !w.el('#head').innerHTML.includes(say('de', 'page.text'))) fail('the configuration file must keep its edit while its page changes language');
  w.el('#text').value = run('S.textOriginal');
  run("S.page = 'overview'");

  // Back to the computer's language, which the window keeps as no choice.
  await choose('');
  if (asked.at(-1) !== '' || stored.language !== '' || root().lang !== computer || root().dir !== 'ltr') fail(`back to the computer's language: kept ${JSON.stringify(stored.language)}, lang=${root().lang}`);

  // A kept value that is none of the languages means the computer's.
  stored.language = 'xx';
  n = asked.length;
  await open();
  if (asked.slice(n).join() !== 'xx,' || run('S.language') !== '' || stored.language !== '' || root().lang !== computer) fail(`an unknown language: asked ${JSON.stringify(asked.slice(n))}, kept ${JSON.stringify(stored.language)}`);
  if (w.ctx.__missing.length) fail(`texts missing: ${[...new Set(w.ctx.__missing)].join(', ')}`);
}
