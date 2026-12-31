const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const test = require('node:test');
const vm = require('node:vm');

const gaID = 'G-TEST123';
const baiduID = '00000000000000000000000000000000';
const source = fs.readFileSync(path.join(__dirname, 'analytics-consent.html'), 'utf8')
  .match(/<script>([\s\S]*?)<\/script>/)[1]
  .replace('REPLACE_GA4_ID', gaID)
  .replace('REPLACE_BAIDU_ID', baiduID);

function fixture({ga = gaID, baidu = baiduID, saved = new Map(), storageBlocked = false, covered = true, synchronous, snapshot} = {}) {
  const requests = [], scripts = [], timers = [];
  const button = {hidden: true};
  const document = {
    createElement: () => ({remove() {}}),
    head: {appendChild: script => { scripts.push(script); requests.push(script.src); }},
    querySelector: () => button,
    addEventListener: () => {}
  };
  const handlers = {};
  const storage = {
    getItem: key => saved.get(key) ?? null,
    setItem: (key, value) => saved.set(key, value),
    removeItem: key => saved.delete(key)
  };
  const window = {
    setTimeout: fn => timers.push(fn),
    get localStorage() {
      if (storageBlocked) throw new Error('storage blocked');
      return storage;
    },
    addEventListener(type, fn) {
      const previous = handlers[type];
      handlers[type] = event => { previous?.(event); fn(event); };
    }
  };
  let listener, calls = 0;
  function ready(entry = window.googlefc.callbackQueue[0]) {
    if (synchronous && listener) return;
    window.__tcfapi = (command, version, callback) => {
      assert.equal(command, 'addEventListener');
      assert.equal(version, 2);
      calls++; listener = callback;
    };
    entry.CONSENT_API_READY();
  }
  function choice(purposes, eventStatus = 'useractioncomplete', overrides = {}) {
    // Synthetic PublisherTC type 3, with the configured purpose bits.
    const bits = 0x6000 | (purposes[1] ? 0x1000 : 0) | (purposes[8] ? 0x20 : 0);
    const segment = Buffer.from([bits >> 8, bits & 255, 0, 0, 0, 0, 0, 0]).toString('base64url');
    listener({cmpStatus: 'loaded', gdprApplies: true, eventStatus, tcString: 'mock.' + segment,
      publisher: {consents: purposes}, ...overrides}, true);
  }
  if (synchronous) {
    window.googlefc = {callbackQueue: {push(entry) {
      ready(entry);
      choice(synchronous, 'tcloaded', snapshot);
    }}};
  }
  const navigator = {onLine: true};
  const script = source.replace(gaID, ga).replace(baiduID, baidu)
    .replace('const publisherCoversBaidu = false;', 'const publisherCoversBaidu = ' + covered + ';');
  vm.runInNewContext(script, {window, document, Event, navigator});
  return {window, requests, scripts, timers, navigator, calls: () => calls, ready, choice, button, saved, handlers, fail: () => listener(null, false)};
}

const gaURL = 'https://www.googletagmanager.com/gtag/js?id=' + gaID;
const baiduURL = 'https://hm.baidu.com/hm.js?' + baiduID;
const granted = {1: true, 8: true};
const denied = {1: false, 8: false};
const key = 'tour.baiduAnalyticsRefused';
const stop = ['_setAutoTracking', false];
const resume = [['_trackPageDuration'], ['_setAutoTracking', true]];

function commands(f) {
  return Array.from(f.window._hmt, cmd => Array.from(cmd));
}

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

test('Delayed, failed, non-applicable and unconfigured signals leave the default alone', () => {
  const f = fixture();
  assert.deepEqual(f.requests, [gaURL]);
  f.ready();
  f.window.gtag('consent', 'update', {analytics_storage: 'denied'});
  f.choice(denied, 'tcloaded', {gdprApplies: false});
  f.choice(denied, 'cmpuishown');
  f.choice(denied, 'tcloaded', {cmpStatus: 'loading'});
  f.choice(denied, 'useractioncomplete', {tcString: 'mock.IAAAAAAAAAA'});
  f.choice({1: false});
  f.choice({8: false});
  f.choice({});
  f.fail();
  assert.equal(f.window._hmt, undefined);
  assert.equal(f.saved.size, 0);
  assert.equal(f.window.dataLayer.length, 4);
});

