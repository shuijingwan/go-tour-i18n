package i18n

import (
	"bytes"
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

const UnifiedGlossaryReviewSchema = "go-learning/unified-glossary-review/v1"

type UnifiedGlossaryReview struct {
	Schema            string   `json:"schema"`
	Locale            string   `json:"locale"`
	GlossaryPath      string   `json:"glossary_path"`
	GlossarySHA       string   `json:"glossary_sha256"`
	CorpusSHA         string   `json:"corpus_identity_sha256"`
	InputSHA          string   `json:"input_identity_sha256"`
	BundleSHA         string   `json:"reviewer_bundle_sha256"`
	ReviewID          string   `json:"review_id"`
	Reviewer          string   `json:"reviewer"`
	GenerationSession string   `json:"generation_session"`
	Decision          string   `json:"decision"`
	Rubric            string   `json:"rubric"`
	Findings          []string `json:"findings"`
	Identity          string   `json:"identity_sha256"`
}

func unifiedReviewIdentity(r UnifiedGlossaryReview) string { r.Identity = ""; return sum(mustJSON(r)) }
func validLanguageSession(s string) bool {
	return s != "" && utf8.ValidString(s) && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n")
}

func validateUnifiedDecision(reviewer, generation, decision string, findings []string) error {
	if !validLanguageSession(reviewer) || !validLanguageSession(generation) || reviewer == generation {
		return fmt.Errorf("invalid unified Review identity/provenance")
	}
	if (decision != "passed" && decision != "failed") || (decision == "passed") != (len(findings) == 0) {
		return fmt.Errorf("invalid independent Review decision/findings")
	}
	for _, f := range findings {
		if !utf8.ValidString(f) || strings.TrimSpace(f) == "" {
			return fmt.Errorf("invalid empty or malformed Review finding")
		}
	}
	return nil
}

func validateUnifiedReview(r UnifiedGlossaryReview, locale string) error {
	if r.Schema != UnifiedGlossaryReviewSchema || r.Locale != locale || r.GlossaryPath != glossaryReviewGlossaryPath(locale) || !reviewIDPattern.MatchString(r.ReviewID) || r.Rubric != "unified-glossary-review/v1" || !validSHA256(r.GlossarySHA) || !validSHA256(r.CorpusSHA) || !validSHA256(r.InputSHA) || !validSHA256(r.BundleSHA) || r.Identity != unifiedReviewIdentity(r) {
		return fmt.Errorf("invalid unified Review identity/provenance")
	}
	return validateUnifiedDecision(r.Reviewer, r.GenerationSession, r.Decision, r.Findings)
}

// A new Review must be usable by both the ordinary glossary reader and the
// semantic compatibility reader. Do not impose this on the Generation input
// used to correct a legacy glossary.
func validateUnifiedReviewGlossary(locale string, b []byte) error {
	if _, err := parseGlossary(locale, bytes.NewReader(b)); err != nil {
		return err
	}
	_, err := normalizeCompatibilityGlossary(locale, b)
	return err
}

func UnifiedGlossaryReviewPath(locale, id string) string {
	return "data/unified-glossary-reviews/" + locale + "/" + id + ".review.json"
}
func currentUnifiedReviews(root, locale string) ([]UnifiedGlossaryReview, error) {
	return unifiedReviewsForInstalledBytes(root, locale, false)
}

// Preservation alone may consume a verified decision for the same bytes from
// an earlier corpus. No current authorization uses this relaxed time boundary.
func unifiedReviewsForInstalledBytes(root, locale string, historical bool) ([]UnifiedGlossaryReview, error) {
	entries, err := readCompatibilityDir(root, "data/unified-glossary-reviews/"+locale)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	corpus, err := LoadUnifiedGlossaryCorpus(root)
	if err != nil {
		return nil, err
	}
	b, err := readCompatibilityFile(root, glossaryReviewGlossaryPath(locale))
	if err != nil {
		return nil, err
	}
	sha := sum(b)
	glossary := b
	out := []UnifiedGlossaryReview{}
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.HasSuffix(entry.Name(), ".review.json") {
			return nil, fmt.Errorf("unknown unified Review artifact")
		}
		var r UnifiedGlossaryReview
		b, err := readCompatibilityFile(root, "data/unified-glossary-reviews/"+locale+"/"+entry.Name())
		if err != nil {
			return nil, err
		}
		if err := contentidentity.StrictJSON(b, &r); err != nil {
			return nil, err
		}
		if err := validateUnifiedReview(r, locale); err != nil {
			return nil, err
		}
		if entry.Name() != r.ReviewID+".review.json" {
			return nil, fmt.Errorf("unified Review filename mismatch")
		}
		if r.GlossarySHA == sha && (historical || r.CorpusSHA == corpus.Identity) {
			if len(out) == 0 {
				if err := validateUnifiedReviewGlossary(locale, glossary); err != nil {
					return nil, err
				}
			}
			// A current decision consumes its exact archive. Other immutable
			// receipts remain historical and their archives are verified by
			// the historical reader when a consumer actually uses them.
			if err := validateUnifiedReviewBundle(root, r); err != nil {
				return nil, err
			}
			out = append(out, r)
		}
	}
	return out, nil
}

