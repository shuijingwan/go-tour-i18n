package site

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/tour"
	"github.com/shuijingwan/go-tour-i18n/internal/tour/ui"
	"golang.org/x/net/html"
)

func checkSitePlaygroundBootstrapRuntime(t *testing.T) {
	root, _ := filepath.Abs("../..")
	runtime, err := os.ReadFile(filepath.Join(root, "_content/js/playground.js"))
	if err != nil {
		t.Fatal(err)
	}
	for _, locale := range []string{"en", "zh-CN", "fr-FR"} {
		t.Run(locale, func(t *testing.T) {
			c := &Content{Resolver: &Resolver{origin: "https://locale.example", routes: map[string]bool{"/": true}, canonical: map[string]bool{}, aliases: map[string]string{}}, Pages: map[string]ContentPage{"/": {Route: "/", Path: "fixture.html", Format: "html", Content: []byte("---\ntitle: Fixture\n---\n\n<main><textarea class=\"js-playgroundCodeEl\"></textarea><button class=\"js-playgroundRunEl\">Run</button></main><script src=\"/js/playground.js\"></script>")}}}
			h, err := c.Compose(locale, nil)
			if err != nil {
				t.Fatal(err)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
			if w.Code != 200 {
				t.Fatal("Site executable page failed", w.Code)
			}
			catalog, err := ui.Load(locale)
			if err != nil {
				t.Fatal(err)
			}
			for _, preview := range []bool{true, false} {
				raw, err := c.renderPage(locale, c.Pages["/"])
				if err != nil {
					t.Fatal(err)
				}
				body, err := DeliveryResources("/", raw, preview)
				if err != nil {
					t.Fatal(err)
				}
				if preview {
					composed, err := tour.ApplySharedChrome(body, locale, c.Resolver.origin)
					if err != nil || !bytes.Equal(composed, w.Body.Bytes()) {
						t.Fatal("Preview composition uses a different bootstrap path", err)
					}
				}
				if strings.Count(string(body), `id="site-playground-ui"`) != 1 || bytes.Index(body, []byte(`id="site-playground-ui"`)) > bytes.Index(body, []byte(`/js/playground.js"`)) {
					t.Fatal("duplicate or misordered bootstrap")
				}
				doc, _ := html.Parse(bytes.NewReader(body))
				code := ""
				var walk func(*html.Node)
				walk = func(n *html.Node) {
					for _, a := range n.Attr {
						if a.Key == "id" && a.Val == playgroundUIBootstrapID {
							code = nodeText(n)
						}
					}
					for child := n.FirstChild; child != nil; child = child.NextSibling {
						walk(child)
					}
				}
				walk(doc)
				canonical, err := tour.UIMessagesBootstrap(locale)
				endpoint := ""
				if !preview {
					endpoint = tour.ProductionPlaygroundBaseURL
					canonical = append(canonical, []byte("\nwindow.playgroundBaseURL = "+strconv.Quote(endpoint)+";")...)
				}
				if err != nil || code != strings.TrimSpace(string(canonical)) {
					t.Fatal("Site bootstrap is not canonical Tour authority", err)
				}
				cmd := exec.Command("node", "-e", sitePlaygroundBootstrapHarness)
				input, _ := json.Marshal(map[string]string{"bootstrap": code, "runtime": string(runtime), "endpoint": endpoint, "exited": catalog.Messages["execution.exited"].Text, "communication": catalog.Messages["execution.communication_error"].Text})
				cmd.Stdin = bytes.NewReader(input)
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("Site runtime: locale=%s preview=%v %v\n%s", locale, preview, err, out)
				}
			}
		})
	}
}

const sitePlaygroundBootstrapHarness = `
const vm=require('node:vm'),assert=require('node:assert/strict');
const p=JSON.parse(require('node:fs').readFileSync(0,'utf8')),spans=[];
const c={window:{},document:{createElement(){return {}}},setTimeout,clearTimeout,
 $:{ajax(url,options){assert.equal(url,p.endpoint ? p.endpoint+'/compile?backend=' : '/_/compile?backend=');options.error()}}};
vm.createContext(c);vm.runInContext(p.bootstrap,c);vm.runInContext(p.runtime,c);
const output=c.PlaygroundOutput({innerHTML:'',scrollTop:0,offsetHeight:0,scrollHeight:0,appendChild(s){spans.push(s)}});
output({Kind:'start'});output({Kind:'end'});
assert.equal(c.window.__tourUIMessages['execution.exited'],p.exited);
assert.equal(spans.at(-1).innerHTML,'\n'+p.exited);
const writes=[];c.HTTPTransport(false).Run('package main',w=>writes.push(w),{});
assert.ok(writes.some(w=>w.Kind==='stderr'&&w.Body===p.communication));
assert.equal(writes.at(-1).Kind,'end');
`

