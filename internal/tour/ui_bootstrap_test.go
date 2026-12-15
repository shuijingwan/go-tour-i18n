package tour

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/tour/ui"
)

func TestSharedUIMessagesBootstrapContract(t *testing.T) {
	runtime, err := fs.ReadFile(contentTour, "js/playground.js")
	if err != nil {
		t.Fatal(err)
	}
	consumers := regexp.MustCompile(`window\.__tourUIMessages\['([^']+)'\]`).FindAllSubmatch(runtime, -1)
	if len(consumers) == 0 {
		t.Fatal("missing runtime message consumers")
	}
	for _, locale := range []string{"zh-CN", "fr-FR"} {
		catalog, err := ui.Load(locale)
		if err != nil {
			t.Fatal(err)
		}
		got, err := UIMessagesBootstrap(locale)
		if err != nil {
			t.Fatal(err)
		}
		want, err := jsI18nBootstrap(catalog)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatal("shared bootstrap differs from original Tour bytes", err)
		}
		var messages map[string]string
		body := strings.TrimSuffix(strings.TrimPrefix(string(got), "window.__tourUIMessages = "), ";\n")
		if err := json.Unmarshal([]byte(body), &messages); err != nil {
			t.Fatal(err)
		}
		if len(messages) != len(jsI18nKeys) {
			t.Fatal("shared key set differs from Tour authority")
		}
		for _, match := range consumers {
			key := string(match[1])
			if value, err := catalog.Plain(key); err != nil || messages[key] != value || messages[key] == "" {
				t.Fatal("runtime message not bound to target locale", locale, key, err)
			}
		}
	}
}

func TestSharedUIMessagesBootstrapFailClosed(t *testing.T) {
	if _, err := UIMessagesBootstrap("zz-UNKNOWN"); err == nil {
		t.Fatal("unsupported locale fell back to English")
	}
	catalog, err := ui.Load("zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range jsI18nKeys {
		message := catalog.Messages[key]
		delete(catalog.Messages, key)
		if _, err := jsI18nBootstrap(catalog); err == nil {
			t.Fatal("missing runtime message accepted", key)
		}
		catalog.Messages[key] = message
	}
}

func TestSharedUIMessagesBootstrapScriptEscaping(t *testing.T) {
	catalog, err := ui.Load("zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	const text = "quotes: \" ' <>& </script><script>window.injected=true</script> \u2028 \u2029"
	catalog.Messages["execution.exited"] = ui.Message{Kind: "plain", Text: text}
	bootstrap, err := jsI18nBootstrap(catalog)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.ContainsAny(bootstrap, "<>&") || !bytes.Contains(bootstrap, []byte(`\u003c/script\u003e`)) {
		t.Fatal("bootstrap is unsafe inside an HTML script")
	}
	cmd := exec.Command("node", "-e", `const vm=require('node:vm'),assert=require('node:assert/strict');const p=JSON.parse(require('node:fs').readFileSync(0,'utf8'));const c={window:{}};vm.createContext(c);vm.runInContext(p.code,c);assert.equal(c.window.__tourUIMessages['execution.exited'],p.text);assert.equal(c.window.injected,undefined);`)
	input, _ := json.Marshal(map[string]string{"code": string(bootstrap), "text": text})
	cmd.Stdin = bytes.NewReader(input)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("safe bootstrap execution: %v\n%s", err, out)
	}
}

// Exercise the actual Format controller, HTTP service and locale lookup with
// a simulated HTTP promise. Transport failure is distinct from Go diagnostics.
func TestTourFormatRuntimeLocalization(t *testing.T) {
	controllers, err := fs.ReadFile(contentTour, "tour/static/js/controllers.js")
	if err != nil {
		t.Fatal(err)
	}
	services, err := fs.ReadFile(contentTour, "tour/static/js/services.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		locale, communicationError string
	}{
		{"zh-CN", "与远程服务器通信时出错。"},
		{"en", "Error communicating with remote server."},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			bootstrap, err := UIMessagesBootstrap(tc.locale)
			if err != nil {
				t.Fatal(err)
			}
			input, err := json.Marshal(map[string]string{
				"bootstrap": string(bootstrap), "controllers": string(controllers),
				"services": string(services), "communicationError": tc.communicationError,
			})
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("node", "-e", tourFormatRuntimeHarness)
			cmd.Stdin = bytes.NewReader(input)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("Format runtime behavior: %v\n%s", err, out)
			}
		})
	}
}

const tourFormatRuntimeHarness = `
const assert = require('node:assert/strict');
const vm = require('node:vm');
const p = JSON.parse(require('node:fs').readFileSync(0, 'utf8'));
const factories = {}, controllers = {};
const angularModule = {
    factory(name, definition) { factories[name] = definition.at(-1); return this; },
    controller(name, definition) { controllers[name] = definition.at(-1); return this; }
};
let output = '';
const $ = selector => {
    assert.equal(selector, '.output.active');
    return {html(value) { output = value; }};
};
$.param = params => new URLSearchParams(params).toString();
const context = {
    angular: {module() { return angularModule; }},
    window: {}, $, playgroundURL: path => path
};
vm.createContext(context);
for (const source of [p.bootstrap, p.services, p.controllers]) {
    vm.runInContext(source, context);
}
const i18n = factories.i18n(context.window.__tourUIMessages);
assert.equal(i18n.l('execution.communication_error'), p.communicationError);
const original = 'package main\nfunc main(){}\n';
const formatted = 'package main\n\nfunc main() {}\n';
const diagnostic = "prog.go:3:1: expected declaration, found '}'";
const pre = (mode, text) => '<pre class="' + mode + '">' + text + '</pre>';
async function exercise(response, rejection, expectedOutput, expectedContent, imports) {
    const file = {Name: 'prog.go', Content: original, OrigContent: original, Hash: 'fixture'};
    const scope = {$watch() {}};
    let calls = 0;
    const fmt = factories.fmt({
        post(url, body, config) {
            calls++;
            assert.equal(url, '/_/fmt');
            assert.equal(config.headers['Content-Type'], 'application/x-www-form-urlencoded');
            const params = new URLSearchParams(body);
            assert.equal(params.get('body'), original);
            assert.equal(params.get('imports'), String(imports));
            return rejection ? Promise.reject(response) : Promise.resolve(response);
        }
    });
    controllers.EditorCtrl(scope, {lessonId: 'lesson', pageNumber: '1'},
        {path() {}}, {}, {lesson: {Pages: [{Files: [file]}]}}, i18n,
        () => { throw new Error('Format called Run'); }, fmt, {imports, paint() {}},
        {trackView() {}}, {set() {}}, {page() {}}, {});
    scope.format();
    assert.equal(output, pre('info', i18n.l('execution.waiting')));
    await Promise.resolve();
    assert.equal(calls, 1);
    assert.equal(output, expectedOutput);
    assert.equal(file.Content, expectedContent);
    assert.equal(file.OrigContent, original);
}
(async () => {
    for (const status of [0, 502]) {
        await exercise({status, data: 'unlocalized rejection'}, true,
            pre('stderr', p.communicationError), original, false);
    }
    await exercise({data: {Error: diagnostic, Body: formatted}}, false,
        pre('stderr', diagnostic), original, true);
    await exercise({data: {Error: '', Body: formatted}}, false, '', formatted, true);
})().catch(err => { console.error(err); process.exitCode = 1; });
`
