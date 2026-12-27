package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/releasecontract"
)

func TestPublishReviewedBuildNeverFallsBack(t *testing.T) {
	base := []string{"--locale", "de-DE", "--output", "bundle", "--published-at", testPublishedAt}
	id := strings.Repeat("e", 64)
	for _, extra := range [][]string{
		{"--input-build=", "--build-identity="},
		{"--input-build=first", "--input-build=second", "--build-identity", id},
		{"--input-build=first", "--build-identity", id, "--build-identity", id},
		{"--input-build=first", "--input-build=", "--build-identity="},
	} {
		if _, err := parsePublishOptions(append(append([]string{}, base...), extra...)); err == nil {
			t.Error("an ambiguous reviewed build was accepted", extra)
		}
	}
}

func TestPublishBatchSealedExactLocaleSet(t *testing.T) {
	root, catalog := publishBatchReadinessFixture(t)
	installPublishBatchFakes(t)
	publishBatchRepositoryIdentity = func(string) (string, error) { return batchTestHead, nil }
	out := t.TempDir()
	path := filepath.Join(t.TempDir(), "accepted = one")
	a, b := strings.Repeat("a", 64), strings.Repeat("b", 64)
	de := "de-DE=" + a + "=" + path
	second := filepath.Join(t.TempDir(), "second")
	for _, dir := range []string{path, second} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	fr := "fr-FR=" + b + "=" + second
	parse := func(builds ...string) (publishBatchOptions, error) {
		args := []string{"--output-root", out, "--json", "--locale", "de-DE", "--locale", "fr-FR"}
		for _, v := range builds {
			args = append(args, "--sealed-build", v)
		}
		return parsePublishBatchOptions(args)
	}
	for _, bad := range [][]string{{de}, {de, de}, {"", fr}, {de, fr, de}, {fr, "es-ES=" + a + "=/wrong"}, {fr, "de-DE=" + a + "="}, {de, "fr-FR=not-full=/wrong"}, {de, "fr-FR=" + strings.ToUpper(b) + "=/wrong"}} {
		if _, err := parse(bad...); err == nil {
			t.Errorf("non-exact binding accepted %q", bad)
		}
	}
	options, err := parse(fr, de)
	if err != nil {
		t.Fatal(err)
	}
	var seen []publishOptions
	publishBatchBundle = func(_ string, _ *i18n.Catalog, o publishOptions) error {
		seen = append(seen, o)
		return nil
	}
	var output bytes.Buffer
	if _, err := executePublishBatch(root, catalog, options, &output); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 2 || seen[0].Locale != "de-DE" || seen[0].InputBuild != path || seen[0].BuildIdentity != a || seen[1].Locale != "fr-FR" || seen[1].BuildIdentity != b || !strings.HasSuffix(seen[1].InputBuild, "/second") {
		t.Fatalf("ordered publish lost a sealed input %#v", seen)
	}
	var summary struct {
		Releases []struct {
			Input string `json:"input_build_sha256"`
		} `json:"releases"`
	}
	if err := json.Unmarshal(output.Bytes(), &summary); err != nil || len(summary.Releases) != 2 || summary.Releases[0].Input != a || summary.Releases[1].Input != b {
		t.Fatal("missing input identity in JSON summary", output.String(), err)
	}
}

// The first output must not mutate the second locale's sealed input,
// even if that locale would fail its own checks later in the batch.
func TestPublishBatchProtectsLaterReviewedInput(t *testing.T) {
	root, c := publishBatchReadinessFixture(t)
	installPublishBatchFakes(t)
	publishBatchRepositoryIdentity = func(string) (string, error) { return batchTestHead, nil }
	first, later, out := t.TempDir(), t.TempDir(), t.TempDir()
	alias, child := filepath.Join(t.TempDir(), "alias"), filepath.Join(later, "output")
	if err := os.Symlink(later, alias); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	calls := 0
	publishBatchBundle = func(string, *i18n.Catalog, publishOptions) error {
		calls++
		return nil
	}
	for _, tc := range []struct{ out, input string }{
		{later, later}, {child, later}, {out, alias}, {out, filepath.Join(alias, "output")}, {out, first},
	} {
		calls = 0
		o := publishBatchOptions{OutputRoot: tc.out, Locales: []string{"de-DE", "fr-FR"}, Builds: map[string]sealedBuildInput{
			"de-DE": {Path: first, Identity: strings.Repeat("1", 64)},
			"fr-FR": {Path: tc.input, Identity: strings.Repeat("2", 64)},
		}}
		if _, err := executePublishBatch(root, c, o, &bytes.Buffer{}); err == nil || calls != 0 {
			t.Errorf("unsafe cross-locale publish path reached %d publications: %v", calls, err)
		}
	}
}

