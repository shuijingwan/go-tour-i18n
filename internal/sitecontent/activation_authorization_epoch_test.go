package sitecontent

import (
	"bytes"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

func TestActivationScopeRejectsUnrelatedEpochDrift(t *testing.T) {
	a := SurfaceAsset{ID: "page", Package: "tour-v1", State: "carry", SourceSHA: "source", TargetSHA: "target",
		Evidence: []Reference{{"data/translation-authorizations/old.json", "old"}, {"data/ordinary.json", "original"}}}
	frozen := IntegratedSurfaceScope{
		Carried: []SurfaceAsset{a}, Routes: []string{"/original/"},
		Runtime: []Reference{{"production/identity.json", "runtime"}},
	}
	frozen.Identity = identity(frozen)
	for name, drift := range map[string]func(*IntegratedSurfaceScope){
		"route":   func(s *IntegratedSurfaceScope) { s.Routes = []string{"/different/"} },
		"runtime": func(s *IntegratedSurfaceScope) { s.Runtime = []Reference{{"production/identity.json", "different"}} },
		"source":  func(s *IntegratedSurfaceScope) { s.Carried[0].SourceSHA = "different" },
		"target":  func(s *IntegratedSurfaceScope) { s.Carried[0].TargetSHA = "different" },
		"ordinary-reference": func(s *IntegratedSurfaceScope) {
			s.Carried[0].Evidence[1].SHA256 = "different"
		},
	} {
		t.Run(name, func(t *testing.T) {
			now := frozen
			now.Carried = []SurfaceAsset{a}
			now.Carried[0].Evidence = slices.Clone(a.Evidence)
			now.Carried[0].Evidence[0] = Reference{"data/translation-authorizations/new.json", "new"}
			drift(&now)
			now.Identity = ""
			now.Identity = identity(now)
			if matches, err := activationScopeMatches(t.TempDir(), frozen, now); matches || err != nil {
				t.Fatalf("scope with unrelated drift reached the epoch verifier: %t %v", matches, err)
			}
		})
	}
}

func TestSurface005ActivationAuthorizationEpoch(t *testing.T) {
	if os.Getenv("GO_TOUR_SURFACE005_AUTHORIZATION_EPOCH") != "1" {
		t.Skip("requires the recorded Surface and both canonical authorization epochs")
	}
	defer contentidentity.BeginMemoization()()
	root := repositoryRoot(t)
	gate := Reference{"data/locale-language/zh-CN/surface/20261210-zh-CN-integrated-surface-005.json", "3e0fdb6fb3c83f655b1441590f9c9e847738f6ee970a0a23d83cfb969cfb7b7d"}
	var r IntegratedSurfaceReceipt
	if err := readReference(root, gate, &r); err != nil {
		t.Fatal(err)
	}
	old := Reference{"data/translation-authorizations/zh-CN/88337426ad44d3e7193d668a062bed7022c230691d97412be70a49703652b1a6/qc-011/c8b64ae2bdbe5f3f83873cc7c460eb35aa8c530dc3c8f041ab97583778c0d55e.json", "591d97d49ebb14e63604d5f0f572270eb6073399225a52b8eadd04d6443abe20"}
	now := Reference{"data/translation-authorizations/zh-CN/88337426ad44d3e7193d668a062bed7022c230691d97412be70a49703652b1a6/qc-011/6c2c5210658cb098d3bf8ad45550c3236a1b947265c8b9d34acd106d05a2c38a.json", "1d9585374e55bb87863499004c4b72ac91716786abbd4d321bb365b0f4cd59e0"}
	shell := Reference{"data/site-workflow/zh-CN/site-v2-shell/closure/32c8852dfad32512d3deac96c18afe28eba4c70325a74c4a6bbb54c9434adf19.json", "cf59f9042b60f27df170eb1bd3e92357919c0eedfebb25ff1ea0f29bf47a0df0"}
	before, err := readRegularReference(root, gate)
	if err != nil {
		t.Fatal(err)
	}
	// Reuse the exact delta established by the readonly scope diagnosis.
	// The actual consumer still runs coverage lineage and both epoch gates.
	build := func(_ string, locale string, closures []Reference) (*IntegratedSurfaceScope, error) {
		if locale != r.Scope.Locale || !reflect.DeepEqual(closures, r.Scope.Closures) {
			t.Fatal("unexpected Surface input")
		}
		projected := r.Scope
		projected.Carried = slices.Clone(projected.Carried)
		changed := 0
		for i := range projected.Carried {
			a := &projected.Carried[i]
			a.Evidence = slices.Clone(a.Evidence)
			for j, ref := range a.Evidence {
				if ref == old {
					a.Evidence[j] = now
					changed++
				}
			}
		}
		if changed != 470 {
			t.Fatalf("unexpected epoch reference count %d", changed)
		}
		projected.Identity = ""
		projected.Identity = identity(projected)
		return &projected, nil
	}
	got, err := requireIntegratedSurface(root, r.Scope.Locale, shell, build)
	if err != nil || got != gate {
		t.Fatalf("activation did not retain the reviewed receipt: %+v %v", got, err)
	}
	after, err := readRegularReference(root, gate)
	if err != nil || !bytes.Equal(after, before) {
		t.Fatalf("frozen receipt changed: %v", err)
	}
}
