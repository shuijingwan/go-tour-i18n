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


def assert_asset_policy(chrome, info, shared_origin, *, require_loaded=False):
    content = info["content"]
    assert_asset_requests(chrome, content, shared_origin)
    if not require_loaded:
        return
    navigation = chrome.current_navigation
    if not (chrome.session_id and navigation.get("frameId") and navigation.get("loaderId")):
        raise BrowserFailure("missing current-document identity for shared assets")
    requested, completed = {}, set()
    for event in chrome.events:
        if event.get("sessionId") != chrome.session_id:
            continue
        params = event.get("params", {})
        request_id = params.get("requestId")
        method = event.get("method")
        if method == "Network.loadingFinished":
            completed.add(request_id)
        if (params.get("frameId") != navigation.get("frameId") or
                params.get("loaderId") != navigation.get("loaderId")):
            continue
        if method == "Network.requestWillBeSent":
            requested[request_id] = params["request"]["url"]
    for event in chrome.events:
        if event.get("method") != "Network.responseReceived" or event.get("sessionId") != chrome.session_id:
            continue
        params = event["params"]
        response, request_id = params["response"], params.get("requestId")
        url = response.get("url")
        origin, path = origin_and_path(url or "")
        status = response.get("status", 0)
        if (params.get("frameId") == navigation.get("frameId") and params.get("loaderId") == navigation.get("loaderId") and
                request_id in completed and requested.get(request_id) == url and
                origin == content["asset_origin"] and path.lstrip("/") in content["shared_assets"] and
                (200 <= status < 300 or status == 304)):
            return
    raise BrowserFailure("no completed current-document shared asset from sealed inventory")

ADSENSE_RUM = "https://pagead2.googlesyndication.com/pagead/js/rum.js?fcd=true"
ADSENSE_LIDAR = "https://pagead2.googlesyndication.com/pagead/js/lidar.js?fcd=true"
CMP_PROBE_SCRIPT = re.compile(r"https://pagead2\.googlesyndication\.com/pagead/(?:js/)?[A-Za-z0-9_]+\.js\?fcd=true")
CMP_ENTRY = re.compile(r"https://fundingchoicesmessages\.google\.com/i/pub-[0-9]+\?ers=1")
CMP_MODULE = re.compile(r"https://fundingchoicesmessages\.google\.com/f/[^/?#]+\?fccs=[^&#]+")
CMP_SOURCE_PREFIX = "/_/mss/boq-content-ads-contributor/_/js/"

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

def standalone_cmp_probe_evidence(chrome, events, navigation=None):
    """Prove the parser-inserted CMP → kernel → detection module → probe chain."""
    if navigation is None:
        navigation = getattr(chrome, "current_navigation", {})
    session = getattr(chrome, "session_id", None)
    frame, loader = navigation.get("frameId"), navigation.get("loaderId")
    requested = navigation.get("requested_url")
    if not (session and frame and loader and requested):
        return set(), set(), set()
    requests, kernels, detectors = {}, {}, {}
    entry_urls, module_urls, probe_urls = set(), set(), set()
    initiated, probes, lidar_scripts = set(), set(), set()

    def initiated_by(params, scripts):
        initiator = params.get("initiator", {})
        frames = initiator.get("stack", {}).get("callFrames", [])
        return (initiator.get("type") == "script" and frames and
                scripts.get(frames[0].get("scriptId")) == frames[0].get("url") and
                frames[0].get("scriptId") in scripts)

    for event in events:
        if event.get("sessionId") != session:
            continue
        method, params = event.get("method"), event.get("params", {})
        if method == "Debugger.scriptParsed":
            context = params.get("executionContextAuxData", {})
            if context.get("frameId") != frame or context.get("isDefault") is not True:
                continue
            url, source = params.get("url", ""), params.get("embedderName", "")
            if source in entry_urls and url.startswith(CMP_SOURCE_PREFIX) and url.endswith("/m=kernel_loader,loader_js_executable"):
                kernels[params["scriptId"]] = url
            elif source in module_urls and url.startswith(CMP_SOURCE_PREFIX) and url.endswith("/m=ad_blocking_detection_executable"):
                detectors[params["scriptId"]] = url
            elif url == source == ADSENSE_LIDAR and url in probe_urls and not params.get("hasSourceURL"):
                lidar_scripts.add(params["scriptId"])
            continue
        if params.get("frameId") != frame or params.get("loaderId") != loader or params.get("type") != "Script":
            continue
        if method == "Network.requestWillBeSent":
            if params.get("redirectResponse") or origin_and_path(params.get("documentURL", ""))[0] != origin_and_path(requested)[0]:
                requests.pop(params["requestId"], None)
                continue
            url = params["request"]["url"]
            initiator = params.get("initiator", {})
            role = None
            if (CMP_ENTRY.fullmatch(url) and params.get("documentURL") == requested and
                    initiator.get("type") == "parser" and initiator.get("url") == requested):
                role = "entry"
            elif CMP_MODULE.fullmatch(url) and initiated_by(params, kernels):
                role = "module"
            elif CMP_PROBE_SCRIPT.fullmatch(url) and initiated_by(params, detectors):
                role = "probe"
                initiated.add(id(event))
            requests[params["requestId"]] = (event, url, role)
        elif method == "Network.responseReceived":
            request = requests.get(params.get("requestId"))
            response = params["response"]
            if not request or response.get("url") != request[1] or response.get("status") not in (200, 304):
                continue
            event_request, url, role = request
            if role == "entry":
                entry_urls.add(url)
            elif role == "module":
                module_urls.add(url)
            elif role == "probe":
                probes.add(id(event_request))
                probe_urls.add(url)
    return initiated, probes, lidar_scripts

