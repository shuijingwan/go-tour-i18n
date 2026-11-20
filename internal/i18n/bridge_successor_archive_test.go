package i18n

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHistoricalBridgeArchivedSurfaceAuthority(t *testing.T) {
	root := t.TempDir()
	const projection = "locales/zh-CN/candidates/fixture.article"
	old := []byte("historical canonical projection\n")
	member := "formal/surface-authority/" + sum(old) + ".txt"
	entries := []TransportBundleEntry{
		{Path: "formal/bridge.json", Data: []byte("immutable bridge authority\n")},
		{Path: "formal/candidate.article", Data: []byte("reviewed historical candidate\n")},
		{Path: "formal/raw.article", Data: []byte("historical protected response\n")},
		{Path: "formal/source.article", Data: []byte("canonical source\n")},
		{Path: member, Data: old},
	}
	paths := []string{
		"data/quality-check-reopens/zh-CN/fixture.json",
		"data/retranslation-runs/zh-CN/chatgpt-zh-CN-001/candidates/fixture.article",
		"data/retranslation-runs/zh-CN/chatgpt-zh-CN-001/raw-responses/fixture.article",
		"_content/fixture.article", projection,
	}
	m := GenerationBundleManifest{SchemaVersion: GenerationBundleSchemaVersion, Kind: "go-tour-i18n/generation-bundle", Locale: "zh-CN", BatchID: "chatgpt-zh-CN-001", TaskKind: "translation-unit-revision", UnitKind: UnitKindPage, Attempt: 1,
		ExpectedOutputs: []GenerationBundleExpectedOutput{{UnitID: "fixture", BundlePath: "outputs/fixture.article", InstallPath: "raw-responses/fixture.article"}}}
	var inputIdentity strings.Builder
	for i, e := range entries {
		f := NewTransportBundleFile(e.Path, paths[i], e.Data)
		m.Files = append(m.Files, f)
		inputIdentity.WriteString(f.BundlePath + "\x00" + f.SHA256 + "\x00")
		writeSnapshotSource(t, root, paths[i], e.Data)
	}
	m.InputIdentitySHA256 = sum([]byte(inputIdentity.String()))
	manifest := mustJSON(m)
	bundle, err := WriteDeterministicTransportBundle(manifest, entries)
	if err != nil {
		t.Fatal(err)
	}
	receipt := GenerationResultBundleManifest{SchemaVersion: GenerationResultBundleSchemaVersion, Kind: "go-tour-i18n/generation-result-bundle", Locale: m.Locale, BatchID: m.BatchID, TaskKind: m.TaskKind, Attempt: m.Attempt, Provider: "chatgpt", Model: FormalChatGPTGenerationModel,
		GenerationBundleSHA256: sum(bundle), InputIdentitySHA256: m.InputIdentitySHA256, GenerationManifest: NewTransportBundleFile("generation-manifest.json", "", manifest), Outputs: []TransportBundleFile{NewTransportBundleFile("outputs/fixture.article", "", entries[2].Data)}}
	// Use the same archive/inventory/import checks that precede the production
	// loop. The loop must not turn an archived input's origin path into a SHA oracle.
	bound := map[string]bool{}
	verify := func(archive []byte, r GenerationResultBundleManifest) error {
		original, files, err := readGenerationBundle(archive)
		if err != nil {
			return err
		}
		if err := checkImportedGenerationIdentity(r, original, archive, files); err != nil {
			return err
		}
		return checkHistoricalBridgeImportedInputs(original, files, func(path, sha string) ([]byte, error) {
			bound[path] = true
			_, b, err := readHistoricalBridgeReference(root, m.Locale, GlossaryArchiveReference{Path: path, SHA256: sha})
			return b, err
		})
	}
	current := []byte("legitimately advanced current projection\n")
	writeSnapshotSource(t, root, projection, current)
	if err := verify(bundle, receipt); err != nil {
		t.Fatal("immutable archive required today's mutable candidate", err)
	}
	if bound[projection] || !bound[paths[0]] || !bound[paths[1]] || !bound[paths[2]] || !bound[paths[3]] {
		t.Fatal("historical dependencies crossed the archive/current boundary", bound)
	}
	got, err := os.ReadFile(filepath.Join(root, projection))
	if err != nil || !bytes.Equal(got, current) {
		t.Fatal("historical read modified current projection", err)
	}
	for _, field := range []string{"archive-sha", "manifest-sha", "batch", "task", "attempt", "input-identity"} {
		t.Run(field, func(t *testing.T) {
			bad := receipt
			switch field {
			case "archive-sha":
				bad.GenerationBundleSHA256 = sum([]byte("wrong archive"))
			case "manifest-sha":
				bad.GenerationManifest.SHA256 = sum([]byte("wrong manifest"))
			case "batch":
				bad.BatchID = "chatgpt-zh-CN-002"
			case "task":
				bad.TaskKind = "translation-unit-retry"
			case "attempt":
				bad.Attempt++
			case "input-identity":
				bad.InputIdentitySHA256 = sum([]byte("wrong inputs"))
			}
			if err := verify(bundle, bad); err == nil {
				t.Fatal("import/archive identity drift accepted")
			}
		})
	}
	t.Run("archive-member-tamper", func(t *testing.T) {
		bad := append([]TransportBundleEntry(nil), entries...)
		bad[len(bad)-1].Data = append(bytes.Clone(old), 'x')
		archive, err := WriteDeterministicTransportBundle(manifest, bad)
		if err != nil {
			t.Fatal(err)
		}
		// Even a resealed ZIP SHA cannot conceal a logical member/hash mismatch.
		r := receipt
		r.GenerationBundleSHA256 = sum(archive)
		if err := verify(archive, r); err == nil {
			t.Fatal("tampered archive member accepted")
		}
	})
	t.Run("not-a-content-addressed-Surface-member", func(t *testing.T) {
		bad := m
		bad.Files = append([]TransportBundleFile(nil), m.Files...)
		bad.Files[len(bad.Files)-1].BundlePath = "formal/surface-authority/unbound.txt"
		var aggregate strings.Builder
		for _, f := range bad.Files {
			aggregate.WriteString(f.BundlePath + "\x00" + f.SHA256 + "\x00")
		}
		bad.InputIdentitySHA256 = sum([]byte(aggregate.String()))
		payload := append([]TransportBundleEntry(nil), entries...)
		payload[len(payload)-1].Path = bad.Files[len(bad.Files)-1].BundlePath
		manifest := mustJSON(bad)
		archive, err := WriteDeterministicTransportBundle(manifest, payload)
		if err != nil {
			t.Fatal(err)
		}
		r := receipt
		r.GenerationBundleSHA256, r.InputIdentitySHA256 = sum(archive), bad.InputIdentitySHA256
		r.GenerationManifest = NewTransportBundleFile("generation-manifest.json", "", manifest)
		if err := verify(archive, r); err == nil {
			t.Fatal("arbitrary Surface prefix member accepted")
		}
	})
	for i, path := range paths[:4] {
		for _, mode := range []string{"tampered", "missing"} {
			t.Run(mode+"/"+path, func(t *testing.T) {
				defer writeSnapshotSource(t, root, path, entries[i].Data)
				if mode == "missing" {
					if err := os.Remove(filepath.Join(root, path)); err != nil {
						t.Fatal(err)
					}
				} else {
					writeSnapshotSource(t, root, path, []byte("tampered immutable evidence\n"))
				}
				if err := verify(bundle, receipt); err == nil {
					t.Fatal("immutable lineage/source/raw/candidate drift accepted")
				}
			})
		}
	}
}
