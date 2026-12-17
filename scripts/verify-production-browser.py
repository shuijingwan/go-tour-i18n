#!/usr/bin/env python3
"""Production Chrome adapter using the carried Preview plan and checks."""
import argparse
import hashlib
import importlib.util
import pathlib
import re
import sys
ROOT=pathlib.Path(__file__).resolve().parent.parent
def load(name,path):
    spec=importlib.util.spec_from_file_location(name,path)
    value=importlib.util.module_from_spec(spec); spec.loader.exec_module(value); return value
CORE=load("browser_acceptance_production",ROOT/"scripts/browser_acceptance.py")
SITE=load("production_carried_site_checks",ROOT/"scripts/verify-preview-browser.py")
IDENTITY=load("production_identity_browser",ROOT/"scripts/production-identity.py")
CONTRACT=load("production_browser_release_contract",ROOT/"scripts/release_contract.py")
BrowserFailure=CORE.BrowserFailure
browser_ad_gate=CORE.browser_ad_gate

def parse_proxy_server(value):
    parsed=CORE.urllib.parse.urlsplit(value)
    if parsed.scheme!="socks5" or not parsed.hostname or parsed.port is None or not 1<=parsed.port<=65535 or parsed.username or parsed.password or parsed.path or parsed.query or parsed.fragment:
        raise ValueError("proxy must be socks5://<host>:<port>")
    return value

def assert_asset_requests(chrome,content,shared_origin):
    # CDP also observes intermediate redirect requests and child frames.
    shared_prefix = shared_origin.rstrip("/") + "/"
    for url in chrome.network_urls():
        parsed = CORE.urllib.parse.urlsplit(url)
        if (content["asset_policy"] == "same-origin" and url.startswith(shared_prefix)) or (
                CORE.urllib.parse.unquote(parsed.path).lstrip("/") in content["shared_assets"]
                and parsed.scheme + "://" + parsed.netloc != content["asset_origin"]):
            raise BrowserFailure("project static asset requested from wrong origin: " + url)


def assert_asset_policy(chrome,info):
    content = info["content"]
    paths=CORE.json.dumps(list(content["shared_assets"]))
    origin=CORE.json.dumps(content["asset_origin"])
    result=chrome.evaluate("""(() => {const paths=new Set(%s),origin=%s;
      return performance.getEntriesByType('resource').filter(e=>paths.has(new URL(e.name).pathname.slice(1)))
        .every(e=>new URL(e.name).origin===origin)})()"""%(paths,origin),check="exact shared asset hostname policy")
    CORE.assert_true(result,"shared asset requested from wrong origin")

ADSENSE_LIDAR = "https://pagead2.googlesyndication.com/pagead/js/lidar.js?fcd=true"

def is_unload_diagnostic(entry, script_matches):
    url = entry.get("url", "")
    if (entry.get("source") != "violation" or entry.get("level") != "error" or
            entry.get("text") != "Permissions policy violation: unload is not allowed in this document." or
            not script_matches(url)):
        return False
    # The browser still denies the listener. Require complete attribution to one script.
    stack = entry.get("stackTrace", {})
    frames = stack.get("callFrames", [])
    return bool(frames) and not (stack.get("parent") or stack.get("parentId")) and all(
        frame.get("url") == url for frame in frames)

def declared_browser_assets(base, plan, content):
    """Read authored dependencies from the carried Site plan and bound Tour shell."""
    tour_path = "tour/template/index.tmpl"
    tour = (ROOT / "_content" / tour_path).read_bytes()
    if hashlib.sha256(tour).hexdigest() != content["files"].get(tour_path):
        raise BrowserFailure("Tour shell differs from the sealed dependency source")
    documents = [("/tour/", tour.decode()), *((page["route"], page["html"]) for page in plan["pages"])]
    assets, stylesheets = set(), set()
    for route, document in documents:
        page_url = CORE.urllib.parse.urljoin(base, route)
        structure = SITE.structure(document)
        assets.update(CORE.urllib.parse.urljoin(page_url, url) for url in structure.assets)
        stylesheets.update(CORE.urllib.parse.urljoin(page_url, url) for url in structure.stylesheets)
    return assets, stylesheets


def origin_and_path(url):
    parsed = CORE.urllib.parse.urlsplit(url)
    scheme = {"ws": "http", "wss": "https"}.get(parsed.scheme, parsed.scheme)
    return (f"{scheme}://{parsed.netloc}", CORE.urllib.parse.unquote(parsed.path))


def is_adsense_loader(url):
    return origin_and_path(url) == ("https://pagead2.googlesyndication.com", "/pagead/js/adsbygoogle.js")


def verify_site_ad_integration(chrome, enabled):
    ads = chrome.evaluate("""(() => ({
      loader:[...document.scripts].some(s=>s.src&&new URL(s.src).origin==='https://pagead2.googlesyndication.com'&&
        new URL(s.src).pathname==='/pagead/js/adsbygoogle.js'),
      slot:!!document.querySelector('ins.adsbygoogle')
    }))()""", check="Site advertising integration")
    requests = chrome.network_urls()
    loader = any(is_adsense_loader(url) for url in requests)
    opportunity = any(origin_and_path(url) == ("https://googleads.g.doubleclick.net", "/pagead/ads") for url in requests)
    passed = ads["loader"] and loader if enabled else not (ads["loader"] or ads["slot"] or loader or opportunity)
    CORE.assert_true(passed, f"Site advertising integration mismatch: route={chrome.current_route} enabled={enabled}")