test('A saved refusal precedes the loader and survives transient failure until a new choice', () => {
  const first = fixture();
  first.ready();
  first.choice(denied);
  const next = fixture({saved: first.saved});
  assert.deepEqual(next.requests, [gaURL]);
  next.ready();
  next.fail();
  next.choice(granted, 'cmpuishown');
  next.choice(denied, 'tcloaded');
  next.window.gtag('consent', 'update', {analytics_storage: 'granted'});
  assert.deepEqual(next.requests, [gaURL]);
  assert.equal(next.window._hmt, undefined);
  next.choice(granted);
  next.choice(granted);
  next.choice(granted, 'tcloaded');
  assert.deepEqual(next.requests, [gaURL, baiduURL]);
  assert.equal(next.window._hmt.length, 0);
  assert.equal(first.saved.get(key), '0');
});

test('Publisher scope and a valid positive choice are independent prerequisites', () => {
  for (const storageBlocked of [false, true]) {
    const f = fixture({storageBlocked});
    assert.deepEqual(f.requests, [gaURL]);
    f.ready();
    f.choice(denied, 'tcloaded');
    assert.equal(f.window._hmt, undefined);
    f.choice(granted, 'tcloaded');
    assert.deepEqual(f.requests, [gaURL]);
    f.choice(granted);
    assert.deepEqual(f.requests, [gaURL, baiduURL]);
  }
  const off = fixture({covered: false, synchronous: granted});
  off.choice(granted);
  assert.deepEqual(off.requests, [gaURL]);
  assert.deepEqual(fixture({synchronous: granted}).requests, [gaURL, baiduURL]);
  assert.deepEqual(fixture({storageBlocked: true, synchronous: granted}).requests, [gaURL]);
});

// IAB Tech Lab TCF v2, TC String Format example. Only the refusal is public.
// The variant below changes just publisher consent bits 1 and 8.
const iabRefusal = 'CQSbk4AQSbk4ANwAAAENAwCgAAAAAAAAAAYgACPAAAAA.IDKQA4AAgAKAGQAygAAA.YAAAAAAAAAAA';
const iabReselection = iabRefusal.replace('.YAAAAAAAAAAA', '.cCAAAAAAAAAA');

test('A valid historical choice starts once, then refusal vetoes stale grants', () => {
  const f = fixture({synchronous: granted, snapshot: {tcString: iabReselection}});
  f.choice(denied, 'useractioncomplete', {tcString: iabRefusal});
  assert.equal(f.saved.get(key), '1');
  f.choice(granted, 'tcloaded');
  f.choice(granted, 'useractioncomplete', {tcString: iabReselection});
  assert.deepEqual(commands(f), [stop]);
  f.choice(granted, 'cmpuishown');
  f.choice(granted, 'useractioncomplete', {tcString: iabReselection});
  assert.deepEqual(commands(f), [stop, ...resume]);
  assert.deepEqual(f.requests, [gaURL, baiduURL]);
});

test('Synchronous published refusal prevents the first load until a consistent new action', () => {
  const f = fixture({synchronous: denied, snapshot: {tcString: iabRefusal}});
  assert.deepEqual(f.requests, [gaURL]);
  assert.equal(f.saved.get(key), '1');
  f.choice(granted, 'useractioncomplete', {tcString: iabRefusal});
  assert.deepEqual(f.requests, [gaURL]);
  f.choice(granted, 'useractioncomplete', {tcString: iabReselection});
  assert.deepEqual(f.requests, [gaURL, baiduURL]);
  assert.deepEqual(commands(f), []);
});

test('PublisherTC accepts exactly the byte and 24-bit encodings for each custom count', () => {
  // Generate actual bytes independently. Set every custom bit, including the last payload bit.
  for (let count = 0; count <= 63; count++) {
    const data = Buffer.alloc(Math.ceil((57 + count * 2) / 8));
    data[0] = 0x70;
    data[1] = 0x20;
    data[6] = count >> 1;
    data[7] = (count & 1) << 7;
    for (let i = 57; i < 57 + count * 2; i++) data[i >> 3] |= 0x80 >> (i % 8);
    const aligned = Buffer.alloc(Math.ceil(data.length / 3) * 3);
    data.copy(aligned);
    const valid = new Set([data.toString('base64url'), aligned.toString('base64url')]);
    const f = fixture({saved: new Map([[key, '1']])});
    f.ready();
    function select(segment) {
      f.choice(granted, 'useractioncomplete', {tcString: 'mock.' + segment});
    }
    const short = data.toString('base64url');
    for (const invalid of [short.slice(0, -1), short + 'A', short + 'AA', short + 'AAA',
                           aligned.toString('base64url') + 'AAAA']) {
      if (!valid.has(invalid)) select(invalid);
    }
    for (const bytes of [data, aligned]) {
      bytes[bytes.length - 1] |= 1;
      select(bytes.toString('base64url'));
    }
    assert.equal(f.saved.get(key), '1', 'invalid length or padding at count ' + count);
    assert.deepEqual(f.requests, [gaURL]);
    for (const segment of valid) {
      f.choice(granted, 'cmpuishown');
      select(segment);
      assert.equal(f.saved.get(key), '0', 'count ' + count + ', length ' + segment.length);
      f.choice(denied);
    }
    assert.deepEqual(f.requests, [gaURL, baiduURL]);
  }
});

