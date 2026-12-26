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

function fixture({ga = gaID, baidu = baiduID, saved = new Map(), storageBlocked = false, synchronous} = {}) {
  const requests = [];
  const button = {hidden: true};
  const document = {
    createElement: () => ({}),
    head: {appendChild: script => requests.push(script.src)},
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
    get localStorage() {
      if (storageBlocked) throw new Error('storage blocked');
      return storage;
    },
    addEventListener: (type, fn) => { handlers[type] = fn; }
  };
  let listener;
  function ready(entry = window.googlefc.callbackQueue[0]) {
    window.__tcfapi = (command, version, callback) => {
      assert.equal(command, 'addEventListener');
      assert.equal(version, 2);
      listener = callback;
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
      choice(synchronous, 'tcloaded');
    }}};
  }
  vm.runInNewContext(source.replace(gaID, ga).replace(baiduID, baidu), {window, document});
  return {window, requests, ready, choice, button, saved, handlers, fail: () => listener(null, false)};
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
  assert.deepEqual(requests, [gaURL, baiduURL]);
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
  assert.equal(window._hmt.length, 0);
});

test('Delayed, failed, non-applicable and unconfigured signals leave the default alone', () => {
  const f = fixture();
  assert.deepEqual(f.requests, [gaURL, baiduURL]);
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
  assert.equal(f.window._hmt.length, 0);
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
  next.fail();
  next.choice(denied, 'cmpuishown');
  assert.deepEqual(next.requests, [gaURL, baiduURL]);
  assert.equal(next.window._hmt.length, 0);
  assert.equal(first.saved.get(key), '0');
});

test('Without a marker, only a synchronous CMP refusal can preempt the first request', () => {
  assert.deepEqual(fixture({synchronous: denied}).requests, [gaURL]);
  for (const storageBlocked of [false, true]) {
    const f = fixture({storageBlocked});
    assert.deepEqual(f.requests, [gaURL, baiduURL]);
    f.ready();
    f.choice(denied, 'tcloaded');
    assert.deepEqual(commands(f), [stop]);
    assert.deepEqual(fixture({saved: f.saved}).requests, storageBlocked ? [gaURL, baiduURL] : [gaURL]);
  }
});

test('Clearing either choice restores defaults without writing Google consent', () => {
  for (const prior of [denied, granted]) {
    const f = fixture();
    f.ready();
    f.window.googlefc.showRevocationMessage = () => {
      assert.equal(f.saved.size, prior === denied ? 1 : 0);
      f.choice(prior, 'cmpuishown');
    };
    f.choice(prior, 'tcloaded');
    assert.equal(f.button.hidden, false);
    f.button.onclick();
    assert.equal(f.saved.get(key), '0');
    assert.deepEqual(commands(f), prior === denied ? [stop, ...resume] : []);
    assert.equal(f.window.dataLayer.length, 3);
    assert.deepEqual(fixture({saved: f.saved}).requests, [gaURL, baiduURL]);
  }
});

test('Both storage and content measurement choices matter, even with storage unavailable', () => {
  const f = fixture({storageBlocked: true});
  f.ready();
  f.choice({1: true, 8: false});
  f.choice(denied);
  f.fail();
  f.choice(granted);
  f.choice({1: false, 8: true});
  f.choice(granted);
  assert.deepEqual(f.requests, [gaURL, baiduURL]);
  assert.deepEqual(commands(f), [stop, ...resume, stop, ...resume]);
});

for (const loaded of [false, true]) {
  test('Losing storage cannot lift a refusal, loaded=' + loaded, () => {
    for (const removed of [key, null]) {
      const f = fixture({saved: loaded ? new Map() : new Map([[key, '1']])});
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

test('Another tab can reset, refuse and reselect despite late CMP snapshots', () => {
  const f = fixture({saved: new Map([[key, '1']])});
  f.ready();
  const storageArea = f.window.localStorage;
  function update(newValue) {
    storageArea.setItem(key, newValue);
    f.handlers.storage({storageArea, key, newValue});
  }
  update('0');
  f.choice(denied, 'tcloaded');
  assert.deepEqual(f.requests, [gaURL, baiduURL]);
  assert.equal(f.window._hmt.length, 0);
  update('1');
  f.choice(granted, 'tcloaded');
  f.choice(granted, 'useractioncomplete', {gdprApplies: false});
  f.choice(granted, 'useractioncomplete', {tcString: ''});
  f.fail();
  assert.deepEqual(commands(f), [stop]);
  update('0');
  assert.deepEqual(commands(f), [stop, ...resume]);
  assert.deepEqual(f.requests, [gaURL, baiduURL]);
});

test('A failed revocation call does not clear a refusal', () => {
  const f = fixture({saved: new Map([[key, '1']])});
  f.ready();
  f.window.googlefc.showRevocationMessage = () => { throw new Error('CMP failed'); };
  f.choice(denied, 'tcloaded');
  assert.throws(f.button.onclick, /CMP failed/);
  assert.equal(f.saved.get(key), '1');
  assert.deepEqual(f.requests, [gaURL]);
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