def acceptance(base,locale,profile,shared,proxy_server=None,info=None):
    if info is None: raise BrowserFailure("sealed --release-dir contract required; no Tour-only alternate verifier")
    plan=info["browser_plan"]
    if plan["locale"]!=locale or plan["canonical_routes"]!=info["content"]["canonical_routes"]:
        raise BrowserFailure("Production/Preview plan route drift")
    content = info["content"]
    profile=dict(profile); profile["shared_assets_policy"]=content["asset_policy"]
    assets, stylesheets = declared_browser_assets(base, plan, content)
    site_origin, asset_origin, playground = base.rstrip("/"), content["asset_origin"], shared["playground_public_origin"]
    inventory = content["shared_assets"]
    routes = set(content["canonical_routes"]) | content.get("aliases", {}).keys()
    files = content["files"]

    class CheckedChrome(CORE.Chrome):
        def allows_browser_diagnostic(self, event):
            return is_unload_diagnostic(event["params"]["entry"], lambda url: re.fullmatch(
                r"https://hm\.baidu\.com/hm\.js\?[0-9a-f]{32}", url))

        def __init__(self,*args,**kwargs):
            super().__init__(*args,**kwargs); self.call("Log.enable")
            owner=self
            class Events(list):
                def clear(self):
                    SITE.assert_browser_events(owner,base)
                    assert_asset_requests(owner,info["content"],shared["shared_assets_public_origin"])
                    super().clear()
            self.events=Events(self.events)
        def navigate(self,url,width,height):
            if self.current_route!="about:blank":
                self.verify_completed_navigation()
            return super().navigate(url,width,height)
        def close(self):
            try:
                if sys.exc_info()[0] is None:
                    self.verify_completed_navigation()
                    assert_asset_requests(self,info["content"],shared["shared_assets_public_origin"])
            finally: super().close()

        def required_network_request(self, url, params):
            origin, path = origin_and_path(url)
            resource_type = params.get("type")
            own_document = origin_and_path(params.get("documentURL", ""))[0] == site_origin
            return ((origin == site_origin and (own_document or resource_type == "WebSocket" or
                     path in routes or path.lstrip("/") in files or
                     path.startswith(("/_/site-runtime/", "/tour/lesson/", "/socket")) or
                     path in ("/tour/script.js", "/tour/footer.html", "/_/compile", "/_/fmt"))) or
                    (origin == asset_origin and path.lstrip("/") in inventory) or
                    (origin == playground and path in ("/compile", "/fmt")) or
                    url in assets or
                    (resource_type in ("Font", "Image", "Stylesheet") and params.get("initiator", {}).get("url") in stylesheets) or
                    (resource_type in (None, "Script") and is_adsense_loader(url)))

        def verify_completed_navigation(self):
            if self.current_route != "about:blank":
                SITE.settle_site_page(self, base, require_main=not self.current_route.startswith("/tour/"))
            assert_asset_policy(self, info)

    original=CORE.Chrome; CORE.Chrome=CheckedChrome
    try: policy=CORE.acceptance(base,locale,profile,shared,proxy_server=proxy_server,site_plan=plan)
    finally: CORE.Chrome=original

    class SiteChrome(CheckedChrome):
        def site_ads_enabled(self):
            # Use the navigation whose events are being inspected.
            route = CORE.urllib.parse.urlsplit(self.current_navigation["requested_url"]).path
            return (policy["advertising"] in ("go-local", "standard") and
                    (route == "/learn/" or route.startswith(
                        ("/doc/tutorial/", "/doc/database/", "/doc/modules/", "/doc/security/"))))

        def allows_browser_diagnostic(self, event):
            if super().allows_browser_diagnostic(event):
                return True
            if not is_unload_diagnostic(event["params"]["entry"], lambda url: url == ADSENSE_LIDAR):
                return False
            session = event.get("sessionId")
            if not session or not self.site_ads_enabled():
                return False
            # A stack URL can be supplied by JavaScript. Require the exact
            # HTTPS Script response in the same DevTools target as the log.
            for observed in self.events:
                if observed is event:
                    break
                if observed.get("method") == "Network.responseReceived" and observed.get("sessionId") == session:
                    params = observed["params"]
                    response = params["response"]
                    if (params.get("type") == "Script" and response.get("url") == ADSENSE_LIDAR and
                            response.get("status") in (200, 304)):
                        return True
            return False

    chrome=SiteChrome(proxy_server=proxy_server)
    try:
        SITE.site_browser_acceptance(chrome,base,profile,plan,
                                     shared_chrome_check=lambda c: verify_site_ad_integration(c,c.site_ads_enabled()),
                                     playground_origin=playground)
        assert_asset_policy(chrome,info)
    finally: chrome.close()

def main():
    parser=argparse.ArgumentParser()
    parser.add_argument("base"); parser.add_argument("locale")
    parser.add_argument("--release-dir",required=True); parser.add_argument("--proxy-server",type=parse_proxy_server)
    args=parser.parse_args()
    try:
        identity=IDENTITY.load_identity(ROOT/"production/identity.json")
        profile=next(p for p in identity["locales"] if p["locale"]==args.locale)
        if args.base!=profile["production_public_url"]: raise BrowserFailure("public hostname/HTTPS identity mismatch")
        info=CONTRACT.load(args.release_dir,current=True)
        if info["locale"]!=args.locale: raise BrowserFailure("release locale mismatch")
        CONTRACT.shared_freshness(info,identity["shared"])
        acceptance(args.base,args.locale,profile,identity["shared"],args.proxy_server,info)
    except (RuntimeError,OSError,ValueError,KeyError,TypeError,StopIteration) as exc:
        print("[production-browser] FAILED: "+str(exc),file=sys.stderr); return 1
    print("PRODUCTION BROWSER ACCEPTANCE: PASS (sealed Site plan + Tour + asset policy)")
    return 0
if __name__=="__main__": raise SystemExit(main())
