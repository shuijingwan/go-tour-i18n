package site

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/shuijingwan/go-tour-i18n/internal/assets"
	"github.com/shuijingwan/go-tour-i18n/internal/releasecontract"
	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
	"github.com/shuijingwan/go-tour-i18n/internal/tour"
	"golang.org/x/net/html"
)

// HomepageAuxiliary extracts only the frozen toy files actually selected by
// the completed Homepage. These are runtime inputs, never canonical coverage.
func HomepageAuxiliary(root string, c *Content) (map[string][]byte, error) {
	result := map[string][]byte{}
	p, ok := c.Pages["/"]
	if !ok {
		return result, nil
	}
	b, e := c.renderPage(c.locale, p)
	if e != nil {
		return nil, e
	}
	doc, e := html.Parse(strings.NewReader(string(b)))
	if e != nil {
		return nil, e
	}
	var walk func(*html.Node, bool) error
	walk = func(n *html.Node, toys bool) error {
		if n.Type == html.ElementNode && n.Data == "select" {
			for _, a := range n.Attr {
				if a.Key == "class" && strings.Contains(" "+a.Val+" ", " js-playgroundToysEl ") {
					toys = true
				}
			}
		}
		if toys && n.Type == html.ElementNode && n.Data == "option" {
			for _, a := range n.Attr {
				if a.Key == "value" {
					if !releasecontract.SafePath(a.Val) || path.Base(a.Val) != a.Val || path.Ext(a.Val) != ".go" {
						return fmt.Errorf("unsafe Homepage toy")
					}
					p := "doc/play/" + a.Val
					b, e := sitecontent.ReadArtifact(root, "_content/"+p)
					if e != nil {
						return e
					}
					result["/"+p] = b
				}
			}
		}
		for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
			if e := walk(ch, toys); e != nil {
				return e
			}
		}
		return nil
	}
	if e = walk(doc, false); e != nil {
		return nil, e
	}
	return result, nil
}