test('Script activation cannot clear a refusal or invoke the CMP', () => {
  for (const loaded of [false, true]) {
    const f = fixture({synchronous: loaded ? granted : undefined, saved: loaded ? new Map() : new Map([[key, '1']])});
    f.ready();
    let calls = 0;
    f.window.googlefc.showRevocationMessage = () => { calls++; };
    f.choice(denied);
    assert.equal(f.button.hidden, false);
    f.button.onclick();
    f.button.onclick(new Event('click'));
    f.button.onclick({isTrusted: true, type: 'click', currentTarget: f.button});
    assert.equal(calls, 0);
    assert.equal(f.saved.get(key), '1');
    if (loaded) assert.deepEqual(commands(f), [stop]);
    else assert.deepEqual(f.requests, [gaURL]);
  }
});

for (const loaded of [false, true]) {
  test('Only a consistent PublisherTC reselection lifts refusal, loaded=' + loaded, () => {
    const f = fixture({synchronous: loaded ? granted : undefined, saved: loaded ? new Map() : new Map([[key, '1']])});
    f.ready();
    f.choice(denied);
    for (const tcString of [
      // Neither, only storage, only measurement, duplicate, truncated, bad
      // padding, and a missing custom-purpose payload.
      'mock.YAAAAAAAAAA', 'mock.cAAAAAAAAAA', 'mock.YCAAAAAAAAA',
      iabRefusal, iabReselection + '.cCAAAAAAAAA', iabReselection.slice(0, -1) + 'B',
      'mock.cCAAAAAAAAA.YAAAAAAAAAA', 'mock.cCAAAAAAAAA.cCAAAAAAAAA',
      'mock.cCAAAAAAAA', 'mock.cCAAAAAAAAB', 'mock.cCAAAAAAH4A',
      '.cCAAAAAAAAA', 'mock..cCAAAAAAAAA', null, ['mock.cCAAAAAAAAA']
    ]) {
      f.choice(granted, 'useractioncomplete', {tcString});
      assert.equal(f.saved.get(key), '1', String(tcString));
      if (loaded) assert.deepEqual(commands(f), [stop]);
      else assert.deepEqual(f.requests, [gaURL]);
    }
    f.choice(granted, 'tcloaded');
    assert.deepEqual(fixture({saved: f.saved}).requests, [gaURL]);
    f.choice(granted, 'useractioncomplete', {tcString: 'mock.IAAAAAAAAAA.cCAAAAAAAAA'});
    f.choice(granted);
    assert.equal(f.saved.get(key), '0');
    assert.deepEqual(f.requests, [gaURL, baiduURL]);
    assert.deepEqual(commands(f), loaded ? [stop, ...resume] : []);
  });
}

test('Both storage and content measurement choices matter, even with storage unavailable', () => {
  const f = fixture({storageBlocked: true});
  f.ready();
  f.choice(granted);
  f.choice({1: true, 8: false});
  f.choice(denied);
  f.fail();
  f.choice(granted, 'cmpuishown');
  f.choice(granted);
  f.choice({1: false, 8: true});
  f.choice(granted, 'cmpuishown');
  f.choice(granted);
  assert.deepEqual(f.requests, [gaURL, baiduURL]);
  assert.deepEqual(commands(f), [stop, ...resume, stop, ...resume]);
});

for (const loaded of [false, true]) {
  test('Losing storage cannot lift a refusal, loaded=' + loaded, () => {
    for (const removed of [key, null]) {
      const f = fixture({synchronous: loaded ? granted : undefined, saved: loaded ? new Map() : new Map([[key, '1']])});
      f.ready();
      f.choice(denied, loaded ? 'useractioncomplete' : 'tcloaded');
      const storageArea = f.window.localStorage;
      f.handlers.storage({storageArea: {}, key, newValue: '0'});
      f.handlers.storage({storageArea, key: 'unrelated', newValue: null});
      f.saved.clear();
      f.handlers.storage({storageArea, key: removed, newValue: null});
      assert.deepEqual(fixture({saved: f.saved}).requests, [gaURL]);
      f.handlers.storage({storageArea, key, newValue: '0'}); // stale queued reset
      f.handlers.storage({storageArea, key, newValue: 'unknown'});
      f.fail();
      f.choice(granted, 'cmpuishown');
      f.choice(granted, 'tcloaded');
      if (loaded) assert.deepEqual(commands(f), [stop]);
      else assert.deepEqual(f.requests, [gaURL]);
      f.choice(granted);
      assert.deepEqual(f.requests, [gaURL, baiduURL]);
      assert.deepEqual(commands(f), loaded ? [stop, ...resume] : []);
    }
  });
}