def main_document_event(chrome, navigation, event):
    params = event.get("params", {})
    return (navigation.get("frameId") and navigation.get("loaderId") and
            event.get("sessionId") == getattr(chrome, "session_id", None) and
            params.get("frameId") == navigation["frameId"] and
            params.get("loaderId") == navigation["loaderId"])

def navigation_commit(chrome, navigation, event):
    return (navigation.get("loaderId") and navigation.get("frameId") and
            event.get("method") == "Page.frameNavigated" and
            event.get("sessionId") == getattr(chrome, "session_id", None) and
            event["params"]["frame"].get("id") == navigation["frameId"] and
            event["params"]["frame"].get("loaderId") == navigation["loaderId"])

def committed_navigation(chrome, navigation, events):
    return any(navigation_commit(chrome, navigation, event) for event in events)

def advertising_requests(events, probes):
    return [event["params"]["request"] for event in events
            if event.get("method") == "Network.requestWillBeSent" and id(event) not in probes]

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


def external_https_upgrade(href, project_domains):
    """Only an absolute HTTP anchor with an unambiguous external DNS authority."""
    if (not href.startswith("http://") or not href.isprintable() or href.count("#") > 1
            or re.search(r'[\s\\<>"{}|^\x60]|%(?![0-9A-Fa-f]{2})|%(?:[01][0-9A-Fa-f]|7[Ff])', href)):
        return None
    try:
        url = CORE.urllib.parse.urlsplit(href)
    except ValueError:
        return None
    # Browsers collapse these path segments, including escaped dots.
    if re.search(r"/(?:\.|%2[eE]){1,2}(?:/|$)", url.path):
        return None
    # Check the entire authority, not just .hostname (which omits userinfo
    # and ports). Keep the original spelling, escapes and empty delimiters.
    host, colon, port = url.netloc.partition(":")
    if colon and (not re.fullmatch(r"[1-9][0-9]{0,4}", port) or int(port) > 65535):
        return None
    label = r"[A-Za-z0-9](?:[A-Za-z0-9-]{0,61}[A-Za-z0-9])?"
    if len(host) > 253 or not re.fullmatch(r"(?:" + label + r"\.)+[A-Za-z]{2,63}", host):
        return None
    host = host.lower()
    if any(host == domain or host.endswith("." + domain) for domain in project_domains):
        return None
    return "https:" + href[len("http:"):]


def verify_site_ad_integration(chrome, enabled):
    ads = chrome.evaluate("""(() => ({
      loader:[...document.scripts].some(s=>s.src&&new URL(s.src).origin==='https://pagead2.googlesyndication.com'&&
        new URL(s.src).pathname==='/pagead/js/adsbygoogle.js'),
      slot:!!document.querySelector('ins.adsbygoogle')
    }))()""", check="Site advertising integration")
    requests = [request["url"] for request in chrome.advertising_requests()]
    loader = any(is_adsense_loader(url) for url in requests)
    opportunity = any(origin_and_path(url) == ("https://googleads.g.doubleclick.net", "/pagead/ads") for url in requests)
    passed = ads["loader"] and loader if enabled else not (ads["loader"] or ads["slot"] or loader or opportunity)
    CORE.assert_true(passed, f"Site advertising integration mismatch: route={chrome.current_route} enabled={enabled} "
                     f"dom_loader={ads['loader']} slot={ads['slot']} network_loader={loader} opportunity={opportunity}")