func RequireUnifiedGlossaryReview(root, locale string) (GlossaryArchiveReference, error) {
	if err := ValidateLocaleName(locale); err != nil {
		return GlossaryArchiveReference{}, err
	}
	rs, err := currentUnifiedReviews(root, locale)
	if err != nil {
		return GlossaryArchiveReference{}, err
	}
	if len(rs) != 1 || rs[0].Decision != "passed" {
		return GlossaryArchiveReference{}, fmt.Errorf("unified Glossary Review missing/stale/ambiguous or non-passed: %s", locale)
	}
	p := UnifiedGlossaryReviewPath(locale, rs[0].ReviewID)
	b, err := readCompatibilityFile(root, p)
	return GlossaryArchiveReference{Path: p, SHA256: sum(b)}, err
}

type UnifiedGlossaryBundle struct {
	ProvenanceContract string                `json:"provenance_contract"`
	Schema             string                `json:"schema"`
	Role               string                `json:"role"`
	Locale             string                `json:"locale"`
	CorpusSHA          string                `json:"corpus_identity_sha256"`
	GlossarySHA        string                `json:"glossary_sha256"`
	ExpectedOutputs    []string              `json:"expected_outputs"`
	Files              []TransportBundleFile `json:"files"`
	Identity           string                `json:"input_identity_sha256"`
}

func ValidateLocaleIdentityBytes(locale string, b []byte) error {
	var l Locale
	if err := contentidentity.StrictJSON(b, &l); err != nil {
		return err
	}
	if l.Locale != locale || l.LanguageName == "" || l.EnglishName == "" || l.HTMLLang == "" || l.TranslationUnit != "present.Section" {
		return fmt.Errorf("invalid unified locale identity")
	}
	return ValidateLocaleName(l.HTMLLang)
}

// This is the requested execution contract, not evidence that a session
// has already run. The provider-specific Codex identifier is not a ChatGPT model.
const (
	unifiedChatGPT            = "chatgpt:gpt-6.2-sol:effort=xhigh"
	unifiedReviewerRole       = ":independent-locale-session:findings-only/v1"
	unifiedReviewerContract   = unifiedChatGPT + unifiedReviewerRole
	unifiedGenerationContract = unifiedChatGPT + "|codex:" + FormalCodexExtraHighModel + ":unified-locale-session/v1"
)

func archivedUnifiedReviewerContract(contract string) bool {
	switch contract {
	case unifiedReviewerContract, "chatgpt:" + FormalReviewerModel + unifiedReviewerRole, "chatgpt:" + PreviousSolHighModel + unifiedReviewerRole:
		return true
	}
	return false
}

