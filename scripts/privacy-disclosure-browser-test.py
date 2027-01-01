#!/usr/bin/env python3
"""Isolated Chrome acceptance for the covered privacy route and withdrawal link.

The analytics template runs with a local CMP API fixture. All external
HTTPS requests are blocked before navigation; no provider receives traffic.
"""
import importlib.util
import json
import mimetypes
import os
import pathlib
import subprocess
import tempfile
import threading
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import urlsplit

import analytics_origin as origin

ROOT = pathlib.Path(__file__).resolve().parent.parent
SPEC = importlib.util.spec_from_file_location("privacy_browser_core", ROOT / "scripts/browser_acceptance.py")
CORE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(CORE)

CMP = b"""(function () {
  let decision=localStorage.getItem('fixture-consent')||'fresh', listener;
  window.fixtureRevocations=0;
  function event(status) {
    if (decision!=='fresh' && status!=='cmpuishown')
      window.gtag('consent','update',{analytics_storage:decision});
    if(listener) listener({cmpStatus:'loaded',gdprApplies:true,eventStatus:status},true);
  }
  const fc=window.googlefc;
  fc.showRevocationMessage=()=>{
    window.fixtureRevocations++;
    decision='fresh';
    localStorage.removeItem('fixture-consent');
    event('cmpuishown');
  };
  window.fixtureSubscriptions=0;
  window.__tcfapi=(cmd,version,fn)=>{if(cmd==='addEventListener'){
    window.fixtureSubscriptions++;listener=fn;event(decision==='fresh'?'cmpuishown':'tcloaded');
  }};
  if(location.search==='?late') {
    const show=fc.showRevocationMessage;
    delete fc.showRevocationMessage;
    setTimeout(()=>{fc.showRevocationMessage=show;},50);
  }
  window.fixtureDecide=value=>{decision=value;localStorage.setItem('fixture-consent',value);event('useractioncomplete');};
  for(const entry of fc.callbackQueue) for(const fn of Object.values(entry)) fn();
  window.fixtureCMPReady=true;
})();"""

ROUTES = {"/": "home.html", "/translation/": "privacy.html", "/doc/tutorial/getting-started": "ads.html",
          "/doc/": "ordinary.html", "/tour/welcome/1": "tour.html", "/_/site-runtime/js/site.js": "site-runtime.js"}
CONSENT_HOSTS = ("googletagmanager.com", "google-analytics.com", "googlesyndication.com", "doubleclick.net",
                 "fundingchoicesmessages.google.com", "hm.baidu.com", "googleadservices.com")


def is_consent_request(url):
    u = urlsplit(url)
    host = u.hostname or ""
    return (any(host == domain or host.endswith("." + domain) for domain in CONSENT_HOSTS)
            or u.path in ("/fixture-cmp.js", "/js/hats.js")
            or (host == "www.gstatic.com" and u.path.startswith("/feedback/")))


