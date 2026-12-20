package tour

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/shuijingwan/go-tour-i18n/internal/tour/ui"
)

func TestPlaygroundExitRuntime(t *testing.T) {
	runtime, err := fs.ReadFile(contentTour, "js/playground.js")
	if err != nil {
		t.Fatal(err)
	}
	services, err := fs.ReadFile(contentTour, "tour/static/js/services.js")
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := ui.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	for _, variant := range []string{"source", "formatter-fixture"} {
		t.Run(variant, func(t *testing.T) {
			// Distinct test markers exercise locale-dependent ordering and
			// punctuation without supplying any formal locale translation.
			if variant == "formatter-fixture" {
				catalog.Messages["execution.exited"] = ui.Message{Kind: "plain", Text: "EXIT。"}
				catalog.Messages["execution.exited_with_status"] = ui.Message{Kind: "plain", Text: "【{status}】EXIT。"}
				catalog.Messages["execution.timed_out"] = ui.Message{Kind: "plain", Text: "TIMEOUT。"}
			}
			bootstrap, err := jsI18nBootstrap(catalog)
			if err != nil {
				t.Fatal(err)
			}
			input, err := json.Marshal(map[string]string{"bootstrap": string(bootstrap), "runtime": string(runtime), "services": string(services), "variant": variant})
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("node", "-e", playgroundExitHarness)
			cmd.Stdin = bytes.NewReader(input)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("runtime exit behavior: %v\n%s", err, out)
			}
		})
	}
}

const playgroundExitHarness = `
const assert = require('node:assert/strict'), vm = require('node:vm');
const p = JSON.parse(require('node:fs').readFileSync(0, 'utf8'));
let pending, timers = new Map(), nextTimer = 0;
const factories = {};
const module = {factory(name, def) { factories[name] = def.at(-1); return this; }};
const window = {};
const c = {window, angular: {module() {return module;}},
    document: {createElement() {return {};}},
    $: {ajax(url, options) { assert.equal(url, '/_/compile?backend='); pending = options; }},
    setTimeout(fn, ms) { assert.equal(ms, 2); timers.set(++nextTimer, fn); return nextTimer; },
    clearTimeout(id) { timers.delete(id); }
};
vm.createContext(c);
for (const source of [p.bootstrap, p.runtime, p.services]) vm.runInContext(source, c);
const msg = window.__tourUIMessages;
const fixture = p.variant === 'formatter-fixture';
const exited = fixture ? 'EXIT。' : 'Program exited.';
const status = fixture ? '【1】EXIT。' : 'Program exited: 1.';
const timedOut = fixture ? 'TIMEOUT。' : 'Program exited: process took too long.';
assert.equal(msg['execution.exited'], exited);
assert.equal(msg['execution.timed_out'], timedOut);
function output() {
    const spans = [];
    const el = {scrollTop: 0, offsetHeight: 0, scrollHeight: 0, appendChild(s) {spans.push(s);}};
    Object.defineProperty(el, 'innerHTML', {set() {spans.length = 0;}});
    return {el, spans};
}
window.transport = c.HTTPTransport(true);
function exercise(data, expected, failure = false) {
    const {el, spans} = output(), highlights = [];
    let done = 0;
    const run = factories.run(window, {highlight(...args) {highlights.push(args);}});
    const job = run('package main', el, {path: 'main.go'}, () => done++);
    assert.equal(pending.type, 'POST');
    assert.equal(pending.data.withVet, true);
    assert.ok(pending.data.body.includes('package main'));
    if (failure) pending.error(); else pending.success(data);
    for (const [id, fn] of timers) {timers.delete(id); fn();}
    assert.deepEqual(spans.map(s => [s.className, s.innerHTML]), expected);
    assert.ok(done >= 1);
    return {job, highlights};
}
exercise({}, [['system', '\n' + exited]]);
exercise({Status: 1}, [['system', '\n' + status]]);
exercise({Errors: 'process took too long', Events: [
    {Kind: 'stdout', Message: 'process took too long <&>', Delay: 0},
    {Kind: 'stderr', Message: 'raw stderr', Delay: 2000000}
]}, [['stdout', 'process took too long &lt;&amp;&gt;'], ['stderr', 'raw stderr'], ['system', '\n' + timedOut]]);
exercise({Errors: 'process took too long', Status: 1}, [['system', '\n' + status]]);
assert.deepEqual(exercise({Errors: 'prog.go:7: raw <error>'}, [
    ['stderr', 'prog.go:7: raw &lt;error&gt;'], ['system', '\n' + msg['execution.build_failed']]
]).highlights, [['7','raw <error>']]);
exercise({VetErrors: 'raw vet diagnostic', Events: [{Kind:'stdout', Message:'output', Delay:0}]}, [
    ['stderr', 'raw vet diagnostic'], ['system', '\n' + msg['execution.vet_failed'] + '\n\n'],
    ['stdout', 'output'], ['system', '\n' + exited]
]);
exercise({IsTest: true, TestsFailed: 1}, [['system', '\n' + msg['execution.test_failed'].replace('{count}', 1)]]);
exercise({IsTest: true, TestsFailed: 2}, [['system', '\n' + msg['execution.tests_failed'].replace('{count}', 2)]]);
exercise({IsTest: true}, [['system', '\n' + msg['execution.tests_passed']]]);
exercise(null, [['stderr', msg['execution.communication_error']], ['system', '\n' + exited]], true);
// Local SocketTransport still supplies opaque status/diagnostic strings.
const local = output(), writer = c.PlaygroundOutput(local.el);
const rawReason = 'exit status 1: $& <error>';
writer({Kind:'end', Body:rawReason});
assert.equal(local.spans[0].innerHTML, '\n' + (fixture ? '【exit status 1: $&amp; &lt;error&gt;】EXIT。' : 'Program exited: exit status 1: $&amp; &lt;error&gt;.'));
// Killing a delayed playback still cancels the pending output and ends once.
const killed = output();
const job = window.transport.Run('package main', c.PlaygroundOutput(killed.el), {});
pending.success({Events:[{Kind:'stdout', Message:'late', Delay:2000000}]});
assert.equal(timers.size, 1);
job.Kill();
assert.equal(timers.size, 0);
assert.deepEqual(killed.spans.map(s => s.innerHTML), ['\n' + exited]);
`

