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
    if(listener) listener({cmpStatus:'loaded',gdprApplies:true,eventStatus:status,
      tcString:decision==='fresh'?'':decision==='granted'?'mock.cCAAAAAAAAA':'mock.YAAAAAAAAAA',
      publisher:{consents:{1:decision==='granted',8:decision==='granted'}}},true);
  }
  const fc=window.googlefc;
  fc.showRevocationMessage=()=>{
    window.fixtureRevocations++;
    decision='fresh';
    localStorage.removeItem('fixture-consent');
    event('cmpuishown');
  };
  window.__tcfapi=(cmd,version,fn)=>{if(cmd==='addEventListener'){listener=fn;event(decision==='fresh'?'cmpuishown':'tcloaded');}};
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

        class Handler(BaseHTTPRequestHandler):
            def do_GET(self):
                route = urlsplit(self.path).path
                if route in ROUTES:
                    data = (directory / ROUTES[route]).read_bytes()
                    kind = "application/javascript" if route.endswith(".js") else "text/html; charset=utf-8"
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

    def test_prior_choices_and_withdrawal(self):
        for decision in ("fresh", "denied", "granted"):
            with self.subTest(decision=decision):
                self.chrome.navigate(self.base + "/doc/", 1280, 812)
                self.chrome.evaluate("document.cookie='HaTS_BKT=true; path=/';true")
                if decision != "fresh":
                    self.chrome.evaluate("fixtureDecide(%s)" % json.dumps(decision))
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
                self.assertEqual(any("hm.baidu.com/hm.js" in u for u in urls), decision != "denied", urls)
                self.chrome.evaluate("document.querySelector('button[data-project-privacy-revoke]').click()")
                self.settle()
                state = self.chrome.evaluate("""({revocations:window.fixtureRevocations,
                  choice:localStorage.getItem('fixture-consent'),commands:window._hmt.length})""")
                self.assertEqual(state, {"revocations": 1, "choice": None, "commands": 0})
                self.assertEqual(sum("hm.baidu.com/hm.js" in u for u in self.chrome.network_urls()), 1)
                self.chrome.evaluate("fixtureDecide('denied')")
                self.assertEqual(self.chrome.evaluate("window._hmt.at(-1)"), ["_setAutoTracking", False])
                self.chrome.navigate(self.base + "/", 1280, 812)
                self.settle()
                self.assertFalse(any("hm.baidu.com" in u for u in self.chrome.network_urls()))
                self.chrome.evaluate("fixtureDecide('granted')")
                self.settle()
                self.assertEqual(sum("hm.baidu.com/hm.js" in u for u in self.chrome.network_urls()), 1)
        self.chrome.navigate(self.base + "/doc/tutorial/getting-started", 1280, 812)
        self.settle()
        urls = self.chrome.network_urls()
        self.assertTrue(any("googlesyndication.com" in u for u in urls), urls)
        self.assertTrue(any("googletagmanager.com/gtag/js" in u for u in urls), urls)
        self.assertTrue(any("hm.baidu.com/hm.js" in u for u in urls), urls)
        self.assertFalse(any("fundingchoicesmessages.google.com" in u for u in urls), urls)

    def test_tour_spa_navigation(self):
        self.chrome.navigate(self.base + "/tour/welcome/1", 1280, 812)
        CORE.wait_for_condition(lambda: CORE.assert_true(self.chrome.evaluate("!!window.__tourFixtureReady"), "Angular fixture not ready"), "Tour fixture")
        self.chrome.evaluate("document.cookie='HaTS_BKT=true; path=/';true")
        self.assertEqual(self.chrome.evaluate("document.querySelector('[data-project-about]').target"), "_self")
        self.chrome.events.clear()
        self.chrome.evaluate("document.querySelector('[data-project-about]').click()")
        CORE.wait_for_condition(lambda: CORE.assert_true(self.chrome.evaluate("location.pathname==='/translation/' && !window.__tourFixtureReady && !!document.querySelector('section#privacy')"), "not a fresh Site document"), "Tour navigation to privacy", timeout=10)
        self.assert_disclosure()

    def test_two_tabs_distinguish_deletion_from_a_choice(self):
        c = self.chrome
        main = c.session_id
        target = c.call("Target.createTarget", {"url": "about:blank"})["targetId"]
        try:
            c.session_id = c.call("Target.attachToTarget", {"targetId": target, "flatten": True})["sessionId"]
            c.call("Network.enable")
            c.call("Network.setBlockedURLs", {"urls": ["https://*"]})
            c.navigate(self.base + "/", 1280, 812)
            peer = c.session_id
            c.evaluate("fixtureDecide('denied')")
            c.session_id = main
            c.navigate(self.base + "/doc/", 1280, 812)
            c.evaluate("""window.ack = '';
              addEventListener('storage', e => { if (e.key === 'test-ack') window.ack = e.newValue; })""")

            def change(operation, expected):
                # A native storage event after the action is a FIFO barrier.
                token = str(c.next_id)
                c.session_id = peer
                c.evaluate(operation + "; localStorage.setItem('test-ack','" + token + "')")
                c.session_id = main
                CORE.wait_for_condition(lambda: CORE.assert_true(c.evaluate("window.ack") == token,
                                        "waiting for peer storage event"), "storage event")
                state = c.evaluate("""({loads:document.querySelectorAll('script[src^="https://hm.baidu.com/hm.js"]').length,
                  commands:window._hmt || [],
                  refusal:localStorage.getItem('tour.baiduAnalyticsRefused')})""")
                self.assertEqual(state, expected, operation)

            clear = "document.querySelector('button[data-project-privacy-revoke]').click()"
            resume = [["_trackPageDuration"], ["_setAutoTracking", True]]
            commands = []
            for loaded in (0, 1):
                stopped = dict(loads=loaded, commands=commands, refusal="1")
                change("localStorage.setItem('other','x');localStorage.removeItem('other')", stopped)
                change("localStorage.removeItem('tour.baiduAnalyticsRefused')", stopped)
                change("localStorage.clear()", stopped)
                if loaded:
                    commands.extend(resume)
                change(clear, dict(loads=1, commands=commands, refusal="0"))
                change("fixtureDecide('granted')", dict(loads=1, commands=commands, refusal="0"))
                change(clear, dict(loads=1, commands=commands, refusal="0"))
                commands.append(["_setAutoTracking", False])
                change("fixtureDecide('denied')", dict(loads=1, commands=commands, refusal="1"))
            change("fixtureDecide('granted')", dict(loads=1, commands=commands + resume, refusal="0"))
        finally:
            c.session_id = main
            c.call("Target.closeTarget", {"targetId": target})


if __name__ == "__main__":
    unittest.main(verbosity=2)