@unittest.skipUnless(os.environ.get("GO_TOUR_RUN_BROWSER_TESTS") == "1", "real Chrome opt-in")
class PrivacyDisclosureBrowserTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.files = tempfile.TemporaryDirectory(prefix="go-tour-privacy-browser-")
        directory = pathlib.Path(cls.files.name)
        env = dict(os.environ, GO_TOUR_PRIVACY_BROWSER_FIXTURE_DIR=str(directory))
        subprocess.run(["go", "test", "-mod=readonly", "./internal/site", "-run", "^TestPrivacyDisclosureBrowserFixture$", "-count=1"], cwd=ROOT, env=env, check=True)
        inputs = {key: (directory / key.decode()).read_bytes() for key in (origin.ANALYTICS, origin.AD)}
        origin.current_base(inputs, (ROOT / 'scripts/analytics-consent.html').read_bytes(), True)

        class Handler(BaseHTTPRequestHandler):
            def do_GET(self):
                route = urlsplit(self.path).path
                if route in ROUTES:
                    data = (directory / ROUTES[route]).read_bytes()
                    kind = "application/javascript" if route.endswith(".js") else "text/html; charset=utf-8"
                    # Keep the local simulator separate from the validated provider tags.
                    if b'G-TEST123' in data:
                        data = data.replace(b'</head>', b'<script src="/fixture-cmp.js"></script></head>', 1)
                elif route == "/fixture-cmp.js":
                    data, kind = CMP, "application/javascript"
                elif route == "/angular.min.js":
                    data = (ROOT / "_content/tour/static/lib/angular.min.js").read_bytes()
                    kind = "application/javascript"
                elif route == "/dl/":
                    data, kind = json.dumps([{"version": "go1.26.0", "stable": True, "files": []}]).encode(), "application/json"
                elif route == "/favicon.ico":
                    self.send_response(204); self.end_headers(); return
                else:
                    base = ROOT / "_content"
                    asset = (base / route.lstrip("/")).resolve()
                    if not asset.is_relative_to(base) or not asset.is_file():
                        self.send_error(404); return
                    data, kind = asset.read_bytes(), mimetypes.guess_type(str(asset))[0] or "application/octet-stream"
                self.send_response(200)
                self.send_header("Content-Type", kind)
                self.send_header("Content-Length", str(len(data)))
                self.send_header("Cache-Control", "no-store")
                self.end_headers()
                self.wfile.write(data)

            def log_message(self, *args):
                pass

        cls.server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        cls.thread = threading.Thread(target=cls.server.serve_forever, daemon=True)
        cls.thread.start()
        cls.base = "http://127.0.0.1:%d" % cls.server.server_port
        # Chromium bypasses the proxy for loopback. Deny external connections
        # independently of the CDP request blocking used to inspect attempts.
        cls.chrome = CORE.Chrome(proxy_server="http://127.0.0.1:9")
        cls.chrome.call("Network.setBlockedURLs", {"urls": ["https://*"]})
        cls.chrome.call("Network.setCacheDisabled", {"cacheDisabled": True})
        cls.chrome.call("Page.addScriptToEvaluateOnNewDocument", {"source": "Math.random=()=>0;"})

    @classmethod
    def tearDownClass(cls):
        cls.chrome.close()
        cls.server.shutdown(); cls.server.server_close(); cls.thread.join()
        cls.files.cleanup()

    def settle(self):
        # Drain browser events from the isolated page.
        self.chrome.evaluate("new Promise(r=>setTimeout(()=>r(true),400))", await_promise=True)

    def assert_disclosure(self):
        self.settle()
        state = self.chrome.evaluate("""({path:location.pathname,privacy:!!document.querySelector('section#privacy'),
          cmp:!!window.googlefc,ga:!!window.gtag,baidu:!!window._hmt,fixture:!!window.fixtureCMPReady,
          survey:!!document.querySelector('script[src*="/js/hats.js"]'),
          link:document.querySelector('a[href="/#privacy-settings"]')?.target,
          cookie:document.cookie, navigation:!!document.querySelector('[data-project-languages]')})""")
        self.assertEqual(state["path"], "/translation/")
        self.assertTrue(state["privacy"], state)
        self.assertTrue(state["navigation"], state)
        self.assertEqual(state["link"], "_self")
        self.assertFalse(any(state[key] for key in ("cmp", "ga", "baidu", "fixture", "survey")), state)
        self.assertFalse(any(is_consent_request(u) for u in self.chrome.network_urls()), self.chrome.network_urls())
        # Forced random sampling would have changed this cookie or requested
        # HaTS if the upstream survey script had executed on the disclosure.
        self.assertIn("HaTS_BKT=true", state["cookie"])

    def activate_settings(self, mode="mouse"):
        c = self.chrome
        c.call("Page.bringToFront")
        point = c.evaluate("""(() => {
          const b=document.querySelector('button[data-project-privacy-revoke]');
          b.scrollIntoView({block:'center'}); b.focus();
          const r=b.getBoundingClientRect(), x=r.x+r.width/2, y=r.y+r.height/2;
          return {x,y,hit:b.contains(document.elementFromPoint(x,y)),focus:document.activeElement===b};
        })()""")
        self.assertTrue(point["hit"] and point["focus"], point)
        xy = {"x":point["x"], "y":point["y"]}
        if mode in ("Enter", "Space"):
            key, text, vk = ("Enter", "\r", 13) if mode == "Enter" else (" ", " ", 32)
            for kind in ("keyDown", "keyUp"):
                c.call("Input.dispatchKeyEvent", dict(type=kind, key=key, code=mode,
                       windowsVirtualKeyCode=vk, text=text if kind == "keyDown" else ""))
        elif mode == "touch":
            c.call("Emulation.setTouchEmulationEnabled", {"enabled":True})
            try:
                c.call("Input.dispatchTouchEvent", {"type":"touchStart", "touchPoints":[xy]})
                c.call("Input.dispatchTouchEvent", {"type":"touchEnd", "touchPoints":[]})
            finally:
                c.call("Emulation.setTouchEmulationEnabled", {"enabled":False})
        else:
            for kind in ("mousePressed", "mouseReleased"):
                c.call("Input.dispatchMouseEvent", dict(xy, type=kind, button="left", clickCount=1))

    def assert_google_only(self):
        c = self.chrome
        self.assertFalse(any("hm.baidu.com" in u for u in c.network_urls()), c.network_urls())
        self.assertEqual(c.evaluate("""[typeof window._hmt,localStorage.getItem('tour.baiduAnalyticsRefused'),
            dataLayer.filter(a=>a[0]==='config').length,
            document.querySelectorAll('script[src*="googletagmanager.com/gtag/js"]').length]"""),
            ["undefined", None, 1, 1])

    def test_provider_loader_attempts_and_delayed_revocation(self):
        c = self.chrome
        cmp = 'https://fundingchoicesmessages.google.com/i/pub-12345'
        ad = 'https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js?client=ca-pub-12345'
        for route, expected in (('/tour/welcome/1', cmp), ('/doc/tutorial/getting-started', ad), ('/?late', cmp)):
            c.navigate(self.base + route, 1280, 812)
            self.settle()
            urls = [u for u in c.network_urls() if u in (cmp, ad)]
            self.assertEqual(urls, [expected])
            self.assert_google_only()
        c.evaluate("new Promise(r=>setTimeout(()=>r(true),2200))", await_promise=True)
        state = """[fixtureSubscriptions,!document.querySelector('button[data-project-privacy-revoke]').hidden,
          typeof document.querySelector('button[data-project-privacy-revoke]').onclick]"""
        self.assertEqual(c.evaluate(state), [1, True, "function"])
        c.evaluate("""googlefc.callbackQueue[0].CONSENT_API_READY();
            dispatchEvent(new PageTransitionEvent('pageshow',{persisted:true}));true""")
        self.assertEqual(c.evaluate(state), [1, True, "function"])
        self.activate_settings()
        self.assertEqual(c.evaluate("fixtureRevocations"), 1)

    def test_only_trusted_activation_reopens_settings(self):
        c = self.chrome
        for mode in ("mouse", "Enter", "Space", "touch"):
            with self.subTest(mode=mode):
                c.navigate(self.base + "/", 360, 812)
                c.evaluate("fixtureDecide('denied')")
                c.navigate(self.base + "/", 360, 812)
                c.evaluate("""const btn=document.querySelector('button[data-project-privacy-revoke]');
                  btn.click();btn.dispatchEvent(new MouseEvent('click',{bubbles:true}));
                  window.trusted=[];btn.addEventListener('click',e=>trusted.push(e.isTrusted))""")
                def state():
                    return c.evaluate("[fixtureRevocations,localStorage.getItem('fixture-consent'),trusted]")
                self.assertEqual(state(), [0, "denied", []])
                c.evaluate("""window.realShow=googlefc.showRevocationMessage;
                  googlefc.showRevocationMessage=()=>{window.failedCall=true;throw Error('fixture failure')}""")
                self.activate_settings(mode)
                self.settle()
                self.assertTrue(c.evaluate("window.failedCall"))
                self.assertEqual(state(), [0, "denied", [True]])
                c.evaluate("googlefc.showRevocationMessage=realShow;true")
                self.activate_settings(mode)
                self.settle()
                self.assertEqual(state(), [1, None, [True,True]])
                self.assert_google_only()

    def test_prior_choices_and_withdrawal(self):
        for decision in ("fresh", "denied", "granted"):
            with self.subTest(decision=decision):
                self.chrome.navigate(self.base + "/", 1280, 812)
                self.chrome.evaluate("localStorage.clear();true")
                self.chrome.navigate(self.base + "/doc/", 1280, 812)
                self.chrome.evaluate("document.cookie='HaTS_BKT=true; path=/';true")
                if decision != "fresh":
                    self.chrome.evaluate("fixtureDecide(%s)" % json.dumps(decision))
                self.assert_google_only()
                for route in ("/translation/", "/translation/#privacy", "/translation/?fc=alwaysshow&fctype=gdpr#privacy"):
                    self.chrome.navigate(self.base + route, 1280, 812)
                    self.assert_disclosure()
                self.chrome.events.clear()
                self.chrome.evaluate("document.querySelector('a[href=\"/#privacy-settings\"]').click()")
                def homepage_ready():
                    report = self.chrome.evaluate("""({path:location.pathname,hash:location.hash,cmp:!!window.fixtureCMPReady,
                      visible:!document.querySelector('button[data-project-privacy-revoke]')?.hidden})""")
                    CORE.assert_true(report["path"] == "/" and report["hash"] == "#privacy-settings" and report["cmp"] and report["visible"], str(report))
                CORE.wait_for_condition(homepage_ready, "Homepage privacy settings", timeout=10)
                self.settle()
                urls = self.chrome.network_urls()
                self.assertTrue(any("fundingchoicesmessages.google.com" in u for u in urls), urls)
                self.assertFalse(any("googlesyndication.com" in u for u in urls), urls)
                self.assertTrue(any("googletagmanager.com/gtag/js" in u for u in urls), urls)
                self.assert_google_only()
                before = self.chrome.evaluate("dataLayer.length")
                self.activate_settings()
                self.settle()
                self.assertEqual(self.chrome.evaluate("dataLayer.length"), before)
                self.assertEqual(self.chrome.evaluate("[fixtureRevocations,localStorage.getItem('fixture-consent')]"),
                                 [1, None])
                self.assert_google_only()
                self.chrome.evaluate("fixtureDecide('denied')")
                self.chrome.navigate(self.base + "/", 1280, 812)
                self.settle()
                self.assertEqual(self.chrome.evaluate("dataLayer.at(-1)[2].analytics_storage"), "denied")
                self.assert_google_only()
                self.chrome.evaluate("fixtureDecide('granted')")
                self.settle()
                self.assertEqual(self.chrome.evaluate("dataLayer.at(-1)[2].analytics_storage"), "granted")
                self.assert_google_only()
        self.chrome.navigate(self.base + "/doc/tutorial/getting-started", 1280, 812)
        self.settle()
        urls = self.chrome.network_urls()
        self.assertTrue(any("googlesyndication.com" in u for u in urls), urls)
        self.assertTrue(any("googletagmanager.com/gtag/js" in u for u in urls), urls)
        self.assert_google_only()
        self.assertFalse(any("fundingchoicesmessages.google.com" in u for u in urls), urls)
        self.assertFalse(any("hats.js" in u or "/feedback/" in u for u in urls), urls)

    def test_history_restore_and_reload(self):
        c = self.chrome
        c.navigate(self.base + "/", 1280, 812)
        c.evaluate("""fixtureDecide('granted');
          addEventListener('pageshow', e => { window.restored = e.persisted; });""")
        self.assert_google_only()
        c.navigate(self.base + "/doc/", 1280, 812)
        self.assert_google_only()
        c.events.clear()
        c.evaluate("history.back()")
        def home():
            CORE.assert_true(c.evaluate("location.pathname==='/' && !!window.fixtureCMPReady"), "waiting for home")
        CORE.wait_for_condition(home, "history restore")
        self.settle()
        self.assert_google_only()
        self.assertTrue(c.evaluate("window.restored===true"), [e for e in c.events if 'CacheNotUsed' in e['method']])
        c.events.clear()
        c.call("Page.reload")
        CORE.wait_for_condition(lambda: CORE.assert_true(c.evaluate(
            "!window.restored && !!window.fixtureCMPReady && performance.getEntriesByType('navigation')[0].type==='reload'"),
            "waiting for reload"), "reload")
        self.assert_google_only()

    def test_tour_spa_navigation(self):
        self.chrome.navigate(self.base + "/tour/welcome/1", 1280, 812)
        CORE.wait_for_condition(lambda: CORE.assert_true(self.chrome.evaluate("!!window.__tourFixtureReady"), "Angular fixture not ready"), "Tour fixture")
        self.chrome.evaluate("document.cookie='HaTS_BKT=true; path=/';true")
        self.assertEqual(self.chrome.evaluate("document.querySelector('[data-project-about]').target"), "_self")
        self.assert_google_only()
        self.chrome.events.clear()
        self.chrome.evaluate("document.querySelector('[data-project-about]').click()")
        CORE.wait_for_condition(lambda: CORE.assert_true(self.chrome.evaluate("location.pathname==='/translation/' && !window.__tourFixtureReady && !!document.querySelector('section#privacy')"), "not a fresh Site document"), "Tour navigation to privacy", timeout=10)
        self.assert_disclosure()

if __name__ == "__main__":
    unittest.main(verbosity=2)