def acceptance(base,locale,profile,shared,proxy_server=None,info=None):
    if info is None: raise BrowserFailure("sealed --release-dir contract required; no Tour-only alternate verifier")
    plan=info["browser_plan"]
    if plan["locale"]!=locale or plan["canonical_routes"]!=info["content"]["canonical_routes"]:
        raise BrowserFailure("Production/Preview plan route drift")
    content = info["content"]
    assets, stylesheets = declared_browser_assets(base, plan, content)
    site_origin, asset_origin, playground = base.rstrip("/"), content["asset_origin"], shared["playground_public_origin"]
    project_domains = {CORE.urllib.parse.urlsplit(origin).hostname for origin in
                       (base, asset_origin, shared["shared_assets_public_origin"], playground)}
    project_domains.update((shared["cloudflare_zone_name"], shared["edgeone_zone_name"]))
    inventory = content["shared_assets"]
    routes = set(content["canonical_routes"]) | content.get("aliases", {}).keys()
    files = content["files"]

    class CheckedChrome(CORE.Chrome):
        def page_ads_enabled(self, navigation):
            return getattr(self, "tour_ads_enabled", False)

        def previous_document_retired(self):
            previous = self.previous_navigation
            current = getattr(self, "current_navigation", {})
            return bool(previous and previous.get("loaderId") != current.get("loaderId") and
                        previous.get("frameId") == current.get("frameId") and
                        committed_navigation(self, current, self.events))

        def document_events(self, events):
            if self.previous_document_retired():
                return self.previous_events + list(events)
            return events

        def document_owners(self, events):
            main_frame = getattr(self, "current_navigation", {}).get("frameId")
            frames, requests, scripts = {}, {}, {}
            # Frame IDs survive cross-process swaps. Bind child frames to
            # their parent's document at attachment, using the two observed
            # main-document commits. Keep the ownership of detached frames
            # for late network events during this handoff.
            for event in self.document_events(events):
                method, params = event.get("method"), event.get("params", {})
                if method == "Page.frameNavigated":
                    frame = params["frame"]
                    if frame["id"] == main_frame and event.get("sessionId") == self.session_id:
                        frames[main_frame] = frame.get("loaderId")
                    elif frame.get("parentId") in frames:
                        frames.setdefault(frame["id"], frames[frame["parentId"]])
                elif method == "Page.frameAttached" and params.get("parentFrameId") in frames:
                    frames[params["frameId"]] = frames[params["parentFrameId"]]
                elif method == "Network.requestWillBeSent":
                    frame, request_id = params.get("frameId"), params["requestId"]
                    owner = params.get("loaderId") if frame == main_frame and event.get("sessionId") == self.session_id else frames.get(frame)
                    if request_id in requests and requests[request_id] != owner:
                        owner = None
                    requests[request_id] = owner
                elif method == "Debugger.scriptParsed":
                    frame = params.get("executionContextAuxData", {}).get("frameId")
                    scripts[(event.get("sessionId"), params.get("scriptId"))] = (
                        frames.get(frame), params.get("url"), params.get("embedderName"))
            return requests, scripts

        def retired_document_request_ids(self):
            if not self.previous_document_retired():
                return set()
            requests, _ = self.document_owners(self.events)
            return {request_id for request_id, owner in requests.items()
                    if owner == self.previous_navigation["loaderId"]}

        def previous_document_events(self, events):
            previous = list(self.previous_events)
            committed = False
            for event in events:
                if navigation_commit(self, self.current_navigation, event):
                    committed = True
                if not committed or main_document_event(self, self.previous_navigation, event):
                    previous.append(event)
            return previous

        def retired_ad_requests(self):
            retired = self.retired_document_request_ids()
            if not retired:
                return retired
            previous = self.previous_navigation
            if not self.page_ads_enabled(previous):
                initiated, _, _ = standalone_cmp_probe_evidence(
                    self, self.previous_document_events(self.events), previous)
                for event in self.events:
                    if (event.get("method") != "Network.requestWillBeSent" or
                            event["params"]["requestId"] not in retired):
                        continue
                    request = event["params"]["request"]
                    # The previous document has been retired. Its unfinished
                    # CMP probe is attributable by initiation, while a real
                    # advertising request on that no-ad page still fails.
                    if (CORE.is_course_ad_resource(request) or
                            CORE.is_tour_ad_request(request) and id(event) not in initiated):
                        raise BrowserFailure("unexpected advertising request from previous document: " + previous["requested_url"])
            return retired

        def rum_failure_evidence(self, index):
            """Explain a blocked console error. Attribution never proves harmlessness."""
            event = self.events[index]
            p = event["params"]
            stack = p.get("stackTrace", {})
            frames = stack.get("callFrames", [])
            if p.get("type") != "error" or not any(f.get("url") == ADSENSE_RUM for f in frames):
                return None
            session = event.get("sessionId")
            evidence = {"session": session, "context": p.get("executionContextId"), "cmp_probe": False}
            sid = frames[0].get("scriptId")
            if (not session or session != self.session_id or not sid or not evidence["context"] or
                    "parent" in stack or "parentId" in stack or
                    not all(f.get("url") == ADSENSE_RUM and f.get("scriptId") == sid for f in frames)):
                return evidence
            prior = self.events[:index]
            events = self.document_events(prior)
            parsed = [i for i, e in enumerate(events) if e.get("method") == "Debugger.scriptParsed"
                      and e.get("sessionId") == session and e["params"].get("scriptId") == sid]
            if len(parsed) != 1:
                return evidence
            script = events[parsed[0]]["params"]
            context = script.get("executionContextAuxData", {})
            _, scripts = self.document_owners(prior)
            owner, url, source = scripts[(session, sid)]
            nav = self.current_navigation
            if self.previous_document_retired() and owner == self.previous_navigation["loaderId"]:
                nav = self.previous_navigation
            before = events[:parsed[0]]
            committed = any(navigation_commit(self, nav, e) and
                            e["params"]["frame"].get("url") == nav.get("requested_url") for e in before)
            if (not owner or owner != nav.get("loaderId") or not committed
                    or not (url == source == ADSENSE_RUM) or script.get("hasSourceURL")
                    or context.get("frameId") != nav.get("frameId") or context.get("isDefault") is not True
                    or script.get("executionContextId") != evidence["context"]):
                return evidence
            evidence.update(script=sid, frame=nav["frameId"], loader=owner, ads_eligible=self.page_ads_enabled(nav),
                            document=CORE.urllib.parse.urlsplit(nav["requested_url"]).path)
            # A URL may have multiple initiators. Never attribute a different
            # script's response to this call, even across a navigation.
            requests = [i for i, e in enumerate(before) if e.get("method") == "Network.requestWillBeSent"
                        and main_document_event(self, nav, e) and e["params"].get("type") == "Script"
                        and e["params"]["request"].get("url") == url]
            if len(requests) != 1:
                return evidence
            request = before[requests[0]]
            rid = request["params"]["requestId"]
            evidence.update(request=rid, initiator=request["params"].get("initiator", {}).get("type"))
            for e in before[requests[0] + 1:]:
                if e.get("sessionId") != session or e.get("params", {}).get("requestId") != rid:
                    continue
                if e["method"] in ("Network.loadingFailed", "Network.requestWillBeSent"):
                    return evidence
                if (e["method"] == "Network.responseReceived" and main_document_event(self, nav, e)
                        and e["params"].get("type") == "Script" and e["params"]["response"].get("url") == url):
                    evidence["http_status"] = e["params"]["response"]["status"]
            _, probes, _ = standalone_cmp_probe_evidence(self, before, nav)
            evidence["cmp_probe"] = id(request) in probes
            return evidence

        def allows_browser_diagnostic(self, event):
            entry = event["params"]["entry"]
            if is_unload_diagnostic(entry, lambda url: re.fullmatch(
                    r"https://hm\.baidu\.com/hm\.js\?[0-9a-f]{32}", url)):
                return True
            if (event.get("sessionId") != getattr(self, "session_id", None) or
                    not is_unload_diagnostic(entry, lambda url: url == ADSENSE_LIDAR)):
                return False
            prior = []
            for observed in self.events:
                if observed is event:
                    break
                prior.append(observed)
            else:
                return False
            _, _, scripts = standalone_cmp_probe_evidence(self, prior)
            frames = entry["stackTrace"]["callFrames"]
            if all(frame.get("scriptId") in scripts for frame in frames):
                return not any(CORE.is_tour_ad_request(request) or CORE.is_course_ad_resource(request)
                               for request in self.advertising_requests())
            self.retired_ad_requests()
            if self.previous_document_retired():
                previous = self.previous_navigation
                events = self.previous_document_events(prior)
                _, probes, scripts = standalone_cmp_probe_evidence(self, events, previous)
                if all(frame.get("scriptId") in scripts for frame in frames):
                    requests = advertising_requests(
                        [e for e in events if main_document_event(self, previous, e)], probes)
                    return not any(CORE.is_tour_ad_request(request) or CORE.is_course_ad_resource(request)
                                   for request in requests)
            return False

        def advertising_requests(self):
            retired = self.retired_ad_requests()
            _, probes, _ = standalone_cmp_probe_evidence(self, self.events)
            events = [event for event in self.events if event.get("params", {}).get("requestId") not in retired]
            return advertising_requests(events, probes)

        def __init__(self,*args,**kwargs):
            super().__init__(*args,**kwargs); self.call("Log.enable")
            self.call("Debugger.enable")
            self.previous_navigation, self.previous_events = {}, []
            owner=self
            class Events(list):
                def clear(self):
                    SITE.assert_browser_events(owner,base)
                    assert_asset_requests(owner,info["content"],shared["shared_assets_public_origin"])
                    owner.retired_ad_requests()
                    previous = getattr(owner, "current_navigation", {})
                    owner.previous_navigation = dict(previous) if committed_navigation(owner, previous, self) else {}
                    owner.previous_events = list(self) if owner.previous_navigation else []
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
            finally:
                try:
                    if sys.exc_info()[0] is not None:
                        for index, event in enumerate(self.events):
                            if event.get("method") == "Runtime.consoleAPICalled":
                                evidence = self.rum_failure_evidence(index)
                                if evidence:
                                    print("[production-browser] blocked RUM console evidence:", evidence, file=sys.stderr)
                except (KeyError, TypeError, AttributeError, ValueError) as error:
                    # Never mask the original blocking event with a diagnostic failure.
                    print("[production-browser] RUM evidence unavailable:", type(error).__name__, file=sys.stderr)
                finally:
                    super().close()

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
            self.retired_ad_requests()
            assert_asset_policy(self, info, shared["shared_assets_public_origin"])

    original=CORE.Chrome; CORE.Chrome=CheckedChrome
    try: policy=CORE.acceptance(base,locale,profile,shared,proxy_server=proxy_server,site_plan=plan,
                                editor_asset_check=lambda chrome: assert_asset_policy(
                                    chrome, info, shared["shared_assets_public_origin"], require_loaded=True))
    finally: CORE.Chrome=original

    class SiteChrome(CheckedChrome):
        def page_ads_enabled(self, navigation):
            route = CORE.urllib.parse.urlsplit(navigation["requested_url"]).path
            return (policy["advertising"] in ("go-local", "standard") and
                    (route == "/learn/" or route.startswith(
                        ("/doc/tutorial/", "/doc/database/", "/doc/modules/", "/doc/security/"))))

        def allows_browser_diagnostic(self, event):
            if super().allows_browser_diagnostic(event):
                return True
            if not is_unload_diagnostic(event["params"]["entry"], lambda url: url == ADSENSE_LIDAR):
                return False
            session = event.get("sessionId")
            if not session:
                return False
            # A stack URL can be supplied by JavaScript. Require the exact
            # HTTPS Script response in the same DevTools target and proven
            # document as the log, including a previous eligible document.
            prior = []
            for observed in self.events:
                if observed is event:
                    break
                prior.append(observed)
            else:
                return False
            requests, scripts = self.document_owners(prior)
            navigations = {self.current_navigation.get("loaderId"): self.current_navigation}
            if self.previous_document_retired():
                navigations[self.previous_navigation["loaderId"]] = self.previous_navigation
            owners = set()
            for observed in self.document_events(prior):
                if observed.get("method") == "Network.responseReceived" and observed.get("sessionId") == session:
                    params = observed["params"]
                    response = params["response"]
                    if (params.get("type") == "Script" and response.get("url") == ADSENSE_LIDAR and
                            response.get("status") in (200, 304)):
                        owners.add(requests.get(params.get("requestId")))
            if session == self.session_id:
                parsed = {scripts.get((session, frame.get("scriptId")))
                          for frame in event["params"]["entry"]["stackTrace"]["callFrames"]}
                if len(parsed) != 1 or None in parsed:
                    return False
                owner, url, embedder = parsed.pop()
                if url != ADSENSE_LIDAR or embedder != ADSENSE_LIDAR or owner not in owners:
                    return False
            else:
                # Cross-process frame sessions have unique identities. A
                # response attributable to more than one document is unsafe.
                if len(owners) != 1:
                    return False
                owner = owners.pop()
            return bool(owner and owner in navigations and self.page_ads_enabled(navigations[owner]))

    chrome=SiteChrome(proxy_server=proxy_server)
    try:
        SITE.site_browser_acceptance(chrome,base,profile,plan,
                                     shared_chrome_check=lambda c: verify_site_ad_integration(c,c.page_ads_enabled(c.current_navigation)),
                                     playground_origin=playground,
                                     https_upgrade=lambda href: external_https_upgrade(href, project_domains))
        assert_asset_policy(chrome,info,shared["shared_assets_public_origin"])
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
