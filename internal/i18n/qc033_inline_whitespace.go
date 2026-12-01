package i18n

import (
	"bytes"
	"fmt"
	"path/filepath"
)

func qc033InlineWhitespaceBatch(locale, batch string) bool {
	return locale == "zh-CN" && batch == "chatgpt-zh-CN-088"
}

func projectQC033InlineWhitespace(p protectedTranslation, lineage *bridgeResponseLineage, r RetranslationBatchUnit, selected *QualityCheckSnapshotUnit, raw, candidate []byte) (protectedTranslation, error) {
	const unit = "5b475205acbf5bd75bf05d04a110ff6d39bbc4e6b377943170aa2151ce86bed8"
	const findingSHA = "d27e5d1bdd12b31ba25fbcba288a396df6e83f94dc5157742b33240416f23d75"
	const candidateSHA = "68e2e6b74a4ae1b5c1bc1f50ea2f1bebcd9cc0e33bf53aa3a3dbccbb946f9af1"
	bridge := GlossaryArchiveReference{
		Path:   "data/quality-check-reopens/zh-CN/learn-docs-qc032-ws1-bridge-001.json",
		SHA256: "b015268966939a76fc29196759d3041959972282795cfce2179feed610f9c22f",
	}
	if r.UnitID != unit || r.UnitKind != UnitKindPage || r.PreviousSnapshotID != "learn-docs-v1-qc-033" ||
		r.RevisionFeedbackSource != "quality_check" || r.PreviousRating != "B" || sum([]byte(r.PreviousFinding)) != findingSHA ||
		lineage == nil || lineage.Bridge != bridge || selected.Index != 9 || selected.SelectedBatchID != "chatgpt-zh-CN-086" ||
		selected.Attempt != 1 || selected.CandidateSHA256 != candidateSHA || sum(candidate) != candidateSHA {
		return protectedTranslation{}, fmt.Errorf("QC033 inline whitespace finding or frozen predecessor changed")
	}
	factory, ok := p.Adapter.(interface {
		ProjectQC033InlineWhitespace(raw, reviewed []byte) (TranslationUnitAdapter, []byte, error)
	})
	if !ok {
		return protectedTranslation{}, fmt.Errorf("QC033 inline whitespace requires the exact WS1 bridge decoder")
	}
	a, template, err := factory.ProjectQC033InlineWhitespace(raw, candidate)
	if err != nil {
		return protectedTranslation{}, err
	}
	return protectedTranslation{Text: string(template), Tokens: p.Tokens, Adapter: a}, nil
}

func qc033InlineTemplatePath(r RetranslationBatchUnit) string {
	return "formal/protected-candidates/" + filepath.Base(r.InputPath)
}

func checkQC033InlineArchivedOutput(p protectedTranslation, lineage *bridgeResponseLineage, r RetranslationBatchUnit, files map[string][]byte) error {
	if lineage == nil || !bytes.Equal(files[qc033InlineTemplatePath(r)], []byte(p.Text)) ||
		!bytes.Equal(files["formal/representation-lineage/"+r.UnitID+".json"], mustJSON(lineage)) {
		return fmt.Errorf("QC033 inline whitespace imported template or lineage changed")
	}
	return nil
}