func TestTourSurfaceProductHandlers(t *testing.T) {
	mux := http.NewServeMux()
	if _, err := initTour(mux, "HTTPTransport", "en", ""); err != nil {
		t.Fatal(err)
	}
	mux.HandleFunc("/", rootHandler)
	get := func(path string) string {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK {
			t.Fatalf("%s status %d", path, w.Code)
		}
		return w.Body.String()
	}
	for _, path := range []string{"/", "/tour/concurrency/7", "/tour/list"} {
		body := get(path)
		want := `class="gopherlogo" alt="Home"`
		if path == "/" {
			want = `class="site-logo" alt="Home"`
		}
		if !strings.Contains(body, want) {
			t.Errorf("%s lacks localized home link name", path)
		}
	}
	partial := get("/tour/static/partials/editor.html")
	for _, want := range []string{
		`<a href="#" class="prev-page" ng-click="prevPageClick($event)" aria-label="{{editorUI.previousPage}}">&lt;</a>`,
		`<a href="#" class="next-page" ng-click="nextPageClick($event)" aria-label="{{editorUI.nextPage}}">&gt;</a>`,
	} {
		if strings.Count(partial, want) != 1 {
			t.Errorf("page navigation contract missing: %s", want)
		}
	}
	var concurrency lesson
	if err := json.Unmarshal([]byte(get("/tour/lesson/concurrency")), &concurrency); err != nil {
		t.Fatal(err)
	}
	catalog, err := ui.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	alt, err := catalog.Plain("image.equivalent_binary_trees")
	if err != nil {
		t.Fatal(err)
	}
	body := concurrency.Pages[6].Content
	if !strings.Contains(body, `<img src="/tour/static/img/tree.png" alt="`+alt+`">`) {
		t.Fatal("concurrency/7 does not render the source-bound image alternative")
	}
	for i, page := range concurrency.Pages {
		if i != 6 && strings.Contains(page.Content, alt) {
			t.Fatalf("image alternative bound to wrong page %d", i+1)
		}
	}
	if len(get("/tour/static/img/tree.png")) == 0 {
		t.Fatal("teaching image missing")
	}
	script := get("/tour/script.js")
	for _, want := range []string{`"navigation.previous_page":"Previous page"`, `"navigation.next_page":"Next page"`, `"feedback.open":"Send feedback via GitHub Issues"`} {
		if !strings.Contains(script, want) {
			t.Errorf("script omits %s", want)
		}
	}
}

func TestExitStatusBootstrapRejectsMalformedPlaceholder(t *testing.T) {
	catalog, err := ui.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"EXIT.", "{status} {status}"} {
		catalog.Messages["execution.exited_with_status"] = ui.Message{Kind: "plain", Text: text}
		if _, err := jsI18nBootstrap(catalog); err == nil {
			t.Fatalf("accepted malformed status message %q", text)
		}
	}
}