// ExportRelease renders the same validated completed Content used by Preview,
// into the existing _content tree. It writes no repository language/evidence.
func ExportRelease(root, contentDir, locale string, inputs map[string]string) (*releasecontract.Artifact, error) {
	origin, e := sitecontent.LocaleOrigin(root, locale)
	if e != nil {
		return nil, e
	}
	g, l, files, e := sitecontent.LocalCoverageFiles(root, locale)
	if e != nil {
		return nil, e
	}
	c, e := contentFromCoverage(root, locale, origin, g, l, files)
	if e != nil {
		return nil, e
	}
	if len(l.Packages) == 0 {
		return nil, fmt.Errorf("no activated coverage for release")
	}
	origin = strings.TrimSuffix(origin, "/")
	policy, assetOrigin := releasecontract.ProductionAssetDelivery(locale, origin)
	a := &releasecontract.Artifact{Schema: releasecontract.Schema, Locale: locale, Origin: origin, CoverageIdentity: releasecontract.Identity(l), Routes: []string{}, Families: []string{}, Aliases: map[string]string{}, Pages: map[string]string{}, Inputs: inputs, Files: map[string]string{}, AssetPolicy: policy, AssetOrigin: assetOrigin, SharedAssets: map[string]string{}}
	if a.Inputs == nil {
		a.Inputs = map[string]string{}
	}
	bind := func(p string) error {
		b, e := sitecontent.ReadArtifact(root, p)
		if e != nil {
			return e
		}
		a.Inputs[p] = releasecontract.Digest(b)
		return nil
	}
	ref, e := sitecontent.CurrentSourceScopeReference(root, g)
	if e != nil {
		return nil, e
	}
	if e = bind(ref.Path); e != nil {
		return nil, e
	}
	if a.Inputs[ref.Path] != ref.SHA256 {
		return nil, fmt.Errorf("release source scope changed during input capture")
	}
	if ref.Path != sitecontent.GlobalPath {
		if e = bind(sitecontent.SourceManifestPath); e != nil {
			return nil, e
		}
		if actual, e := sitecontent.CurrentSourceScopeReference(root, g); e != nil || actual != ref {
			return nil, fmt.Errorf("release adopted source changed during input capture: %v", e)
		}
	}
	if e = bind(sitecontent.LocalePath(locale)); e != nil {
		return nil, e
	}
	for _, completion := range l.Packages {
		for _, ref := range completion.Evidence {
			if e = bind(ref.Path); e != nil {
				return nil, e
			}
		}
		if completion.Package == "tour-v1" {
			continue
		}
		pkg := files[completion.Package]
		if data := pkg.Files[sitecontent.PageSEOProjection]; len(data) != 0 {
			ref := sitecontent.PageSEOReleaseInput(completion.Package, locale, data)
			a.Inputs[ref.Path] = ref.SHA256
		}
		for _, d := range pkg.Documents {
			if e = bind(d.Path); e != nil {
				return nil, e
			}
			if a.Inputs[d.Path] != d.RepositorySHA256 {
				return nil, fmt.Errorf("release source changed during input capture: %s", d.Path)
			}
		}
	}
	for from, to := range c.Resolver.aliases {
		if c.Resolver.Covered(to) {
			a.Aliases[from] = to
		}
	}
	write := func(p string, b []byte) error {
		if !releasecontract.SafePath(p) {
			return fmt.Errorf("unsafe release output")
		}
		target := filepath.Join(contentDir, filepath.FromSlash(p))
		if e := os.MkdirAll(filepath.Dir(target), 0755); e != nil {
			return e
		}
		return os.WriteFile(target, b, 0644)
	}
	privacyLabel, e := c.projectPrivacyLabel()
	if e != nil {
		return nil, e
	}
	for route, page := range c.Pages {
		if page.Path == "data/site-shell/home.html" {
			return nil, fmt.Errorf("retired Homepage cannot enter release")
		}
		b, e := c.renderPage(locale, page)
		if e != nil {
			return nil, e
		}
		b, e = deliveryResources(locale, a.Origin, route, b, false)
		if e != nil {
			return nil, e
		}
		b, e = tour.ApplySharedChrome(b, locale, c.Resolver.origin, privacyLabel)
		if e != nil {
			return nil, e
		}
		p := "site/pages/" + releasecontract.Digest([]byte(route)) + ".html"
		if e = write(p, b); e != nil {
			return nil, e
		}
		a.Pages[route] = p
		if strings.HasPrefix(page.Path, "_content/") {
			if e = write(strings.TrimPrefix(page.Path, "_content/"), page.Content); e != nil {
				return nil, e
			}
		}
	}
	for p, b := range c.Data {
		if !strings.HasPrefix(p, "_content/") {
			return nil, fmt.Errorf("unregistered structured output")
		}
		if e = write(strings.TrimPrefix(p, "_content/"), b); e != nil {
			return nil, e
		}
	}
	for p, b := range c.Auxiliary {
		if e = bind("_content" + p); e != nil {
			return nil, e
		}
		if e = write(strings.TrimPrefix(p, "/"), b); e != nil {
			return nil, e
		}
	}
	paths, e := assets.Paths(root)
	if e != nil {
		return nil, e
	}
	for _, p := range paths {
		b, e := releasecontract.ReadRegular(root, "_content/"+p)
		if e != nil {
			return nil, e
		}
		a.SharedAssets[p] = releasecontract.Digest(b)
		if e = bind("_content/" + p); e != nil {
			return nil, e
		}
		if e = write(p, b); e != nil {
			return nil, e
		}
	}
	a.SharedAssetsIdentity = releasecontract.Identity(a.SharedAssets)
	plan, e := previewBrowserPlanFromCoverage(root, locale, g, l)
	if e != nil {
		return nil, e
	}
	a.Routes, a.Families = plan.Routes, plan.Families
	// Production adapts only resource delivery. Routes, structural expectations
	// and executable interactions stay on the carried Preview plan authority.
	for i := range plan.Pages {
		body, e := deliveryResources(locale, a.Origin, plan.Pages[i].Route, []byte(plan.Pages[i].HTML), false)
		if e != nil {
			return nil, e
		}
		plan.Pages[i].HTML = string(body)
	}
	b, e := json.Marshal(plan)
	if e != nil {
		return nil, e
	}
	if e = write(releasecontract.BrowserPlanPath, append(b, '\n')); e != nil {
		return nil, e
	}
	// The publication timestamp and Chrome prerender are derived publish output,
	// outside the immutable build payload. All source content stays byte-bound.
	e = filepath.WalkDir(contentDir, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if p == contentDir || d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("unsupported build file")
		}
		rel, e := filepath.Rel(contentDir, p)
		if e != nil {
			return e
		}
		rel = filepath.ToSlash(rel)
		if rel == releasecontract.Path || rel == "tour/site-metadata.json" || strings.HasPrefix(rel, "tour/prerender/") {
			return nil
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		a.Files[rel] = releasecontract.Digest(b)
		return nil
	})
	if e != nil {
		return nil, e
	}
	if e = releasecontract.Write(contentDir, a); e != nil {
		return nil, e
	}
	return a, nil
}

