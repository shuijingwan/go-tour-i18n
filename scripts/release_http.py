"""HTTP transport adapter for the Go-derived sealed release verification model.

The same model and checks run on origin and the established zgocloud public
runner. No fixed route array or count, renderer or language authority is owned
here. Source of truth is release-contract check's exact current artifact.
"""
import hashlib
import importlib.util
import json
import pathlib
import re
import shlex
import subprocess
import sys
import tempfile
import time
import urllib.parse
import xml.etree.ElementTree as ET
from html.parser import HTMLParser


class HTTPError(RuntimeError): pass


PROJECT_STATUS_OPEN = '<dl class="site-status">'


class Page(HTMLParser):
    def __init__(self):
        super().__init__(); self.lang=[]; self.canonical=[]; self.main=0; self.depth=0; self.text=[]; self.assets=[]; self.additional_assets=[]; self.legacy=False
        self.project_status = 0
    def handle_starttag(self,tag,attrs):
        a=dict(attrs)
        if tag=="html": self.lang.append(a.get("lang"))
        if tag=="link" and "canonical" in a.get("rel","").split(): self.canonical.append(a.get("href"))
        if tag=="main": self.main+=1; self.depth+=1
        if self.depth and self.get_starttag_text() == PROJECT_STATUS_OPEN:
            self.project_status += 1
        if tag in ("script","img") and a.get("src"): self.assets.append(a["src"])
        if tag=="link" and "stylesheet" in a.get("rel","").split(): self.assets.append(a.get("href",""))
        if tag=="link" and set(a.get("rel","").split()) & {"icon","apple-touch-icon","preload","modulepreload"}:
            self.additional_assets.append(a.get("href",""))
        if tag=="meta" and (a.get("name") or a.get("property")) in ("og:image","twitter:image"):
            self.additional_assets.append(a.get("content",""))
        if "site-home" in a.get("class","").split() or a.get("ng-app")=="tour": self.legacy=True
    def handle_endtag(self,tag):
        if tag=="main" and self.depth: self.depth-=1
    def handle_data(self,text):
        if self.depth: self.text.append(text)


def page(body):
    p=Page(); p.feed(body.decode("utf-8")); return p


def main_digest(p):
    return hashlib.sha256(" ".join(" ".join(p.text).split()).encode()).hexdigest()


def project_status_panels(locale, content):
    root = pathlib.Path(__file__).resolve().parent.parent
    command = ["go", "run", "-mod=readonly", "./scripts/release-project-status.go", locale, str(content)]
    try:
        result = subprocess.run(command, cwd=str(root), stdout=subprocess.PIPE,
                                universal_newlines=True, check=False, timeout=120)
    except (OSError, subprocess.SubprocessError) as exc:
        raise HTTPError("cannot render sealed project status: " + str(exc)) from exc
    if result.returncode:
        raise HTTPError("cannot derive project status from sealed release metadata")
    return json.loads(result.stdout)


def check_main(p, body, expected, route, panels=None):
    if p.main != 1 or p.legacy:
        raise HTTPError("wrong/stale Site content: " + route)
    if panels is not None:
        marker = PROJECT_STATUS_OPEN.encode()
        published = panels["published"].encode()
        if p.project_status != 1 or body.count(marker) != 1 or not published.startswith(marker) or published not in body:
            raise HTTPError("wrong/stale published project status: " + route)
        # Invert only the exact release-bound projection. The sealed main
        # digest still checks every other piece of text.
        p = page(body.replace(published, panels["development"].encode(), 1))
    if main_digest(p) != expected:
        raise HTTPError("wrong/stale Site content: " + route)


def model(info,release):
    a=info["content"]
    if info["browser_plan"]["canonical_routes"]!=a["canonical_routes"]:
        raise HTTPError("sealed browser plan and current route coverage differ")
    expected={}
    panels = None
    content = pathlib.Path(release).resolve() / "_content"
    for route,path in a["pages"].items():
        body = (content/path).read_bytes()
        p = page(body)
        expected[route] = main_digest(p)
        if route == "/translation/" and p.project_status:
            panels = project_status_panels(a["locale"], content)
            if p.project_status != 1 or body.count(PROJECT_STATUS_OPEN.encode()) != 1 or panels["development"].encode() not in body:
                raise HTTPError("sealed project status differs from development template")
    result = {"input_identity":info["input_identity"],"content_identity":a["identity"],"locale":a["locale"],
            "origin":a["origin"],"routes":a["canonical_routes"],"families":a["families"],
            "coverage_identity":a["coverage_identity"],"shared_assets_identity":a["shared_assets_identity"],
            "asset_policy":a["asset_policy"],"asset_origin":a["asset_origin"],
            "shared_assets":a["shared_assets"],"page_main_sha256":expected}
    if panels is not None:
        result["translation_status_panels"] = panels
    return result