// Exercise the actual Angular application, partials and lesson JSON served
// by initTour. Only the external feedback window is intercepted.
func TestTourSurfaceNavigationAndFeedbackInBrowser(t *testing.T) {
	if os.Getenv("GO_TOUR_RUN_BROWSER_TESTS") != "1" {
		t.Skip("set GO_TOUR_RUN_BROWSER_TESTS=1 to run the Chrome integration test")
	}
	chrome, err := exec.LookPath("google-chrome")
	if err != nil {
		t.Skip("google-chrome is not installed")
	}
	mux := http.NewServeMux()
	if _, err := initTour(mux, "HTTPTransport", "en", ""); err != nil {
		t.Fatal(err)
	}
	mux.HandleFunc("/", rootHandler)
	mux.Handle("/images/", http.FileServer(http.FS(contentTour)))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/tour/concurrency/7" {
			mux.ServeHTTP(w, r)
			return
		}
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, r)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(recorder.Code)
		_, _ = w.Write([]byte(strings.Replace(recorder.Body.String(), "</body>", "<script>"+tourSurfaceBrowserHarness+"</script></body>", 1)))
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, chrome, "--headless=new", "--no-sandbox", "--disable-gpu", "--disable-dev-shm-usage",
		"--disable-background-networking", "--no-first-run", "--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1",
		"--user-data-dir="+filepath.Join(t.TempDir(), "chrome-profile"), "--virtual-time-budget=8000", "--dump-dom", server.URL+"/tour/concurrency/7")
	output, err := cmd.CombinedOutput()
	if err != nil || !bytes.Contains(output, []byte(`data-tour-surface-test="PASS"`)) {
		t.Fatalf("Tour navigation/feedback browser regression: %v\n%s", err, output)
	}
}

const tourSurfaceBrowserHarness = `
const assertSurface = (condition, message) => { if (!condition) throw new Error(message); };
const opened = [];
window.open = url => { opened.push(url); };
const waitSurface = async predicate => {
    for (let i = 0; i < 200; i++) {
        if (predicate()) return;
        await new Promise(resolve => setTimeout(resolve, 20));
    }
    throw new Error('route or control did not render');
};
const route = path => document.documentElement.getAttribute('data-tour-rendered-route') === path;
const clickFeedback = () => {
    const control = document.querySelector('[feedback-button] .nav');
    assertSurface(control.title === 'Send feedback via GitHub Issues', 'feedback label');
    control.click();
    assertSurface(opened.at(-1) === 'https://github.com/shuijingwan/go-tour-i18n/issues', 'feedback destination');
};
(async () => {
    await waitSurface(() => route('/tour/concurrency/7') && document.querySelector('.prev-page') && document.querySelector('[feedback-button] .nav'));
    const logo = document.querySelector('.gopherlogo'), homeLink = logo.closest('a');
    assertSurface(homeLink.getAttribute('href') === '/' && logo.alt === 'Home', 'home link name or destination');
    homeLink.focus();
    assertSurface(document.activeElement === homeLink, 'home not keyboard focusable');
    const image = document.querySelector('.slide-content img[src="/tour/static/img/tree.png"]');
    assertSurface(image && image.alt.includes('same in-order sequence') && image.alt.includes('root 8'), 'teaching image alternative');
    clickFeedback();
    const previous = document.querySelector('.prev-page');
    assertSurface(previous.getAttribute('aria-label') === 'Previous page', 'previous label');
    previous.focus();
    assertSurface(document.activeElement === previous, 'previous not keyboard focusable');
    previous.click();
    await waitSurface(() => route('/tour/concurrency/6') && document.querySelector('.next-page'));
    const next = document.querySelector('.next-page');
    assertSurface(next.getAttribute('aria-label') === 'Next page', 'next label');
    next.focus();
    assertSurface(document.activeElement === next, 'next not keyboard focusable');
    next.click();
    await waitSurface(() => route('/tour/concurrency/7'));
    document.querySelector('a.logo[href="/tour/list"]').click();
    await waitSurface(() => route('/tour/list'));
    clickFeedback();
    assertSurface(opened.length === 2, 'unexpected feedback operations');
    document.body.setAttribute('data-tour-surface-test', 'PASS');
})().catch(err => document.body.setAttribute('data-tour-surface-test', 'FAIL: ' + err.message));
`