func ExportUnifiedGlossaryBundle(root, locale, role string) ([]byte, *UnifiedGlossaryBundle, error) {
	if err := ValidateLocaleName(locale); err != nil {
		return nil, nil, err
	}
	if role != "generation" && role != "reviewer" {
		return nil, nil, fmt.Errorf("invalid glossary role")
	}
	corpus, err := LoadUnifiedGlossaryCorpus(root)
	if err != nil {
		return nil, nil, err
	}
	m := &UnifiedGlossaryBundle{Schema: "go-learning/unified-glossary-bundle/v1", Role: role, Locale: locale, CorpusSHA: corpus.Identity, ExpectedOutputs: []string{}, Files: []TransportBundleFile{}}
	if role == "generation" {
		m.ExpectedOutputs = []string{glossaryReviewGlossaryPath(locale)}
		m.ProvenanceContract = unifiedGenerationContract
	} else {
		m.ProvenanceContract = unifiedReviewerContract
	}
	paths := append([]string{GlossaryCorpusPath, glossaryReviewGlossaryPath(locale), "locales/" + locale + "/locale.json"}, glossaryReviewerAuthorityPaths...)
	paths = append(paths, "docs/SITE_V2_WORKFLOW.md", "docs/SITE_V2_ARCHITECTURE.md", "docs/GLOSSARY_COMPATIBILITY.md", "docs/TRANSLATION_WORKFLOW.md")
	paths = append(paths, "docs/CODEX_TRANSLATION.md", "docs/CHATGPT_LANGUAGE_GENERATION.md")
	entries := []TransportBundleEntry{}
	for _, p := range paths {
		b, err := readCompatibilityFile(root, p)
		if err != nil {
			return nil, nil, err
		}
		if p == "locales/"+locale+"/locale.json" {
			if err := ValidateLocaleIdentityBytes(locale, b); err != nil {
				return nil, nil, err
			}
		}
		name := "inputs/" + p
		entries = append(entries, TransportBundleEntry{Path: name, Data: b})
		m.Files = append(m.Files, NewTransportBundleFile(name, p, b))
		if p == glossaryReviewGlossaryPath(locale) {
			if role == "reviewer" {
				if err := validateUnifiedReviewGlossary(locale, b); err != nil {
					return nil, nil, err
				}
			}
			m.GlossarySHA = sum(b)
		}
	}
	sort.Slice(m.Files, func(i, j int) bool { return m.Files[i].BundlePath < m.Files[j].BundlePath })
	m.Identity = sum(mustJSON(m))
	b, err := WriteDeterministicTransportBundle(append(mustJSON(m), '\n'), entries)
	return b, m, err
}
func CheckUnifiedGlossaryBundle(root string, b []byte) (*UnifiedGlossaryBundle, error) {
	m, _, err := checkUnifiedGlossaryBundle(root, b)
	return m, err
}

func checkUnifiedGlossaryBundle(root string, b []byte) (*UnifiedGlossaryBundle, []byte, error) {
	fs, err := ReadTransportBundle(b, 128, 32<<20)
	if err != nil {
		return nil, nil, err
	}
	var m UnifiedGlossaryBundle
	if err := contentidentity.StrictJSON(fs["manifest.json"], &m); err != nil {
		return nil, nil, err
	}
	if err := ValidateTransportBundleInventory(fs, m.Files, true); err != nil {
		return nil, nil, err
	}
	want, _, err := ExportUnifiedGlossaryBundle(root, m.Locale, m.Role)
	if err != nil {
		return nil, nil, err
	}
	if !bytes.Equal(want, b) {
		return nil, nil, fmt.Errorf("unified glossary bundle stale/noncanonical")
	}
	return &m, fs["inputs/"+glossaryReviewGlossaryPath(m.Locale)], nil
}

// CheckNewUnifiedGlossaryDecision is the CLI preflight. A PASS must be the
// unique current judgment. An independent failure can revoke eligibility,
// including after a prior PASS. Readers still detect conflicting evidence.
func CheckNewUnifiedGlossaryDecision(root, locale, reviewer, generation, decision string, findings []string) error {
	if err := validateUnifiedDecision(reviewer, generation, decision, findings); err != nil {
		return err
	}
	if err := CheckUnifiedLanguageRole(root, locale, reviewer, "reviewer"); err != nil {
		return err
	}
	if err := CheckUnifiedLanguageRole(root, locale, generation, "generation"); err != nil {
		return err
	}
	reviews, err := currentUnifiedReviews(root, locale)
	if err != nil {
		return err
	}
	if decision == "passed" && len(reviews) != 0 {
		return fmt.Errorf("current Unified Glossary Review already recorded for %s", locale)
	}
	return nil
}

func RecordUnifiedGlossaryReview(root string, bundle []byte, id, reviewer, generationSession, decision string, findings []string) (*UnifiedGlossaryReview, string, error) {
	m, glossary, err := checkUnifiedGlossaryBundle(root, bundle)
	if err != nil {
		return nil, "", err
	}
	if m.Role != "reviewer" {
		return nil, "", fmt.Errorf("requires independent Reviewer bundle")
	}
	r := &UnifiedGlossaryReview{Schema: UnifiedGlossaryReviewSchema, Locale: m.Locale, GlossaryPath: glossaryReviewGlossaryPath(m.Locale), GlossarySHA: m.GlossarySHA, CorpusSHA: m.CorpusSHA, InputSHA: m.Identity, BundleSHA: sum(bundle), ReviewID: id, Reviewer: reviewer, GenerationSession: generationSession, Decision: decision, Rubric: "unified-glossary-review/v1", Findings: findings}
	if r.Findings == nil {
		r.Findings = []string{}
	}
	r.Identity = unifiedReviewIdentity(*r)
	if err := validateUnifiedReview(*r, m.Locale); err != nil {
		return nil, "", err
	}
	if err := CheckUnifiedLanguageRole(root, m.Locale, reviewer, "reviewer"); err != nil {
		return nil, "", err
	}
	if err := CheckUnifiedLanguageRole(root, m.Locale, generationSession, "generation"); err != nil {
		return nil, "", err
	}
	if err := writeCompatibilityImmutable(root, unifiedReviewerArchive(m.Locale, r.BundleSHA), bundle); err != nil {
		return nil, "", err
	}
	if _, err := archiveGlossaryBytes(root, m.Locale, glossary); err != nil {
		return nil, "", err
	}
	p := UnifiedGlossaryReviewPath(m.Locale, id)
	err = writeCompatibilityImmutable(root, p, append(mustJSON(r), '\n'))
	return r, p, err
}