def curl_request(url,headers=None,origin_ip=None):
    with tempfile.TemporaryDirectory(prefix="go-tour-http-") as directory:
        # Only this read-only GET adapter retries. Do not inherit a curlrc method or retry policy.
        command=["curl","-q","-sS","--connect-timeout","5","--max-time","15","-w","%{http_code}"]
        parsed=urllib.parse.urlsplit(url)
        if origin_ip: command += ["--resolve","%s:%s:%s"%(parsed.hostname,parsed.port or (443 if parsed.scheme=="https" else 80),origin_ip)]
        for key,value in (headers or {}).items(): command += ["-H",key+": "+value]
        for attempt in range(1,6):
            head=pathlib.Path(directory)/("headers-%d" % attempt)
            body=pathlib.Path(directory)/("body-%d" % attempt)
            result=subprocess.run(command+["-D",str(head),"-o",str(body),url],stdout=subprocess.PIPE,
                                  stderr=subprocess.PIPE,universal_newlines=True,check=False)
            status=int(result.stdout) if result.stdout.isdigit() else 0
            # A 200 header can precede a reset. Other HTTP/2 errors (including
            # INADEQUATE_SECURITY) and unexpected HTTP statuses are not transient here.
            interrupted = (result.returncode == 92 and parsed.scheme in ("http", "https") and
                           result.stdout in ("000", "200") and
                           re.fullmatch(r"(?:curl: \(92\) )?HTTP/2 stream \d+ was not closed cleanly: "
                                        r"(?:INTERNAL_ERROR|REFUSED_STREAM)(?: \(err \d+\))?", result.stderr.strip()))
            transient=interrupted or result.returncode in (6,7,16,28,35,97) or result.returncode==0 and status in (522,525)
            if transient and attempt<5: time.sleep(min(attempt,4)); continue
            if result.returncode: raise HTTPError("url=%s curl_exit=%s HTTP=%s attempts=%s error=%s"%(url,result.returncode,status,attempt,result.stderr))
            values={}
            for line in head.read_text().splitlines():
                if ":" in line:
                    key,value=line.split(":",1); values[key.lower()]=value.strip()
            return status,body.read_bytes(),values


def static_mime_matches(path, mime):
    extension = pathlib.PurePosixPath(path).suffix.lower()
    if extension == ".js":
        return mime in ("text/javascript", "application/javascript")
    if extension == ".css":
        return mime == "text/css"
    if extension in (".woff", ".woff2", ".ttf", ".otf"):
        return mime == "font/" + extension[1:]
    if extension == ".eot":
        return mime == "application/vnd.ms-fontobject"
    return mime.startswith("image/")


