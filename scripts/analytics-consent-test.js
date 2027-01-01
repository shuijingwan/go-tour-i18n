const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const test = require('node:test');
const vm = require('node:vm');

const gaID = 'G-TEST123';
const template = fs.readFileSync(path.join(__dirname, 'analytics-consent.html'), 'utf8');
const gaURL = 'https://www.googletagmanager.com/gtag/js?id=' + gaID;

function fixture({ga = gaID, online = true, synchronous = false, clock} = {}) {
  const requests = [], scripts = [], timers = [];
  const button = {hidden: true};
  const handlers = {};
  const document = {
    createElement: () => ({remove() { this.removed = true; }}),
    head: {appendChild: script => { scripts.push(script); requests.push(script.src); }},
    querySelector: () => button,
    addEventListener(type, fn) { handlers[type] = fn; }
  };
  const window = {
    setTimeout: clock || (fn => timers.push(fn)),
    addEventListener(type, fn) { handlers[type] = fn; },
    removeEventListener(type, fn) { if (handlers[type] === fn) delete handlers[type]; }
  };
  let listener, calls = 0;
  function ready(entry = window.googlefc.callbackQueue[0]) {
    window.__tcfapi = (command, version, callback) => {
      assert.equal(command, 'addEventListener');
      assert.equal(version, 2);
      calls++;
      listener = callback;
    };
    entry.CONSENT_API_READY();
  }
  function signal(overrides = {}, success = true) {
    listener({cmpStatus: 'loaded', gdprApplies: true, ...overrides}, success);
  }
  if (synchronous) {
    window.googlefc = {callbackQueue: {push(entry) { ready(entry); signal(); }}};
  }
  const navigator = {onLine: online};
  const script = template.match(/<script>([\s\S]*?)<\/script>/)[1].replace('REPLACE_GA4_ID', ga);
  vm.runInNewContext(script, {window, document, Event, navigator});
  return {window, requests, scripts, timers, navigator, calls: () => calls, ready, signal, button, handlers};
}

test('Only the Google tag loads across choices and persisted pageshow', () => {
  assert.doesNotMatch(template, /baidu|hm\.(js|gif)|_hmt|_setAutoTracking|_trackPage|PublisherTC|localStorage|BroadcastChannel|page_view/i);
  const f = fixture();
  f.ready();
  for (const analytics_storage of ['denied', 'granted', 'denied', 'granted']) {
    f.window.gtag('consent', 'update', {analytics_storage});
    f.signal({eventStatus: 'useractioncomplete'});
    f.handlers.pageshow({persisted: true});
  }
  assert.equal(f.calls(), 1);
  assert.deepEqual(f.requests, [gaURL]);
  assert.equal(f.scripts[0].async, true);
  assert.deepEqual(Array.from(f.window.dataLayer, args => args[1]).slice(2),
    [gaID, 'update', 'update', 'update', 'update']);
});

test('Google regional defaults precede config, even without a CMP response', () => {
  const {window, requests} = fixture();
  assert.deepEqual(requests, [gaURL]);
  const commands = Array.from(window.dataLayer, args => Array.from(args));
  assert.deepEqual(commands.map(args => args[0]), ['consent', 'js', 'config']);
  assert.equal(commands[0][1], 'default');
  const defaults = commands[0][2];
  assert.equal(defaults.region.slice().sort().join(' '),
    'AT BE BG CH CY CZ DE DK EE ES FI FR GB GR HR HU IE IS IT LI LT LU LV MT NL NO PL PT RO SE SI SK');
  for (const key of ['ad_storage', 'ad_user_data', 'ad_personalization', 'analytics_storage']) {
    assert.equal(defaults[key], 'denied');
  }
  assert.equal(commands[2][1], gaID);
  assert.equal(commands[2][2].allow_google_signals, false);
  assert.equal(commands[2][2].allow_ad_personalization_signals, false);
  assert.equal(window['ga-disable-' + gaID], undefined);
  assert.equal(window._hmt, undefined);
});

test('Only applicable messages with a revocation API expose the trusted click handler', () => {
  for (const synchronous of [true, false]) {
    const f = fixture({synchronous});
    if (!synchronous) f.ready();
    assert.equal(f.button.hidden, true);
    let calls = 0;
    f.window.googlefc.showRevocationMessage = () => { calls++; };
    if (synchronous) f.handlers.DOMContentLoaded();
    else {
      f.signal({}, false);
      f.signal({cmpStatus: 'loading'});
      f.signal({gdprApplies: false});
      assert.equal(f.button.hidden, true);
      f.signal();
    }
    assert.equal(f.button.hidden, false);
    f.button.onclick();
    f.button.onclick(new Event('click'));
    f.button.onclick({isTrusted: true, type: 'click', currentTarget: f.button});
    assert.equal(calls, 0);
    f.signal({gdprApplies: false});
    assert.equal(f.button.hidden, true);
    assert.equal(f.button.onclick, null);
    assert.deepEqual(f.requests, [gaURL]);
  }
});

