// Copyright 2026 The go-tour-i18n Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/tour"
	"golang.org/x/net/websocket"
)

// The original 73 topics are recorded in upstream tour/tools/mapping.old
// (05a227d5930e). Routes here are the current sections for those topics.
// Removed topics and the two former module headings use the historical fallback.
var legacyTourRoutes = strings.Fields(`
welcome/1 welcome/2
basics/1 basics/2 basics/3 basics/4 basics/5 basics/6 basics/7 basics/8 basics/9 basics/10 basics/11 basics/13 basics/15 basics/16
flowcontrol/1 flowcontrol/2 flowcontrol/3 flowcontrol/4 flowcontrol/5 flowcontrol/6 flowcontrol/7 flowcontrol/8
moretypes/2 moretypes/3 moretypes/1 moretypes/5 - moretypes/6 moretypes/7 moretypes/10 moretypes/13 moretypes/12
moretypes/16 moretypes/17 moretypes/18 moretypes/19 moretypes/20 moretypes/21 moretypes/22 moretypes/23 moretypes/24 moretypes/25 moretypes/26
flowcontrol/9 flowcontrol/10 flowcontrol/11 - -
methods/1 methods/3 methods/4 methods/9 methods/10 methods/19 methods/20 - - methods/24 methods/25 methods/23 -
concurrency/1 concurrency/2 concurrency/3 concurrency/4 concurrency/5 concurrency/6 concurrency/7 concurrency/8 concurrency/10 concurrency/11
`)

