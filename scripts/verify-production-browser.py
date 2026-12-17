#!/usr/bin/env python3
"""Production Chrome adapter using the carried Preview plan and checks."""
import argparse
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
    if content["asset_policy"] != "same-origin":
        return
    # CDP also observes intermediate redirect requests and child frames.
    shared_prefix = shared_origin.rstrip("/") + "/"
    for url in chrome.network_urls():
        parsed = CORE.urllib.parse.urlsplit(url)
        if url.startswith(shared_prefix) or (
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

def site_analytics_request(params, origin, frame_id):
    """Recognize the project page's injected analytics, independently of ads."""
    if not frame_id or params.get("frameId") != frame_id:
        return None
    parse = CORE.urllib.parse
    document = parse.urlsplit(params.get("documentURL", ""))
    if f"{document.scheme}://{document.netloc}" != origin.rstrip("/"):
        return None
    request = params.get("request", {})
    url = parse.urlsplit(request.get("url", ""))
    if url.scheme != "https" or url.fragment:
        return None
    initiator = params.get("initiator", {})
    frames = initiator.get("stack", {}).get("callFrames", [])
    caller = parse.urlsplit(frames[0].get("url", "") if frames else "")
    from_script = initiator.get("type") == "script"
    from_page_parser = initiator.get("type") == "parser" and parse.urlsplit(initiator.get("url", "")) == document
    shape = (request.get("method"), params.get("type"), url.path)
    if url.netloc == "hm.baidu.com":
        if shape == ("GET", "Script", "/hm.js") and from_script and caller == document and re.fullmatch(r"[a-f0-9]{32}", url.query):
            return "Baidu Analytics"
        if shape == ("GET", "Image", "/hm.gif") and from_page_parser and re.fullmatch(
                r"[a-f0-9]{32}", " ".join(parse.parse_qs(url.query, keep_blank_values=True).get("si", []))):
            return "Baidu Analytics"
    if (url.netloc == "www.googletagmanager.com" and shape == ("GET", "Script", "/gtag/js") and
            from_page_parser and re.fullmatch(r"id=G-[A-Z0-9]+", url.query)):
        return "Google Analytics 4"
    if (url.netloc == "analytics.google.com" and shape == ("POST", "Fetch", "/g/collect") and from_script and
            caller.scheme == "https" and caller.netloc == "www.googletagmanager.com" and caller.path == "/gtag/js" and
            re.fullmatch(r"id=G-[A-Z0-9]+", caller.query) and
            parse.parse_qs(url.query, keep_blank_values=True).get("tid") == [caller.query[3:]]):
        return "Google Analytics 4"
    return None

def site_ad_auxiliary_request(params):
    request = params.get("request", {})
    url = CORE.urllib.parse.urlsplit(request.get("url", ""))
    if url.scheme != "https":
        return None
    shape = (request.get("method"), params.get("type"))
    if url.netloc == "fundingchoicesmessages.google.com":
        if (shape == ("POST", "XHR") and re.fullmatch(r"/el/[\w=-]+", url.path, re.ASCII) or
                shape == ("GET", "Script") and re.fullmatch(r"/(?:f/[\w=-]+|i/pub-[0-9]+)", url.path, re.ASCII)):
            return "Funding Choices"
    if (url.netloc == "fonts.gstatic.com" and shape == ("GET", "Font") and
            re.fullmatch(r"/s/googlesymbols/v[0-9]+/[A-Za-z0-9_-]+\.woff2", url.path)):
        return "Google Symbols"
    return None

def acceptance(base,locale,profile,shared,proxy_server=None,info=None):
    if info is None: raise BrowserFailure("sealed --release-dir contract required; no Tour-only alternate verifier")
    plan=info["browser_plan"]
    if plan["locale"]!=locale or plan["canonical_routes"]!=info["content"]["canonical_routes"]:
        raise BrowserFailure("Production/Preview plan route drift")
    profile=dict(profile); profile["shared_assets_policy"]=info["content"]["asset_policy"]
    class CheckedChrome(CORE.Chrome):
        def allows_browser_diagnostic(self, event):
            return is_unload_diagnostic(event["params"]["entry"], lambda url: re.fullmatch(
                r"https://hm\.baidu\.com/hm\.js\?[0-9a-f]{32}", url))

        def __init__(self,*args,**kwargs):
            self.reported_auxiliary_requests = set()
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
                self.evaluate("true",check="flush production browser errors")
                SITE.assert_browser_events(self,base)
                assert_asset_policy(self,info)
            return super().navigate(url,width,height)
        def close(self):
            try:
                if sys.exc_info()[0] is None:
                    self.evaluate("true",check="flush final production errors")
                    SITE.assert_browser_events(self,base); assert_asset_policy(self,info)
                    assert_asset_requests(self,info["content"],shared["shared_assets_public_origin"])
            finally: super().close()

        def optional_site_request(self, params):
            return site_analytics_request(params, base, self.current_navigation.get("frameId"))

        def report_optional_site_request(self, request_id, service, outcome):
            key = (request_id, outcome)
            if key not in self.reported_auxiliary_requests:
                route = CORE.urllib.parse.urlsplit(self.current_navigation["requested_url"]).path
                print(f"[production-browser] auxiliary network diagnostic: route={route} "
                      f"request={request_id} service={service} outcome={outcome}", flush=True)
                self.reported_auxiliary_requests.add(key)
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

        def optional_site_request(self, params):
            analytics = super().optional_site_request(params)
            if analytics:
                return analytics
            if self.site_ads_enabled():
                return site_ad_auxiliary_request(params)
            return None

    chrome=SiteChrome(proxy_server=proxy_server)
    try:
        SITE.site_browser_acceptance(chrome,base,profile,plan,playground_origin=shared["playground_public_origin"])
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