func CheckUnifiedLanguageRole(root, locale, session, role string) error {
	if err := CheckUnifiedGlossaryLanguageRole(root, locale, session, role); err != nil {
		return err
	}
	return checkStructuredSessionRole(root, locale, session, role)
}

// Frozen consumers retain the original Unified Review role proof. Admission
// and current consumers additionally check the recorded invocation roles via
// CheckUnifiedLanguageRole, without making unrelated Surface/QC histories
// dependencies of every historical reconstruction.
func CheckUnifiedGlossaryLanguageRole(root, locale, session, role string) error {
	if ValidateLocaleName(locale) != nil || !validLanguageSession(session) || (role != "reviewer" && role != "generation") {
		return fmt.Errorf("invalid locale language role/session")
	}
	entries, err := readCompatibilityDir(root, "data/unified-glossary-reviews/"+locale)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, entry := range entries {
		b, err := readCompatibilityFile(root, "data/unified-glossary-reviews/"+locale+"/"+entry.Name())
		if err != nil {
			return err
		}
		var r UnifiedGlossaryReview
		if err := contentidentity.StrictJSON(b, &r); err != nil {
			return err
		}
		if err := validateUnifiedReview(r, locale); err != nil {
			return err
		}
		if entry.Name() != r.ReviewID+".review.json" {
			return fmt.Errorf("unified Review filename mismatch")
		}
		if (role == "generation" && session == r.Reviewer) || (role == "reviewer" && session == r.GenerationSession) {
			return fmt.Errorf("locale language role/session collision")
		}
	}
	return nil
}

func unifiedReviewerArchive(locale, sha string) string {
	return "data/unified-glossary-reviews/" + locale + "-bundles/" + sha + ".zip"
}
func validateUnifiedReviewBundle(root string, r UnifiedGlossaryReview) error {
	b, err := readCompatibilityFile(root, unifiedReviewerArchive(r.Locale, r.BundleSHA))
	if err != nil {
		return err
	}
	if sum(b) != r.BundleSHA {
		return fmt.Errorf("Reviewer archive hash mismatch")
	}
	fs, err := ReadTransportBundle(b, 128, 32<<20)
	if err != nil {
		return err
	}
	var m UnifiedGlossaryBundle
	if err := contentidentity.StrictJSON(fs["manifest.json"], &m); err != nil {
		return err
	}
	if err := ValidateTransportBundleInventory(fs, m.Files, true); err != nil {
		return err
	}
	copy := m
	copy.Identity = ""
	if !archivedUnifiedReviewerContract(m.ProvenanceContract) || m.Identity != sum(mustJSON(copy)) || m.Schema != "go-learning/unified-glossary-bundle/v1" || m.Role != "reviewer" || m.Locale != r.Locale || m.CorpusSHA != r.CorpusSHA || m.GlossarySHA != r.GlossarySHA || m.Identity != r.InputSHA || len(m.ExpectedOutputs) != 0 {
		return fmt.Errorf("Reviewer archived input identity mismatch")
	}
	var c GlossarySourceCorpus
	if err := contentidentity.StrictJSON(fs["inputs/"+GlossaryCorpusPath], &c); err != nil {
		return err
	}
	if err := ValidateGlossaryCorpus(&c); err != nil {
		return err
	}
	if c.Identity != r.CorpusSHA || sum(fs["inputs/"+r.GlossaryPath]) != r.GlossarySHA {
		return fmt.Errorf("Reviewer archived corpus/glossary mismatch")
	}
	return nil
}
func RequireNewLanguageGlossaryReview(root, locale string) error {
	_, err := RequireUnifiedGlossaryReview(root, locale)
	return err
}