test('Storage vetoes and deletion never cause a start, including on bfcache restore', () => {
  const f = fixture({synchronous: granted});
  f.saved.set(key, '1');
  f.handlers.pageshow({persisted: true});
  assert.deepEqual(commands(f), [stop]);
  for (const value of ['0', null, 'pending']) {
    f.saved.set(key, value);
    f.handlers.storage({key, newValue: value});
    f.choice(granted, 'tcloaded');
  }
  assert.deepEqual(commands(f), [stop]);
});

test('Quota recovery removes only an obsolete veto and requires new CMP proof', () => {
  for (const removable of [true, false]) {
    const saved = new Map([[key, '1']]);
    const f = fixture({saved});
    f.window.localStorage.setItem = () => {throw Error('quota');};
    if (!removable) f.window.localStorage.removeItem = () => {throw Error('blocked');};
    f.ready();
    f.choice(granted);
    assert.deepEqual(f.requests, [gaURL, baiduURL]);
    assert.deepEqual(fixture({saved}).requests, [gaURL]);
    assert.deepEqual(fixture({saved, synchronous: granted}).requests, removable ? [gaURL, baiduURL] : [gaURL]);
  }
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

test('Only offline resource failures recover, once per provider without another config', () => {
  for (const failed of [0, 1]) {
    const f = fixture({synchronous: granted});
    f.navigator.onLine = false;
    f.handlers.offline();
    f.scripts[failed].onerror({isTrusted: true});
    f.navigator.onLine = true;
    f.handlers.online();
    f.handlers.online();
    f.handlers.offline();
    f.scripts[2].onerror({isTrusted: true});
    f.handlers.online();
    assert.deepEqual(f.requests, [gaURL, baiduURL, [gaURL, baiduURL][failed]]);
    assert.deepEqual(Array.from(f.window.dataLayer, args => args[0]), ['consent', 'js', 'config']);
  }
  const f = fixture({synchronous: granted});
  f.scripts[0].onload();
  f.scripts[1].onerror({isTrusted: true}); // e.g. a tracker blocker while online
  f.handlers.offline();
  f.handlers.online();
  assert.deepEqual(f.requests, [gaURL, baiduURL]);
  const g = fixture({synchronous: granted});
  g.navigator.onLine = false;
  g.handlers.offline();
  g.scripts[1].onerror({isTrusted: true});
  g.choice(denied);
  g.navigator.onLine = true;
  g.handlers.online();
  assert.deepEqual(g.requests, [gaURL, baiduURL]);
});

test('A partially executed Baidu script cannot block a refusal or reconfigure GA', () => {
  const f = fixture({synchronous: granted});
  f.window._hmt.push = () => { throw Error('interrupted plugin'); };
  f.choice(denied);
  assert.equal(f.saved.get(key), '1');
  assert.equal(f.window.dataLayer.length, 3);
  f.choice(granted, 'tcloaded');
  assert.deepEqual(f.requests, [gaURL, baiduURL]);
});

test('Regional defaults belong to Google, and ad-only updates do not authorize Baidu', () => {
  const f = fixture();
  f.ready();
  const regional = f.window.dataLayer[0][2].region;
  for (const country of ['GB', 'DE', 'FR', 'NO', 'CH', 'CN', 'JP', 'US', undefined]) {
    assert.equal(regional.includes(country), ['GB', 'DE', 'FR', 'NO', 'CH'].includes(country));
  }
  f.window.gtag('consent', 'update', {analytics_storage: 'granted', ad_personalization: 'denied'});
  assert.deepEqual(f.requests, [gaURL]);
  f.choice(granted, 'useractioncomplete', {gdprApplies: false});
  assert.deepEqual(f.requests, [gaURL]);
  assert.equal(f.window.dataLayer.length, 4);
});

test('Declining only ads is not an analytics refusal', () => {
  const f = fixture();
  f.ready();
  f.choice({...granted, 3: false, 4: false}, 'useractioncomplete',
    {purpose: {consents: denied}});
  assert.equal(f.window._hmt.length, 0);
  assert.deepEqual(f.requests, [gaURL, baiduURL]);
});

test('Missing provider IDs never suppress the other provider or the CMP', () => {
  for (const [ids, url] of [[{ga: ''}, baiduURL], [{baidu: ''}, gaURL]]) {
    const f = fixture(ids);
    f.ready();
    f.choice(granted);
    assert.deepEqual(f.requests, [url]);
    assert.equal(f.window.dataLayer[0][1], 'default');
  }
});