test('The revocation method can arrive after the only loaded TCF callback', async () => {
  const f = fixture({clock: setTimeout});
  f.handlers.DOMContentLoaded();
  f.ready();
  f.signal();
  assert.equal(f.button.hidden, true);
  setTimeout(() => { f.window.googlefc.showRevocationMessage = () => {}; }, 50);
  await new Promise(resolve => setTimeout(resolve, 2200));
  const beforeRestore = !f.button.hidden && typeof f.button.onclick === 'function';
  f.ready();
  f.handlers.pageshow({persisted: true});
  assert.equal(f.button.hidden, false);
  assert.equal(typeof f.button.onclick, 'function');
  assert.equal(beforeRestore, true);
  assert.equal(f.calls(), 1);
  assert.deepEqual(f.requests, [gaURL]);
});

test('Late TCF and late revocation readiness have bounded, independent lifetimes', () => {
  const f = fixture();
  f.window.googlefc.callbackQueue[0].CONSENT_API_READY();
  for (const fn of f.timers.splice(0)) fn();
  f.ready();
  f.signal({cmpStatus: 'loading'});
  f.signal({}, false);
  assert.equal(f.button.hidden, true);
  f.signal();
  f.signal();
  assert.equal(f.timers.length, 4);
  for (const fn of f.timers.splice(0)) fn();
  for (const refresh of [f.ready, () => f.handlers.pageshow({persisted: true})]) {
    f.window.googlefc.showRevocationMessage = () => {};
    refresh();
    assert.equal(f.button.hidden, false);
    delete f.window.googlefc.showRevocationMessage;
    refresh();
    assert.equal(f.button.hidden, true);
    assert.equal(f.button.onclick, null);
  }
  f.signal({gdprApplies: false});
  f.window.googlefc.showRevocationMessage = () => {};
  f.handlers.pageshow({persisted: true});
  assert.equal(f.button.hidden, true);
  assert.equal(f.timers.length, 0);
  assert.equal(f.calls(), 1);
});

test('Missing API after ready has bounded retries and at most one subscription', () => {
  const f = fixture();
  const notify = f.window.googlefc.callbackQueue[0].CONSENT_API_READY;
  notify(); notify();
  assert.equal(f.timers.length, 4);
  f.timers.shift()();
  f.ready();
  for (const fn of f.timers) fn();
  notify();
  assert.equal(f.calls(), 1);
  const g = fixture();
  let calls = 0;
  g.window.__tcfapi = () => {calls++; throw Error('registration unknown');};
  for (let i = 0; i < 2; i++) g.window.googlefc.callbackQueue[0].CONSENT_API_READY();
  assert.equal(calls, 1);
  assert.deepEqual(g.requests, [gaURL]);
});

test('Only a failed offline fetch retries once, even when the network returns first', () => {
  for (const initial of [true, false]) {
    const f = fixture({online: initial});
    if (initial) {
      f.navigator.onLine = false;
      f.handlers.offline();
      f.navigator.onLine = true;
    }
    f.scripts[0].onerror({isTrusted: true});
    if (!initial) assert.deepEqual(f.requests, [gaURL]);
    f.navigator.onLine = true;
    f.handlers.online?.();
    f.handlers.online?.();
    assert.deepEqual(f.requests, [gaURL, gaURL]);
    assert.equal(f.scripts[0].removed, true);
    assert.equal(f.scripts[1].async, true);
    assert.ok(!f.scripts[1].onerror);
    assert.deepEqual(Array.from(f.window.dataLayer, args => args[0]), ['consent', 'js', 'config']);
  }
});

test('Online errors, evaluation errors, synthetic events and unknown outcomes never replay', () => {
  for (const outcome of ['online', 'loaded', 'synthetic', 'unknown']) {
    const f = fixture();
    if (outcome === 'online') f.scripts[0].onerror({isTrusted: true});
    f.navigator.onLine = false;
    f.handlers.offline?.();
    if (outcome === 'loaded') f.scripts[0].onload();
    if (outcome === 'synthetic') f.scripts[0].onerror({isTrusted: false});
    f.navigator.onLine = true;
    f.handlers.online?.();
    assert.deepEqual(f.requests, [gaURL]);
  }
});

test('Invalid GA4 input does not suppress defaults or the CMP', () => {
  const f = fixture({ga: ''});
  f.ready();
  assert.equal(f.calls(), 1);
  assert.deepEqual(f.requests, []);
  assert.equal(f.window.dataLayer[0][1], 'default');
});
