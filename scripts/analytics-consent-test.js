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

function fixture({search = '', ready = true, privacy = false} = {}) {
  const requests = [];
  const timers = [];
  const handlers = {};
  const privacyButton = privacy ? {hidden: true, onclick: null} : null;
  let revocations = 0;
  let callback;
  let status = 3;
  let registrations = 0;
  const window = {
    URLSearchParams,
    location: {search},
    document: {
      createElement: () => ({}),
      head: {appendChild: script => requests.push(script.src)},
      querySelector: selector => selector === 'button[data-project-privacy-revoke]' ? privacyButton : null,
      addEventListener: (name, fn) => { handlers[name] = fn; }
    },
    setTimeout: fn => timers.push(fn),
    googlefc: {
      callbackQueue: [],
      ConsentModePurposeStatusEnum: {
        CONSENT_MODE_PURPOSE_STATUS_GRANTED: 1,
        CONSENT_MODE_PURPOSE_STATUS_DENIED: 2,
        CONSENT_MODE_PURPOSE_STATUS_NOT_APPLICABLE: 3,
        CONSENT_MODE_PURPOSE_STATUS_UNKNOWN: 0,
        CONSENT_MODE_PURPOSE_STATUS_NOT_CONFIGURED: 4
      },
      getGoogleConsentModeValues: () => ({analyticsStoragePurposeConsentStatus: status}),
      showRevocationMessage: () => { revocations++; }
    },
    __tcfapi: (command, version, listener) => {
      assert.equal(command, 'addEventListener');
      assert.equal(version, 2);
      registrations++;
      callback = listener;
    }
  };
  window.window = window;
  vm.runInNewContext(source, window);
  const modeReady = () => window.googlefc.callbackQueue.find(entry => entry.CONSENT_MODE_DATA_READY)
    .CONSENT_MODE_DATA_READY();
  if (ready) modeReady();
  return {
    window, requests, modeReady, privacyButton,
    domReady: () => handlers.DOMContentLoaded(),
    revocations: () => revocations,
    decide(tcString, purposes, eventStatus = 'useractioncomplete', gdprApplies = true) {
      callback({eventStatus, tcString, gdprApplies, cmpStatus: 'loaded', publisher: {consents: purposes}}, true);
    },
    mode(value, update) {
      status = value;
      if (update) window.gtag('consent', 'update', {analytics_storage: update});
    },
    flush() {
      while (timers.length) timers.shift()();
    },
    registrations: () => registrations,
    googleEnabled: () => !window['ga-disable-' + gaID],
    baiduEnabled: () => window._hmt?.at(-1)?.[1] ?? false
  };
}

test('default and pending applicable choice cannot be bypassed by a later not applicable signal', () => {
  const f = fixture();
  assert.equal(f.window.dataLayer[0][1], 'default');
  assert.equal(f.window.dataLayer[0][2].analytics_storage, 'denied');
  f.decide('', {}, 'cmpuishown');
  f.decide('outside', {1: true, 8: true}, 'tcloaded', false);
  f.flush();
  assert.deepEqual(f.requests, []);
  assert.equal(f.googleEnabled(), false);
  assert.equal(f.baiduEnabled(), false);
  for (const entry of f.window.googlefc.callbackQueue) Object.values(entry)[0]();
  assert.equal(f.registrations(), 1);
});

test('Basic Consent Mode waits for the official readiness callback', () => {
  const f = fixture({ready: false});
  f.mode(1, 'granted');
  f.decide('grant-before-ready', {1: false, 8: false});
  f.flush();
  assert.deepEqual(f.requests, []);
  f.modeReady();
  f.flush();
  assert.deepEqual(f.requests, ['https://www.googletagmanager.com/gtag/js?id=' + gaID]);
});

test('approved regional policy enables only GA4 when the CMP is not applicable', () => {
  const f = fixture({ready: false});
  f.decide('', {}, null, false);
  f.flush();
  assert.deepEqual(f.requests, []);
  f.modeReady();
  assert.deepEqual(f.requests, ['https://www.googletagmanager.com/gtag/js?id=' + gaID]);
  assert.deepEqual(Array.from(f.window.dataLayer, args => args[0]), ['consent', 'consent', 'js', 'config']);
  assert.equal(f.window.dataLayer[1][2].analytics_storage, 'granted');
  assert.equal(f.window.dataLayer.some(args => args[0] === 'consent' && args[1] === 'update'), false);
  assert.equal(f.baiduEnabled(), false);
  // An applicable CMP decision takes precedence over the regional default.
  f.decide('pending', {}, 'cmpuishown');
  f.mode(2, 'denied');
  f.decide('declined', {});
  f.flush();
  f.mode(3);
  f.decide('', {}, 'tcloaded', false);
  assert.equal(f.googleEnabled(), false);
  assert.equal(f.requests.length, 1);
});