// Exercise the real staging and currentness path. The private fixture uses
// distinguishable (still valid) JSON whitespace, which a new render loses.
// Stop at the compiler boundary. No production binary, browser or deployment.
func TestPublishBatchReviewedPayload(t *testing.T) {
	defer contentidentity.BeginMemoization()()
	root, catalog := publishTestCatalog(t)
	installPublishBatchFakes(t)
	publishBatchRepositoryIdentity = func(string) (string, error) { return batchTestHead, nil }
	original := buildProductionBinary
	t.Cleanup(func() { buildProductionBinary = original })
	build, output := t.TempDir(), t.TempDir()
	const locale = "zh-CN"
	stageStarted := time.Now()
	_, art, err := buildReleaseContent(root, catalog, locale, build)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("fixture content capture %s", time.Since(stageStarted))
	// The logical successor uses a separate body. The physical input at
	// the original path must still be bound by its actual bytes.
	const source = "data/site-shell/translation.html"
	if art.Inputs[source] != releasecontract.Digest(courseContextRead(t, root, source)) {
		t.Fatal("source input differs from the captured physical file")
	}
	artifact := filepath.Join("_content", filepath.FromSlash(releasecontract.Path))
	raw := append(courseContextRead(t, build, artifact), []byte("\n \t\n")...)
	courseContextWrite(t, build, artifact, raw)
	seal := func() string {
		sums, err := releasecontract.Checksums(build)
		if err != nil {
			t.Fatal(err)
		}
		courseContextWrite(t, build, "SHA256SUMS", sums)
		return releasecontract.Digest(sums)
	}
	identity := seal()
	compile := errors.New("fixture stop at compiler")
	calls := 0
	buildProductionBinary = func(_, gotLocale, binary string) error {
		calls++
		staging := filepath.Dir(filepath.Dir(binary))
		if gotLocale != locale || !bytes.Equal(raw, courseContextRead(t, staging, artifact)) {
			t.Fatal("reviewed Site payload was rebuilt or changed")
		}
		for _, name := range []string{"build.json", "SHA256SUMS"} {
			if _, err := os.Lstat(filepath.Join(staging, name)); !os.IsNotExist(err) {
				t.Fatal(name, err)
			}
		}
		return compile
	}
	runBatch := func(id string) error {
		o, err := parsePublishBatchOptions([]string{"--locale", locale, "--output-root", output, "--sealed-build", locale + "=" + id + "=" + build})
		if err != nil {
			return err
		}
		_, err = executePublishBatch(root, catalog, o, &bytes.Buffer{})
		return err
	}
	stageStarted = time.Now()
	if err := runBatch(identity); !errors.Is(err, compile) || calls != 1 {
		t.Fatalf("reviewed build did not reach compiler exactly once: %v / %d", err, calls)
	}
	t.Logf("first reviewed publication to compiler %s", time.Since(stageStarted))
	if got, err := releasecontract.VerifyChecksums(build); err != nil || got != identity {
		t.Fatal(got, err)
	}
	if err := runBatch(strings.Repeat("a", 64)); err == nil || calls != 1 {
		t.Fatal("wrong SHA", err)
	}
	if err := publishBundle(root, catalog, publishOptions{Locale: "en-GB", InputBuild: build, BuildIdentity: identity, PublishedAt: testPublishedAt, Output: filepath.Join(output, "wrong")}); err == nil || !strings.Contains(err.Error(), "locale") || calls != 1 {
		t.Fatal("wrong locale", err)
	}
	// Exercise the single CLI with the same distinct bytes and compiler
	// hook. An unsafe path must fail before staging in the reviewed tree.
	runSingle := func(input, dest string) error {
		return publishLocale(root, catalog, []string{"--locale", locale, "--published-at", testPublishedAt,
			"--output", dest, "--input-build", input, "--build-identity", identity})
	}
	single := filepath.Join(output, "single")
	link := filepath.Join(t.TempDir(), "build-link")
	if err := os.Symlink(build, link); err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{{link, single}, {build, filepath.Join(build, "release")}, {build, filepath.Join(link, "release")}} {
		if err := runSingle(pair[0], pair[1]); err == nil || calls != 1 {
			t.Fatalf("unsafe single-publish path %q reached compiler or succeeded: %v", pair, err)
		}
	}
	if err := runSingle(build, single); !errors.Is(err, compile) || calls != 2 {
		t.Fatalf("single publication changed or rejected the reviewed payload: %v / %d", err, calls)
	}
	if got, err := releasecontract.VerifyChecksums(build); err != nil || got != identity {
		t.Fatal("reviewed input changed during single publication", got, err)
	}
	courseContextWrite(t, build, artifact, append(bytes.Clone(raw), '\n'))
	if err := runBatch(identity); err == nil || calls != 2 {
		t.Fatal("changed build", err)
	}
	courseContextWrite(t, build, artifact, raw)
	// Coherent sealed bytes, but a stale compiler input. Neither a new SHA
	// nor a successful exact-set check is evidence of currentness.
	art.Inputs["go.mod"] = releasecontract.Digest([]byte("outdated compiler inputs"))
	if err := releasecontract.Write(filepath.Join(build, "_content"), art); err != nil {
		t.Fatal(err)
	}
	var desc releaseBuild
	if err := json.Unmarshal(courseContextRead(t, build, "build.json"), &desc); err != nil {
		t.Fatal(err)
	}
	desc.Identity = art.Identity
	courseContextWrite(t, build, "build.json", courseContextJSON(t, desc))
	if err := runBatch(seal()); err == nil || !strings.Contains(err.Error(), "STALE") || calls != 2 {
		t.Fatal("stale accepted or wrong rejection", err)
	}
	if files, err := os.ReadDir(output); err != nil || len(files) != 0 {
		t.Fatal("prepublication failure left output", files, err)
	}
}

func TestPublishBatchRejectsAliasedOutputRoot(t *testing.T) {
	root, c := publishBatchReadinessFixture(t)
	installPublishBatchFakes(t)
	publishBatchRepositoryIdentity = func(string) (string, error) { return batchTestHead, nil }
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	publishBatchBundle = func(string, *i18n.Catalog, publishOptions) error {
		t.Error("alias passed publication preflight")
		return fmt.Errorf("fixture stop")
	}
	if _, err := executePublishBatch(root, c, publishBatchOptions{Locales: []string{"de-DE"}, OutputRoot: filepath.Join(link, "locales")}, &bytes.Buffer{}); err == nil {
		t.Fatal("alias into repository accepted")
	}
}