func TestTourLegacyAnchorAndKeyboardInBrowser(t *testing.T) {
	chrome := browserTestChrome(t)
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	current, err := i18n.BuildSourceCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := i18n.ReadCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := i18n.HydrateCatalogSources(catalog, current); err != nil {
		t.Fatal(err)
	}
	projection, err := i18n.BuildLocaleProjection(root, catalog, "zh-CN", filepath.Join(t.TempDir(), "projection"))
	if err != nil {
		t.Fatal(err)
	}
	restoreTourRuntimeAfterTest(t)
	handler, err := tour.NewPreviewHandler(os.DirFS(projection.ContentDir), "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	// Exercise the real browser transport against deterministic local
	// Playground responses. This test never calls an external Playground.
	var compiled, formatted atomic.Int32
	server := newIPv4TestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/_/compile":
			compiled.Add(1)
			select {
			case <-r.Context().Done():
			case <-time.After(2 * time.Second):
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"Events":[],"Status":0}`))
			}
		case "/_/fmt":
			formatted.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{"Body": r.FormValue("body") + "\n// fixture format\n", "Error": ""})
		default:
			handler.ServeHTTP(w, r)
		}
	}))
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(chrome, "--headless=new", "--no-sandbox", "--disable-gpu", "--disable-dev-shm-usage",
		"--disable-background-networking", "--disable-extensions", "--no-first-run",
		"--user-data-dir="+filepath.Join(t.TempDir(), "chrome"),
		"--remote-debugging-address=127.0.0.1", "--remote-debugging-port="+fmt.Sprint(port), "--remote-allow-origins=*",
		"--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1, EXCLUDE localhost", "about:blank")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		done := make(chan struct{})
		go func() { _ = cmd.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			_ = cmd.Process.Kill()
			<-done
		}
	})
	var page struct {
		WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
	}
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(30 * time.Millisecond) {
		request, err := http.NewRequest(http.MethodPut, fmt.Sprintf("http://127.0.0.1:%d/json/new?about:blank", port), nil)
		if err != nil {
			t.Fatal(err)
		}
		response, err := http.DefaultClient.Do(request)
		if err == nil {
			err = json.NewDecoder(response.Body).Decode(&page)
			response.Body.Close()
			if err == nil && page.WebSocketDebuggerURL != "" {
				break
			}
		}
	}
	if page.WebSocketDebuggerURL == "" {
		t.Fatal("Chrome DevTools endpoint unavailable")
	}
	ws, err := websocket.Dial(page.WebSocketDebuggerURL, "", "http://localhost")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = websocket.Message.Send(ws, `{"id":999999,"method":"Browser.close"}`)
		_ = ws.Close()
	})
	var callID int
	call := func(method string, params any) json.RawMessage {
		callID++
		_ = ws.SetDeadline(time.Now().Add(20 * time.Second))
		return cdpCall(t, ws, callID, method, params)
	}
	eval := func(expression string) json.RawMessage {
		response := call("Runtime.evaluate", map[string]any{"expression": expression, "returnByValue": true})
		var envelope struct {
			Result struct {
				Value json.RawMessage `json:"value"`
			} `json:"result"`
			Exception json.RawMessage `json:"exceptionDetails"`
		}
		if err := json.Unmarshal(response, &envelope); err != nil {
			t.Fatal(err)
		}
		if len(envelope.Exception) != 0 {
			t.Fatalf("JavaScript %s: %s", expression, envelope.Exception)
		}
		return envelope.Result.Value
	}
	wait := func(expression string) {
		t.Helper()
		for deadline := time.Now().Add(8 * time.Second); time.Now().Before(deadline); time.Sleep(30 * time.Millisecond) {
			if string(eval(expression)) == "true" {
				return
			}
		}
		t.Fatalf("browser condition failed: %s; route=%s; DOM=%s", expression, eval("location.href"), eval("JSON.stringify({errors:window.testErrors,events:window.testEvents,active:document.activeElement?.outerHTML.slice(0,400),trigger:document.querySelector('[table-of-contents-button] button')?.outerHTML.slice(0,600),scope:typeof angular.element(document.querySelector('[table-of-contents-button]')).scope().toggleTOC,toc:document.querySelector('[table-of-contents]')?.outerHTML.slice(0,1400),view:document.querySelector('[ng-view]')?.outerHTML.slice(0,1000),editor:!!document.querySelector('.CodeMirror')})"))
	}
	navigate := func(path, expected string) {
		t.Helper()
		call("Page.navigate", map[string]any{"url": server.URL + path})
		wait(fmt.Sprintf("location.pathname === %q && location.hash === '' && document.documentElement.getAttribute('data-tour-rendered-route') === %q", expected, expected))
	}
	key := func(key, code string, number int) {
		t.Helper()
		down := map[string]any{"type": "rawKeyDown", "key": key, "code": code, "windowsVirtualKeyCode": number, "nativeVirtualKeyCode": number}
		if key == "Enter" || key == " " {
			down["type"] = "keyDown"
			if key == "Enter" {
				down["text"] = "\r"
			} else {
				down["text"] = " "
			}
		}
		call("Input.dispatchKeyEvent", down)
		call("Input.dispatchKeyEvent", map[string]any{"type": "keyUp", "key": key, "code": code, "windowsVirtualKeyCode": number, "nativeVirtualKeyCode": number})
	}
	focus := func(selector string) {
		t.Helper()
		wait(fmt.Sprintf("!!document.querySelector(%q) && document.querySelector(%q).offsetWidth > 0", selector, selector))
		eval(fmt.Sprintf("document.querySelector(%q).focus()", selector))
		wait(fmt.Sprintf("document.activeElement === document.querySelector(%q)", selector))
	}
	click := func(selector string) {
		t.Helper()
		var point struct{ X, Y float64 }
		if err := json.Unmarshal(eval(fmt.Sprintf("(() => {const r=document.querySelector(%q).getBoundingClientRect();return {X:r.x+r.width/2,Y:r.y+r.height/2};})()", selector)), &point); err != nil {
			t.Fatal(err)
		}
		for _, event := range []string{"mousePressed", "mouseReleased"} {
			call("Input.dispatchMouseEvent", map[string]any{"type": event, "x": point.X, "y": point.Y, "button": "left", "clickCount": 1})
		}
	}
	call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": "window.testErrors=[]; const log=console.error; console.error=(...a)=>{window.testErrors.push(a.map(String).join(' '));log.apply(console,a);}; window.addEventListener('error',e=>window.testErrors.push(e.message));"})
	call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1280, "height": 800, "deviceScaleFactor": 1, "mobile": false})
	if len(legacyTourRoutes) != 73 {
		t.Fatal("incomplete historical topic inventory")
	}
	for i, route := range legacyTourRoutes {
		if route == "-" {
			route = "welcome/1"
		}
		navigate(fmt.Sprintf("/tour/#%d", i+1), "/tour/"+route)
	}
	for _, hash := range []string{"0", "74", "unknown"} {
		navigate("/tour/#"+hash, "/tour/welcome/1")
	}
	t.Log("all 73 historical anchors and 3 unknown anchors reached expected rendered route")

	navigate("/tour/basics/11", "/tour/basics/11")
	wait("!!document.querySelector('.CodeMirror') && !!document.querySelector('.toc-lesson-toggle')")
	const button = "[table-of-contents-button] button"
	eval(`window.testEvents=[]; window.testErrors=[]; document.addEventListener('click',e=>window.testEvents.push('click '+e.target.outerHTML.slice(0,100)),true); document.addEventListener('keydown',e=>window.testEvents.push('key '+e.key+' '+e.target.tagName),true); window.addEventListener('error',e=>window.testErrors.push(e.message)); true`)
	focus(".header-toggleTheme")
	key("Tab", "Tab", 9)
	wait("document.activeElement.matches('[table-of-contents-button] button') && document.activeElement.getAttribute('aria-label').length > 0 && getComputedStyle(document.activeElement).outlineStyle === 'solid'")
	key("Enter", "Enter", 13)
	wait("document.querySelector('[table-of-contents-button] button').getAttribute('aria-expanded') === 'true' && document.querySelector('#tour-toc').offsetWidth > 0")
	focus("#toc-l-moretypes button")
	wait("document.activeElement.getAttribute('aria-expanded') === 'false' && document.querySelector('#toc-pages-moretypes').offsetHeight === 0")
	key(" ", "Space", 32)
	wait("document.activeElement.getAttribute('aria-expanded') === 'true' && document.querySelector('#toc-pages-moretypes').offsetHeight > 0")
	key("Tab", "Tab", 9)
	wait("document.activeElement.matches('#toc-pages-moretypes a')")
	key("Escape", "Escape", 27)
	wait("document.activeElement.matches('[table-of-contents-button] button') && document.activeElement.getAttribute('aria-expanded') === 'false' && document.querySelector('#tour-toc').offsetWidth === 0")
	click(button)
	wait("document.querySelector('#tour-toc').offsetWidth > 0")
	click(button)
	wait("document.querySelector('#tour-toc').offsetWidth === 0")
	eval("window.open = url => {window.testFeedbackURL=url;}; true")
	focus(button)
	key("Tab", "Tab", 9)
	wait("document.activeElement.matches('[feedback-button] button') && document.activeElement.getAttribute('aria-label').length > 0")
	key(" ", "Space", 32)
	wait("window.testFeedbackURL === 'https://github.com/shuijingwan/go-tour-i18n/issues'")

	// Current lessons have at most one .play per page. Add a second file
	// only to this in-memory teaching fixture to exercise file switching.
	eval(`(() => {const scope=angular.element(document.querySelector('#explorer')).scope();const files=scope.$eval('toc.lessons[lessonId].Pages[curPage-1].Files');files.push({Name:'test-second.go',Hash:'keyboard-fixture',Content:'package main\n',OrigContent:'package main\n'});scope.$digest();return files.length === 2;})()`)
	wait("document.querySelector('#explorer button:nth-of-type(2)').textContent === 'test-second.go'")
	focus("#explorer button:first-child")
	wait("document.activeElement.getAttribute('aria-pressed') === 'true'")
	key("Tab", "Tab", 9)
	wait("document.activeElement.textContent === 'test-second.go'")
	key("Enter", "Enter", 13)
	wait("document.activeElement.getAttribute('aria-pressed') === 'true' && document.querySelector('#explorer button:first-child').getAttribute('aria-pressed') === 'false' && document.querySelector('.CodeMirror').CodeMirror.getValue() === 'package main\\n'")
	key("Tab", "Tab", 9)
	wait("document.activeElement.matches('.syntax-checkbox') && document.activeElement.getAttribute('aria-label').length > 0")
	for _, selector := range []string{".syntax-checkbox", ".imports-checkbox"} {
		focus(selector)
		eval("window.testPriorPressed = document.activeElement.getAttribute('aria-pressed'); true")
		key(" ", "Space", 32)
		wait("document.activeElement.getAttribute('aria-pressed') !== window.testPriorPressed")
		key("Enter", "Enter", 13)
		wait("document.activeElement.getAttribute('aria-pressed') === window.testPriorPressed")
	}
	// Switch back to the real source example and verify real editor actions.
	focus("#explorer button:first-child")
	key("Enter", "Enter", 13)
	eval("window.testOriginal = document.querySelector('.CodeMirror').CodeMirror.getValue(); true")
	focus("#format")
	key("Enter", "Enter", 13)
	wait("document.querySelector('.CodeMirror').CodeMirror.getValue().endsWith('// fixture format\\n')")
	focus("#reset")
	key(" ", "Space", 32)
	wait("document.querySelector('.CodeMirror').CodeMirror.getValue() === window.testOriginal")
	focus("#run")
	key("Enter", "Enter", 13)
	wait("document.activeElement.id === 'kill' && document.activeElement.offsetWidth > 0")
	key(" ", "Space", 32)
	wait("document.activeElement.id === 'run' && document.activeElement.offsetWidth > 0")
	if compiled.Load() != 1 || formatted.Load() != 1 {
		t.Fatalf("local Playground calls compile=%d format=%d", compiled.Load(), formatted.Load())
	}

	call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 375, "height": 800, "deviceScaleFactor": 1, "mobile": true})
	navigate("/tour/moretypes/1", "/tour/moretypes/1")
	focus(button)
	key("Enter", "Enter", 13)
	wait("document.querySelector('#tour-toc').offsetWidth > 0 && document.querySelector('#editor-container').offsetWidth === 0")
	focus("#toc-l-basics button")
	key("Enter", "Enter", 13)
	focus("#toc-pages-basics a")
	key("Enter", "Enter", 13)
	wait("location.pathname === '/tour/basics/1' && document.querySelector('#tour-toc').offsetWidth === 0 && document.querySelector('#editor-container').offsetWidth > 0")
	t.Log("native Tab, Enter, Space, Escape, mouse, mobile TOC navigation, feedback and editor controls passed")
}