func checkSitePlaygroundBootstrapBoundaries(t *testing.T) {
	const runtime = `<script src="/js/playground.js"></script>`
	base := `<html lang="fr-FR"><head>` + runtime + `</head><body>Static content</body></html>`
	got, err := DeliveryResources("/", []byte(base), true)
	if err != nil {
		t.Fatal(err)
	}
	again, err := DeliveryResources("/", got, true)
	if err != nil || !bytes.Equal(got, again) {
		t.Fatal("bootstrap delivery is not idempotent", err)
	}
	production, err := DeliveryResources("/", got)
	if err != nil {
		t.Fatal(err)
	}
	direct, err := DeliveryResources("/", []byte(base))
	if err != nil || !bytes.Equal(production, direct) {
		t.Fatal("carried Preview plan projects a different production bootstrap", err)
	}
	again, err = DeliveryResources("/", production)
	if err != nil || !bytes.Equal(production, again) {
		t.Fatal("production bootstrap delivery is not idempotent", err)
	}
	bootstrap, _ := tour.UIMessagesBootstrap("fr-FR")
	inline := `<script id="site-playground-ui">` + string(bootstrap) + `</script>`
	for _, body := range []string{
		strings.Replace(base, `lang="fr-FR"`, "", 1),
		strings.Replace(base, "fr-FR", "zz-UNKNOWN", 1),
		strings.Replace(base, runtime, runtime+inline, 1),
		strings.Replace(base, runtime, inline+inline+runtime, 1),
		strings.Replace(base, runtime, `<script id="site-playground-ui">window.__tourUIMessages={}</script>`+runtime, 1),
		strings.Replace(base, runtime, `<script>window['__tourUIMessages'] = {}</script>`+runtime, 1),
		strings.Replace(base, runtime, `<script>window.playgroundBaseURL = 'https://wrong.invalid';</script>`+runtime, 1),
		strings.Replace(string(got), "fr-FR", "zh-CN", 1),
		string(production),
	} {
		if _, err := DeliveryResources("/", []byte(body), true); err == nil {
			t.Fatal("missing locale or conflicting/misordered bootstrap accepted")
		}
	}
	if _, err := DeliveryResources("/", bytes.Replace(production, []byte(tour.ProductionPlaygroundBaseURL), []byte("https://wrong.invalid"), 1)); err == nil {
		t.Fatal("stale production Playground endpoint accepted")
	}
	static := `<html lang="zz-UNKNOWN"><body><pre>static code</pre></body></html>`
	body, err := DeliveryResources("/", []byte(static), true)
	if err != nil || bytes.Contains(body, []byte("__tourUIMessages")) {
		t.Fatal("standalone static page gained runtime state", err)
	}
}

func checkHomepageUnavailableShareControl(t *testing.T) {
	source, err := os.ReadFile("../../_content/index.md")
	if err != nil {
		t.Fatal(err)
	}
	const button = `<button class="Button js-playgroundShareEl Playground-button" title="Share in Go Playground">Share</button>`
	if bytes.Count(source, []byte(button)) != 1 {
		t.Fatal("frozen Homepage share structure changed")
	}
	const controls = `<div class="Playground"><textarea class="js-playgroundCodeEl"></textarea><div class="js-playgroundOutputEl"></div><select class="js-playgroundToysEl"></select><button class="js-playgroundRunEl">Run</button>` + button + `<a class="Button tour Playground-button" href="/tour/">Tour</a></div><script defer src="/js/index.js"></script><script src="/js/playground.js"></script>`
	for _, locale := range []string{"zh-CN", "fr-FR"} {
		for _, dev := range []bool{false, true} {
			raw := []byte(`<html lang="` + locale + `"><head></head><body>` + controls + `</body></html>`)
			got, err := DeliveryResources("/", raw, dev)
			if err != nil || bytes.Contains(got, []byte("js-playgroundShareEl")) {
				t.Fatal("unavailable share control delivered", locale, dev, err)
			}
			for _, want := range []string{"js-playgroundCodeEl", "js-playgroundRunEl", "js-playgroundOutputEl", "js-playgroundToysEl", `href="/tour/"`, "/js/index.js", "/js/playground.js"} {
				if !bytes.Contains(got, []byte(want)) {
					t.Fatal("unrelated Homepage control removed", want)
				}
			}
			again, err := DeliveryResources("/", got, dev)
			if err != nil || bytes.Contains(again, []byte("js-playgroundShareEl")) {
				t.Fatal("delivery retry changed capability", err)
			}
			other, err := DeliveryResources("/future/", raw, dev)
			if err != nil || !bytes.Contains(other, []byte("js-playgroundShareEl")) {
				t.Fatal("unrelated route changed", err)
			}
			for _, invalid := range []string{
				strings.Replace(controls, button, button+button, 1),
				strings.Replace(controls, button, strings.Replace(button, "title=", "onclick=\"other()\" title=", 1), 1),
			} {
				if _, err := DeliveryResources("/", []byte(`<html lang="`+locale+`"><body>`+invalid+`</body></html>`), dev); err == nil {
					t.Fatal("unexpected share structure accepted")
				}
			}
		}
	}
	// Execute the real frozen initializer to detect a future change to the
	// Share selector or activation of the Ctrl/Cmd+S share-and-save path.
	initializer, err := os.ReadFile("../../_content/js/index.js")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("node", "-e", `
const assert=require('node:assert/strict'),vm=require('node:vm');
let opts, events=[];
const window={addEventListener(name,fn){assert.equal(name,'DOMContentLoaded');fn()},playground(o){opts=o}};
const document={querySelector(){return {classList:{add(){}}}}};
const $=s=>({val(v){assert.equal(s,'.js-playgroundToysEl');assert.equal(v,'hello.go');return this},trigger(e){events.push(e)}});
vm.runInNewContext(require('node:fs').readFileSync(0,'utf8'),{window,document,$});
assert.equal(opts.shareEl,'.js-playgroundShareEl');
assert.ok(!opts.enableShortcuts,'share-and-save shortcut enabled');
assert.equal(opts.runEl,'.js-playgroundRunEl');
assert.equal(opts.toysEl,'.js-playgroundToysEl');
assert.deepEqual(events,['change']);
`)
	cmd.Stdin = bytes.NewReader(initializer)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Homepage initializer contract: %v\n%s", err, out)
	}
}