def verify(m,base=None,cache_header=None,origin_ip=None,request=curl_request):
    base=(base or m["origin"]).rstrip("/")
    same_origin = m["asset_policy"] == "same-origin"
    # Root-relative URLs resolve against localhost on the origin probe, and
    # against the formal locale HTTPS origin at either public entry point.
    asset_origins = {m["asset_origin"], base} if same_origin else {m["asset_origin"]}
    def get(route,status=200,headers=None):
        code,body,response_headers=request(base+route,headers=headers,origin_ip=origin_ip)
        if code!=status: raise HTTPError("%s: expected HTTP %s without redirect, got %s"%(route,status,code))
        return body,response_headers
    runtime,_=get("/site-release.json")
    runtime=json.loads(runtime)
    for key,expected in (("identity",m["content_identity"]),("input_identity",m["input_identity"]),
                         ("coverage_identity",m["coverage_identity"]),("shared_assets_identity",m["shared_assets_identity"])):
        if runtime.get(key)!=expected: raise HTTPError("deployed runtime identity mismatch: "+key)
    for route in m["routes"]:
        body,headers=get(route); p=page(body)
        if p.lang!=[m["locale"]] or p.canonical!=[m["origin"]+route]: raise HTTPError("canonical/lang mismatch: "+route)
        if route in m["page_main_sha256"]:
            panels = m.get("translation_status_panels") if route == "/translation/" else None
            check_main(p, body, m["page_main_sha256"][route], route, panels)
        for raw in p.assets + (p.additional_assets if same_origin else []):
            u=urllib.parse.urlsplit(urllib.parse.urljoin(base+route,raw))
            if urllib.parse.unquote(u.path).lstrip("/") in m["shared_assets"] and "%s://%s"%(u.scheme,u.netloc) not in asset_origins:
                raise HTTPError("wrong shared asset hostname: "+raw)
        csp=headers.get("content-security-policy","")
        if csp:
            directives=dict((part.split()[0],part.split()[1:]) for part in csp.split(";") if part.split())
            asset_host=urllib.parse.urlsplit(m["asset_origin"]).hostname
            for directive in ("script-src","style-src","font-src","img-src"):
                element = {"script-src": "script-src-elem", "style-src": "style-src-elem"}.get(directive)
                allowed=directives.get(element,directives.get(directive,directives.get("default-src")))
                sources = ("*","https:",m["asset_origin"],asset_host)
                if same_origin:
                    sources += ("'self'",)
                if allowed is not None and not any(v in sources for v in allowed):
                    raise HTTPError("CSP blocks shared asset policy: "+directive)
        if cache_header:
            cache=headers.get(cache_header.lower())
            if cache not in ("MISS","HIT","EXPIRED","REVALIDATED","UPDATING","STALE"): raise HTTPError("cache eligibility failure: "+str(cache))
    if same_origin:
        for path, digest in sorted(m["shared_assets"].items()):
            body, headers = get("/" + urllib.parse.quote(path, safe="/&"))
            mime = headers.get("content-type", "").split(";", 1)[0].strip().lower()
            if hashlib.sha256(body).hexdigest() != digest or not static_mime_matches(path, mime):
                raise HTTPError("wrong sealed static bytes or MIME: " + path)
            cache = {v.strip().lower() for v in headers.get("cache-control", "").split(",")}
            if "public" not in cache or not any(v.startswith("max-age=") and v[8:].isdigit() and int(v[8:]) > 0 for v in cache):
                raise HTTPError("static cache eligibility failure: " + path)
    sitemap,_=get("/sitemap.xml"); root=ET.fromstring(sitemap)
    urls=[node.text for node in root.findall("{http://www.sitemaps.org/schemas/sitemap/0.9}url/{http://www.sitemaps.org/schemas/sitemap/0.9}loc")]
    if sorted(urls)!=[m["origin"]+r for r in m["routes"]] or len(urls)!=len(set(urls)): raise HTTPError("non-exact current sitemap")
    robots,_=get("/robots.txt")
    if "Sitemap: "+m["origin"]+"/sitemap.xml" not in robots.decode(): raise HTTPError("robots sitemap mismatch")
    negatives={"/__release_missing_route__","/socket","/socket/","/home.html","/doc/play/__release_missing__.go"}
    if same_origin:
        negatives.update(("/css/__release_missing__.css", "/site/release-content.json",
                          "/images/", "/tour/static/lib/codemirror/README"))
    negatives.update((f[:-2] if f.endswith("**") else f).rstrip("/")+"/__release_missing_route__" for f in m["families"])
    for route in sorted(negatives): get(route,404)
    get("/socket",404,{"Connection":"Upgrade","Upgrade":"websocket"})
    return {"result":"PASS","routes":len(m["routes"]),"input_identity":m["input_identity"]}


def public(info,release,shared,profile,direct=False):
    # Payload travels through stdin, so page/route inventory cannot exceed an
    # argument-size boundary and silently truncate a multi-locale contract.
    payload={"model":model(info,release),"origin_ip":profile["origin_ip"] if direct else None,
             "cache_header":None if direct else profile["cache_header"]}
    code=pathlib.Path(__file__).read_text()
    command=["ssh","-o","BatchMode=yes","-o","ConnectTimeout=10",shared["zgocloud_ssh_alias"],
             "python3 -c "+shlex.quote(code)+" --remote"]
    result=subprocess.run(command,input=json.dumps(payload),text=True,check=False,timeout=1800)
    if result.returncode: raise HTTPError("public/direct-origin exact contract verifier failed")


def remote_main():
    value=json.load(sys.stdin)
    # Also executed by the Aliyun origin's Python 3.6.
    print(json.dumps(verify(value["model"],base=value.get("base"),cache_header=value["cache_header"],origin_ip=value["origin_ip"])))


if __name__=="__main__" and sys.argv[1:]==["--remote"]: remote_main()