test('unknown, unconfigured, malformed and forced message states stay blocked', () => {
  for (const status of [0, 2, 4, undefined, 99]) {
    const f = fixture();
    f.mode(status);
    f.decide('', {}, 'tcloaded', false);
    f.flush();
    assert.deepEqual(f.requests, []);
    assert.equal(f.googleEnabled(), false);
  }
  const forced = fixture({search: '?fc=alwaysshow&fctype=gdpr'});
  forced.decide('', {}, 'tcloaded', false);
  forced.flush();
  assert.deepEqual(forced.requests, []);
  forced.mode(1, 'granted');
  forced.decide('grant-after-forced-message', {1: false, 8: false});
  forced.flush();
  assert.equal(forced.googleEnabled(), true);
});

test('reviewed privacy control opens the existing CMP and pauses measurement', () => {
  const f = fixture({privacy: true});
  f.domReady();
  assert.equal(f.privacyButton.hidden, true);
  f.decide('', {}, null, false);
  assert.equal(f.privacyButton.hidden, true);
  const applicable = fixture({privacy: true});
  applicable.mode(1, 'granted');
  applicable.decide('grant', {1: true, 8: true});
  applicable.domReady();
  assert.equal(applicable.privacyButton.hidden, false);
  assert.equal(applicable.googleEnabled(), true);
  assert.equal(applicable.baiduEnabled(), true);
  applicable.privacyButton.onclick();
  assert.equal(applicable.revocations(), 1);
  assert.equal(applicable.googleEnabled(), false);
  assert.equal(applicable.baiduEnabled(), false);
  applicable.mode(2, 'denied');
  applicable.decide('reject', {1: false, 8: false});
  applicable.flush();
  assert.equal(applicable.privacyButton.hidden, false);
  assert.equal(applicable.googleEnabled(), false);
  assert.equal(applicable.baiduEnabled(), false);
});

test('publisher authorization and Google analytics authorization are independent', () => {
  const ga = fixture();
  ga.mode(1, 'granted');
  ga.decide('google-only', {1: false, 8: true});
  ga.flush();
  assert.deepEqual(ga.requests, ['https://www.googletagmanager.com/gtag/js?id=' + gaID]);
  assert.equal(ga.googleEnabled(), true);
  assert.equal(ga.baiduEnabled(), false);
  const config = ga.window.dataLayer.find(args => args[0] === 'config');
  assert.equal(config[2].allow_google_signals, false);
  assert.equal(config[2].allow_ad_personalization_signals, false);
  const baidu = fixture();
  baidu.mode(2, 'denied');
  baidu.decide('publisher-only', {1: true, 8: true});
  baidu.flush();
  assert.deepEqual(baidu.requests, ['https://hm.baidu.com/hm.js?' + baiduID]);
  assert.equal(baidu.googleEnabled(), false);
  assert.equal(baidu.baiduEnabled(), true);
});

test('wait for actual Google update; hold during withdrawal; no duplicate loaders', () => {
  const f = fixture();
  f.decide('allow', {1: true, 8: true});
  assert.equal(f.googleEnabled(), false);
  assert.equal(f.baiduEnabled(), true);
  f.mode(1, 'granted');
  f.flush();
  assert.equal(f.googleEnabled(), true);
  assert.equal(f.requests.length, 2);
  f.decide('allow', {1: true, 8: true}, 'cmpuishown');
  assert.equal(f.googleEnabled(), false);
  assert.equal(f.baiduEnabled(), false);
  f.decide('reject', {1: false, 8: false});
  // The last Google update can still reflect the previous grant.
  assert.equal(f.googleEnabled(), false);
  f.mode(2, 'denied');
  f.flush();
  assert.equal(f.googleEnabled(), false);
  assert.equal(f.baiduEnabled(), false);
  f.mode(1, 'granted');
  f.decide('grant-again', {1: true, 8: true});
  f.flush();
  assert.equal(f.googleEnabled(), true);
  assert.equal(f.baiduEnabled(), true);
  assert.equal(f.requests.length, 2);
  assert.equal(f.window.dataLayer.filter(args => args[0] === 'config').length, 1);
});