// NewReleaseHandler never opens a repository or falls through to a Tour SPA.
// All content comes from the publish artifact verified at startup.
func NewReleaseHandler(content fs.FS, locale string, tourHandler http.Handler, runtimeHead bool, bundleIdentity ...string) (http.Handler, error) {
	a, e := releasecontract.Read(content)
	if e != nil {
		return nil, e
	}
	if a.Locale != locale {
		return nil, fmt.Errorf("release locale mismatch")
	}
	if e = tour.CheckReleaseCanonicalOrigin(locale, a.Origin); e != nil {
		return nil, e
	}
	policy, assetOrigin := releasecontract.ProductionAssetDelivery(locale, a.Origin)
	if a.AssetPolicy != policy || a.AssetOrigin != assetOrigin {
		return nil, fmt.Errorf("release asset delivery policy mismatch")
	}
	sameOrigin := policy == releasecontract.SameOriginAssetPolicy
	r := &Resolver{origin: a.Origin, routes: map[string]bool{}, canonical: map[string]bool{}, aliases: a.Aliases}
	pages := map[string]http.Handler{}
	privacyLabel := ""
	var privacyPage []byte
	var privacyControl *html.Node
	if projectPage := a.Pages["/translation/"]; projectPage != "" {
		b, err := fs.ReadFile(content, projectPage)
		if err != nil {
			return nil, err
		}
		privacyLabel, err = projectPrivacyHeading(b)
		if err != nil {
			return nil, err
		}
		if privacyLabel != "" {
			if runtimeHead && a.Pages["/"] == "" {
				return nil, fmt.Errorf("project privacy settings require the covered Homepage")
			}
			privacyPage, privacyControl, err = deliverProjectPrivacy(b, runtimeHead)
			if err != nil {
				return nil, err
			}
		}
	}
	for _, route := range a.Routes {
		r.routes[route] = true
		r.canonical[route] = true
		if strings.HasPrefix(route, "/tour/") {
			if tourHandler == nil {
				return nil, fmt.Errorf("Tour handler required")
			}
			pages[route] = tour.WithSharedChrome(tourHandler, locale, a.Origin, privacyLabel)
			continue
		}
		b, e := fs.ReadFile(content, a.Pages[route])
		if e != nil {
			return nil, e
		}
		if route == "/translation/" && privacyPage != nil {
			b = privacyPage
		}
		b, e = withoutPrivacySurvey(b, route)
		if e != nil {
			return nil, e
		}
		if runtimeHead {
			if route == "/translation/" {
				b, e = publishedProjectStatus(b, locale, content)
				if e != nil {
					return nil, e
				}
			}
			if route == "/" && privacyControl != nil {
				b, e = installProjectPrivacyControl(b, privacyControl)
				if e != nil {
					return nil, e
				}
			}
			// The entire covered disclosure document must be free of consent-
			// requiring runtime HTML, including the standalone CMP fragment.
			// A fragment URL is served by the same canonical page handler.
			if route != "/translation/" || privacyLabel == "" {
				advertising := ""
				if (AdPolicy{}).Enabled(locale, route, true) {
					advertising = os.Getenv("TOUR_AD_HTML")
				}
				analytics, err := tour.AnalyticsHTMLForPage(os.Getenv("TOUR_ANALYTICS"), advertising)
				if err != nil {
					return nil, err
				}
				b = []byte(strings.Replace(string(b), "</head>", analytics+advertising+"</head>", 1))
			}
		}
		pages[route] = http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(b)
		})
	}
	h, e := r.Handler(pages)
	if e != nil {
		return nil, e
	}
	return http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		p := strings.TrimPrefix(q.URL.Path, "/")
		if sameOrigin {
			if q.URL.RawPath != "" || !releasecontract.ValidRoute(q.URL.Path) {
				http.NotFound(w, q)
				return
			}
			if digest := a.SharedAssets[p]; digest != "" {
				serveSealedStatic(w, q, content, p, digest)
				return
			}
		}
		if source, ok := runtimeScriptSource(q.URL.Path); ok {
			// Only sealed shared inputs may feed a derived runtime script.
			if a.SharedAssets[source] == "" || a.Files[source] != a.SharedAssets[source] {
				http.NotFound(w, q)
				return
			}
			b, err := fs.ReadFile(content, source)
			if err != nil || releasecontract.Digest(b) != a.SharedAssets[source] {
				http.NotFound(w, q)
				return
			}
			serveRuntimeScript(w, q, r, source, b)
			return
		}
		if q.URL.Path == "/robots.txt" {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			fmt.Fprintf(w, "User-agent: *\nAllow: /\nSitemap: %s/sitemap.xml\n", a.Origin)
			return
		}
		if q.URL.Path == "/site-release.json" {
			w.Header().Set("Content-Type", "application/json")
			input := ""
			if len(bundleIdentity) == 1 {
				input = bundleIdentity[0]
			}
			_ = json.NewEncoder(w).Encode(struct {
				Identity string `json:"identity"`
				Coverage string `json:"coverage_identity"`
				Assets   string `json:"shared_assets_identity"`
				Input    string `json:"input_identity"`
			}{a.Identity, a.CoverageIdentity, a.SharedAssetsIdentity, input})
			return
		}
		if strings.HasPrefix(p, "doc/play/") && a.Files[p] != "" && path.Ext(p) == ".go" {
			b, e := fs.ReadFile(content, p)
			if e != nil {
				http.NotFound(w, q)
				return
			}
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = w.Write(b)
			return
		}
		if r.Covered("/tour/") && tourAuxiliary(q.URL.Path) {
			if sameOrigin && (strings.HasPrefix(p, "images/") ||
				(strings.HasPrefix(p, "tour/static/") && !publicTourStatic(p, a.Files[p]))) {
				http.NotFound(w, q)
				return
			}
			tourHandler.ServeHTTP(w, q)
			return
		}
		h.ServeHTTP(w, q)
	}), nil
}

func publicTourStatic(p, digest string) bool {
	if digest == "" {
		return false
	}
	switch path.Ext(p) {
	case ".css", ".js", ".png", ".ico":
		return true
	case ".html":
		return strings.HasPrefix(p, "tour/static/partials/")
	}
	return false
}

func serveSealedStatic(w http.ResponseWriter, q *http.Request, content fs.FS, p, digest string) {
	if q.Method != http.MethodGet && q.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	b, err := fs.ReadFile(content, p)
	if err != nil || releasecontract.Digest(b) != digest {
		http.NotFound(w, q)
		return
	}
	extension := strings.ToLower(path.Ext(p))
	kind := mime.TypeByExtension(extension)
	switch extension {
	case ".woff", ".woff2", ".ttf", ".otf":
		kind = "font/" + extension[1:]
	case ".eot":
		kind = "application/vnd.ms-fontobject"
	}
	w.Header().Set("Content-Type", kind)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Header().Set("ETag", `"`+digest+`"`)
	http.ServeContent(w, q, p, time.Time{}, bytes.NewReader(b))
}
