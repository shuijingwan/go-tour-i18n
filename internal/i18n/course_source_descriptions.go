package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

const (
	CourseSourceDescriptionsSchemaVersion      = 1
	CourseSourceDescriptionsGeneratorContract  = "course-seo-source-description-v1"
	CourseSourceDescriptionsPromptVersion      = "course-seo-source-description-v1"
	courseSourceDescriptionReviewSchemaVersion = 1
	courseSourceDescriptionReviewStage         = "canonical-english-course-seo-description-review"
	courseSourceDescriptionsRelativePath       = "data/course-seo/source-descriptions.json"
	courseSourceDescriptionReviewStartMarker   = "<!-- course-source-description-review:start -->"
	courseSourceDescriptionReviewEndMarker     = "<!-- course-source-description-review:end -->"
)

// CourseSourceDescriptions is the repository-controlled semantic source for
// every schema v2 locale course description.
type CourseSourceDescriptions struct {
	SchemaVersion     int                           `json:"schema_version"`
	GeneratorContract string                        `json:"generator_contract"`
	Pages             []CourseSourceDescriptionPage `json:"pages"`
}

type CourseSourceDescriptionPage struct {
	PageID       string                   `json:"page_id"`
	Route        string                   `json:"route"`
	Description  string                   `json:"description"`
	SourceSHA256 string                   `json:"source_sha256"`
	Generation   CourseMetadataGeneration `json:"generation"`
}

type CourseSourceDescriptionAssemblyOptions struct {
	Provider     string
	Model        string
	GeneratedAt  string
	Descriptions []byte
}

type CourseSourceDescriptionReviewInputs struct {
	ArtifactSHA256      string `json:"artifact_sha256"`
	CatalogSourceSHA256 string `json:"catalog_source_sha256"`
	SchemaVersion       int    `json:"source_description_schema_version"`
	GeneratorContract   string `json:"generator_contract"`
	PromptVersion       string `json:"prompt_version"`
}

// CourseSourceDescriptionReviewGate records a completed human review. It is
// independent of TranslationUnit QC and Locale Surface Review evidence.
type CourseSourceDescriptionReviewGate struct {
	SchemaVersion  int                                 `json:"schema_version"`
	ReviewID       string                              `json:"review_id"`
	Stage          string                              `json:"stage"`
	Decision       string                              `json:"decision"`
	Reviewer       string                              `json:"reviewer"`
	EvidenceSHA256 string                              `json:"evidence_sha256"`
	Inputs         CourseSourceDescriptionReviewInputs `json:"inputs"`
}

type courseSourceDescriptionReviewEvidenceBlock struct {
	ReviewID                       string `json:"review_id"`
	ArtifactSHA256                 string `json:"artifact_sha256"`
	CatalogSourceSHA256            string `json:"catalog_source_sha256"`
	SourceDescriptionSchemaVersion int    `json:"source_description_schema_version"`
	GeneratorContract              string `json:"generator_contract"`
	PromptVersion                  string `json:"prompt_version"`
	PageCount                      int    `json:"page_count"`
	Reviewer                       string `json:"reviewer"`
	Decision                       string `json:"decision"`
}

func CourseSourceDescriptionsPath(root string) string {
	return filepath.Join(root, filepath.FromSlash(courseSourceDescriptionsRelativePath))
}

func CourseSourceDescriptionReviewGatePath(root, reviewID string) (string, error) {
	return courseSourceReviewGatePath(root, reviewID, nil)
}

func courseSourceReviewGatePath(root, reviewID string, catalog *Catalog) (string, error) {
	if !reviewIDPattern.MatchString(reviewID) {
		return "", fmt.Errorf("invalid review_id %q", reviewID)
	}
	return filepath.Join(courseSourceReviewDir(root, catalog), reviewID+".gate.json"), nil
}

func CourseSourceDescriptionReviewEvidencePath(root, reviewID string) (string, error) {
	return courseSourceReviewEvidencePath(root, reviewID, nil)
}

func courseSourceReviewEvidencePath(root, reviewID string, catalog *Catalog) (string, error) {
	gate, err := courseSourceReviewGatePath(root, reviewID, catalog)
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(gate, ".gate.json") + ".md", nil
}

func AssembleCourseSourceDescriptions(catalog *Catalog, options CourseSourceDescriptionAssemblyOptions) ([]byte, error) {
	return assembleCourseSourceDescriptions(catalog, options, nil)
}

// CourseSourceUpdate is a read-only handoff. Only the in-memory, verified
// predecessor can supply unchanged entries. Never import this JSON as authority.
type CourseSourceUpdate struct {
	PriorSHA256         string              `json:"prior_sha256"`
	CatalogSourceSHA256 string              `json:"catalog_source_sha256"`
	ReviewSHA256        string              `json:"prior_review_sha256"`
	CorpusSHA256        string              `json:"prior_corpus_sha256,omitempty"`
	PageCount           int                 `json:"page_count"`
	Pages               []CourseSourceInput `json:"pages"`
	catalog             *Catalog
	base                *CourseSourceDescriptions
}

type CourseSourceInput struct {
	PageID       string `json:"page_id"`
	Route        string `json:"route"`
	SourceSHA256 string `json:"source_sha256"`
	Source       string `json:"english_source"`
	Description  string `json:"current_description,omitempty"`
}

// PrepareCourseSourceUpdate checks the previous review against the complete
// *previous* Page sources. The project owner also checks the frozen seo: rows.
func PrepareCourseSourceUpdate(root string, catalog *Catalog, data []byte) (*CourseSourceUpdate, []LanguageContributor, error) {
	if catalog == nil || catalog.pageSEO != nil || len(catalog.Pages) == 0 {
		return nil, nil, fmt.Errorf("native Tour Page catalog required")
	}
	current, err := coursePageCatalogIdentity(catalog)
	if err != nil {
		return nil, nil, err
	}
	var asset CourseSourceDescriptions
	if err := decodeCourseJSON(data, &asset); err != nil {
		return nil, nil, err
	}
	if len(asset.Pages) != len(catalog.Pages) {
		return nil, nil, fmt.Errorf("course source predecessor membership changed")
	}
	old := *catalog
	old.Pages = append([]Page(nil), catalog.Pages...)
	plan := &CourseSourceUpdate{PriorSHA256: hashBytes(data), CatalogSourceSHA256: current,
		PageCount: len(old.Pages), Pages: []CourseSourceInput{}, catalog: catalog}
	for i, p := range catalog.Pages {
		entry := asset.Pages[i]
		if entry.PageID != p.ID || entry.Route != p.Route || !validSHA256(entry.SourceSHA256) {
			return nil, nil, fmt.Errorf("course source predecessor Page mismatch: %s", p.ID)
		}
		if entry.SourceSHA256 == p.SourceSHA256 {
			continue
		}
		b, err := sourcestorage.ReadHistoricalSource(root, contentidentity.Reference{
			Path: "_content/tour/" + p.Article, SHA256: entry.SourceSHA256})
		if err != nil {
			return nil, nil, fmt.Errorf("%s: missing or invalid predecessor Page: %w", p.ID, err)
		}
		old.Pages[i].Source, old.Pages[i].SourceSHA256 = b, entry.SourceSHA256
		plan.Pages = append(plan.Pages, CourseSourceInput{PageID: p.ID, Route: p.Route, SourceSHA256: p.SourceSHA256, Source: string(p.Source)})
	}
	plan.base, plan.ReviewSHA256, err = reviewedCourseSource(root, &old, data)
	if err != nil {
		return nil, nil, fmt.Errorf("course source predecessor: %w", err)
	}
	return plan, courseContributors(plan.base), nil
}

func (u *CourseSourceUpdate) Assemble(options CourseSourceDescriptionAssemblyOptions) ([]byte, error) {
	if u == nil || u.base == nil || len(u.Pages) == 0 {
		return nil, fmt.Errorf("no verified course source delta")
	}
	if err := requireFormalGenerationIdentity(options.Provider, options.Model, ""); err != nil {
		return nil, err
	}
	return assembleCourseSourceDescriptions(u.catalog, options, u.base)
}

func assembleCourseSourceDescriptions(catalog *Catalog, options CourseSourceDescriptionAssemblyOptions, base *CourseSourceDescriptions) ([]byte, error) {
	if catalog == nil {
		return nil, fmt.Errorf("catalog is required")
	}
	descriptions, err := parseCourseDescriptions(options.Descriptions)
	if err != nil {
		return nil, err
	}
	scope := catalog
	if base != nil {
		scope = &Catalog{}
		for i, page := range catalog.Pages {
			if base.Pages[i].SourceSHA256 != page.SourceSHA256 {
				scope.Pages = append(scope.Pages, page)
			}
		}
	}
	if err := requireExactCourseDescriptionSet(descriptions, scope, "course source descriptions"); err != nil {
		return nil, err
	}
	asset := CourseSourceDescriptions{
		SchemaVersion:     CourseSourceDescriptionsSchemaVersion,
		GeneratorContract: CourseSourceDescriptionsGeneratorContract,
		Pages:             make([]CourseSourceDescriptionPage, 0, len(catalog.Pages)),
	}
	for i, page := range catalog.Pages {
		if base != nil && base.Pages[i].SourceSHA256 == page.SourceSHA256 {
			asset.Pages = append(asset.Pages, base.Pages[i])
			continue
		}
		asset.Pages = append(asset.Pages, CourseSourceDescriptionPage{
			PageID: page.ID, Route: page.Route, Description: descriptions[page.ID], SourceSHA256: page.SourceSHA256,
			Generation: CourseMetadataGeneration{Provider: options.Provider, Model: options.Model, PromptVersion: CourseSourceDescriptionsPromptVersion, GeneratedAt: options.GeneratedAt},
		})
	}
	return encodeCourseSourceDescriptions(catalog, &asset, base)
}

func encodeCourseSourceDescriptions(catalog *Catalog, asset, base *CourseSourceDescriptions) ([]byte, error) {
	data, err := json.MarshalIndent(asset, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode course source descriptions: %w", err)
	}
	data = append(data, '\n')
	if _, err := validateCourseSourceDescriptions(data, catalog); err != nil {
		return nil, fmt.Errorf("validate assembled course source descriptions: %w", err)
	}
	if base != nil {
		if err := checkCourseSourceGeneration(base, asset); err != nil {
			return nil, err
		}
	}
	return data, nil
}

// New Page source requires a real new invocation, even if an independent
// extraction ultimately produces the same text. A hash-only edit is invalid.
func checkCourseSourceGeneration(old, next *CourseSourceDescriptions) error {
	for i, p := range next.Pages {
		prior := old.Pages[i]
		if p.SourceSHA256 == prior.SourceSHA256 && p.Description == prior.Description {
			continue
		}
		before, err := time.Parse(time.RFC3339, prior.Generation.GeneratedAt)
		after, _ := time.Parse(time.RFC3339, p.Generation.GeneratedAt)
		if err != nil || !after.After(before) {
			return fmt.Errorf("%s: changed course source requires new generation provenance", p.PageID)
		}
	}
	return nil
}

func LoadCourseSourceDescriptions(root string, catalog *Catalog) (*CourseSourceDescriptions, error) {
	data, err := readCompatibilityFile(root, courseSourceRepo(catalog))
	if err != nil {
		return nil, fmt.Errorf("read course source descriptions: %w", err)
	}
	return validateCourseSourceDescriptions(data, catalog)
}

func validateCourseSourceDescriptions(data []byte, catalog *Catalog) (*CourseSourceDescriptions, error) {
	if catalog == nil {
		return nil, fmt.Errorf("catalog is required")
	}
	var asset CourseSourceDescriptions
	if err := decodeCourseJSON(data, &asset); err != nil {
		return nil, fmt.Errorf("parse course source descriptions: %w", err)
	}
	if asset.SchemaVersion != CourseSourceDescriptionsSchemaVersion {
		return nil, fmt.Errorf("course source descriptions schema_version=%d, want %d", asset.SchemaVersion, CourseSourceDescriptionsSchemaVersion)
	}
	if asset.GeneratorContract != CourseSourceDescriptionsGeneratorContract {
		return nil, fmt.Errorf("course source descriptions generator_contract %q is stale; want %q", asset.GeneratorContract, CourseSourceDescriptionsGeneratorContract)
	}
	if len(asset.Pages) != len(catalog.Pages) {
		return nil, fmt.Errorf("course source descriptions pages=%d, catalog pages=%d", len(asset.Pages), len(catalog.Pages))
	}
	seenDescriptions := make(map[string]string, len(asset.Pages))
	seenNormalized := make(map[string]string, len(asset.Pages))
	seenRoutes := make(map[string]string, len(asset.Pages))
	for i, entry := range asset.Pages {
		page := catalog.Pages[i]
		if entry.PageID != page.ID {
			return nil, fmt.Errorf("course source descriptions page %d has page_id %q, want catalog page_id %q", i, entry.PageID, page.ID)
		}
		if entry.Route != page.Route {
			return nil, fmt.Errorf("%s: route %q is stale; want %q", entry.PageID, entry.Route, page.Route)
		}
		if prior := seenRoutes[entry.Route]; prior != "" {
			return nil, fmt.Errorf("course source descriptions pages %q and %q have duplicate route %q", prior, entry.PageID, entry.Route)
		}
		seenRoutes[entry.Route] = entry.PageID
		if sum(page.Source) != page.SourceSHA256 || entry.SourceSHA256 != page.SourceSHA256 {
			return nil, fmt.Errorf("%s: source_sha256 is stale", entry.PageID)
		}
		if entry.Generation.PromptVersion != CourseSourceDescriptionsPromptVersion {
			return nil, fmt.Errorf("%s: prompt_version %q is stale; want %q", entry.PageID, entry.Generation.PromptVersion, CourseSourceDescriptionsPromptVersion)
		}
		if err := validatePageSEOModel(entry.Generation.Provider, entry.Generation.Model, catalog); err != nil {
			return nil, fmt.Errorf("%s: %w", entry.PageID, err)
		}
		if err := validateCourseGeneration(entry.PageID, entry.Generation); err != nil {
			return nil, err
		}
		if err := validateCourseDescription(entry.Description); err != nil {
			return nil, fmt.Errorf("%s: %w", entry.PageID, err)
		}
		if prior := seenDescriptions[entry.Description]; prior != "" {
			return nil, fmt.Errorf("course source descriptions pages %q and %q have exact duplicate descriptions", prior, entry.PageID)
		}
		seenDescriptions[entry.Description] = entry.PageID
		normalized := normalizeCourseDescription(entry.Description)
		if prior := seenNormalized[normalized]; prior != "" {
			return nil, fmt.Errorf("course source descriptions pages %q and %q have normalized duplicate descriptions", prior, entry.PageID)
		}
		seenNormalized[normalized] = entry.PageID
	}
	return &asset, nil
}

func currentCourseSourceDescriptionReviewInputs(root string, catalog *Catalog) (CourseSourceDescriptionReviewInputs, error) {
	data, err := readCompatibilityFile(root, courseSourceRepo(catalog))
	if err != nil {
		return CourseSourceDescriptionReviewInputs{}, fmt.Errorf("read course source descriptions: %w", err)
	}
	if _, err := validateCourseSourceDescriptions(data, catalog); err != nil {
		return CourseSourceDescriptionReviewInputs{}, err
	}
	return courseReviewInputs(data, catalog)
}

// Bind both proof inputs to the very bytes being projected, without
// reopening the descriptions between validation and review.
func reviewedCourseSource(root string, catalog *Catalog, data []byte) (*CourseSourceDescriptions, string, error) {
	source, err := validateCourseSourceDescriptions(data, catalog)
	if err != nil {
		return nil, "", err
	}
	inputs, err := courseReviewInputs(data, catalog)
	if err != nil {
		return nil, "", err
	}
	review, err := requireCourseSourceReview(root, catalog, inputs)
	if err != nil {
		return nil, "", err
	}
	return source, review, nil
}

// Use the exact bytes already validated by the caller.
func courseReviewInputs(data []byte, catalog *Catalog) (CourseSourceDescriptionReviewInputs, error) {
	catalogIdentity, err := coursePageCatalogIdentity(catalog)
	if err != nil {
		return CourseSourceDescriptionReviewInputs{}, err
	}
	return CourseSourceDescriptionReviewInputs{
		ArtifactSHA256: hashBytes(data), CatalogSourceSHA256: catalogIdentity,
		SchemaVersion: CourseSourceDescriptionsSchemaVersion, GeneratorContract: CourseSourceDescriptionsGeneratorContract,
		PromptVersion: CourseSourceDescriptionsPromptVersion,
	}, nil
}

func BuildCourseSourceDescriptionReviewGate(root, reviewID, reviewer string, catalog *Catalog) ([]byte, string, error) {
	if strings.TrimSpace(reviewer) == "" {
		return nil, "", fmt.Errorf("--reviewer is required")
	}
	path, err := courseSourceReviewGatePath(root, reviewID, catalog)
	if err != nil {
		return nil, "", err
	}
	if _, err := os.Lstat(path); err == nil {
		return nil, "", fmt.Errorf("course source-description review gate already exists: %s", filepath.ToSlash(path))
	} else if !os.IsNotExist(err) {
		return nil, "", err
	}
	evidencePath, err := courseSourceReviewEvidencePath(root, reviewID, catalog)
	if err != nil {
		return nil, "", err
	}
	evidence, err := readCompatibilityFile(root, courseReviewFile(catalog, filepath.Base(evidencePath)))
	if err != nil {
		return nil, "", fmt.Errorf("course source-description review evidence must exist before recording the gate: %w", err)
	}
	inputs, err := currentCourseSourceDescriptionReviewInputs(root, catalog)
	if err != nil {
		return nil, "", err
	}
	block, err := parseCourseSourceDescriptionReviewEvidence(evidence)
	if err != nil {
		return nil, "", err
	}
	if err := validateCourseSourceDescriptionReviewEvidenceBlock(block, reviewID, reviewer, inputs, len(catalog.Pages)); err != nil {
		return nil, "", err
	}
	gate := CourseSourceDescriptionReviewGate{SchemaVersion: courseSourceDescriptionReviewSchemaVersion, ReviewID: reviewID, Stage: courseSourceDescriptionReviewStage, Decision: "passed", Reviewer: reviewer, EvidenceSHA256: hashBytes(evidence), Inputs: inputs}
	data, err := json.MarshalIndent(gate, "", "  ")
	if err != nil {
		return nil, "", fmt.Errorf("encode course source-description review gate: %w", err)
	}
	return append(data, '\n'), path, nil
}

// RequireCurrentCourseSourceDescriptionReview returns a deterministic identity
// of all current passed receipts. Missing, malformed, or unknown receipts fail
// closed; stale well-formed receipts do not count as current authority.
func RequireCurrentCourseSourceDescriptionReview(root string, catalog *Catalog) (string, error) {
	current, err := currentCourseSourceDescriptionReviewInputs(root, catalog)
	if err != nil {
		return "", err
	}
	return requireCourseSourceReview(root, catalog, current)
}

func courseReviewFile(catalog *Catalog, name string) string {
	return filepath.ToSlash(filepath.Join(filepath.Dir(courseSourceRepo(catalog)), "source-description-reviews", name))
}

func requireCourseSourceReview(root string, catalog *Catalog, current CourseSourceDescriptionReviewInputs) (string, error) {
	identity, err := findCourseSourceReview(root, catalog, current)
	if err == nil && identity == "" {
		return "", fmt.Errorf("course source-description review gate is stale; complete the full source-description review and record a current gate")
	}
	return identity, err
}

func findCourseSourceReview(root string, catalog *Catalog, current CourseSourceDescriptionReviewInputs) (string, error) {
	directory := courseSourceReviewDir(root, catalog)
	entries, err := os.ReadDir(directory)
	if os.IsNotExist(err) {
		return "", fmt.Errorf("course source-description review gate missing; complete the full source-description review and record a current gate")
	}
	if err != nil {
		return "", fmt.Errorf("read course source-description review gates: %w", err)
	}
	var identities []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".gate.json") {
			continue
		}
		data, err := readCompatibilityFile(root, courseReviewFile(catalog, entry.Name()))
		if err != nil {
			return "", fmt.Errorf("read course source-description review gate %s: %w", entry.Name(), err)
		}
		var gate CourseSourceDescriptionReviewGate
		if err := decodeCourseJSON(data, &gate); err != nil {
			return "", fmt.Errorf("course source-description review gate is malformed: %s: %w", entry.Name(), err)
		}
		wantName := gate.ReviewID + ".gate.json"
		if gate.SchemaVersion != courseSourceDescriptionReviewSchemaVersion || gate.Stage != courseSourceDescriptionReviewStage || gate.Decision != "passed" || strings.TrimSpace(gate.Reviewer) == "" || !reviewIDPattern.MatchString(gate.ReviewID) || !validSHA256(gate.EvidenceSHA256) || entry.Name() != wantName ||
			!validSHA256(gate.Inputs.ArtifactSHA256) || !validSHA256(gate.Inputs.CatalogSourceSHA256) ||
			gate.Inputs.SchemaVersion <= 0 || gate.Inputs.GeneratorContract == "" || gate.Inputs.PromptVersion == "" {
			return "", fmt.Errorf("course source-description review gate is invalid: %s", entry.Name())
		}
		if gate.Inputs != current {
			continue
		}
		evidencePath, err := courseSourceReviewEvidencePath(root, gate.ReviewID, catalog)
		if err != nil {
			return "", err
		}
		evidence, err := readCompatibilityFile(root, courseReviewFile(catalog, filepath.Base(evidencePath)))
		if err != nil {
			return "", fmt.Errorf("read current course source-description review evidence %s: %w", filepath.Base(evidencePath), err)
		}
		if hashBytes(evidence) != gate.EvidenceSHA256 {
			return "", fmt.Errorf("course source-description review evidence SHA-256 does not match current gate: %s", filepath.Base(evidencePath))
		}
		block, err := parseCourseSourceDescriptionReviewEvidence(evidence)
		if err != nil {
			return "", err
		}
		if err := validateCourseSourceDescriptionReviewEvidenceBlock(block, gate.ReviewID, gate.Reviewer, current, len(catalog.Pages)); err != nil {
			return "", err
		}
		identities = append(identities, entry.Name()+":"+hashBytes(data))
	}
	if len(identities) == 0 {
		return "", nil
	}
	sort.Strings(identities)
	return hashBytes([]byte(strings.Join(identities, "\n") + "\n")), nil
}

func parseCourseSourceDescriptionReviewEvidence(evidence []byte) (courseSourceDescriptionReviewEvidenceBlock, error) {
	startMarker := []byte(courseSourceDescriptionReviewStartMarker)
	endMarker := []byte(courseSourceDescriptionReviewEndMarker)
	if bytes.Count(evidence, startMarker) != 1 || bytes.Count(evidence, endMarker) != 1 {
		return courseSourceDescriptionReviewEvidenceBlock{}, fmt.Errorf("course source-description review evidence must contain exactly one machine-readable review identity block")
	}
	start := bytes.Index(evidence, startMarker) + len(startMarker)
	end := bytes.Index(evidence, endMarker)
	if start > end {
		return courseSourceDescriptionReviewEvidenceBlock{}, fmt.Errorf("course source-description review evidence markers are out of order")
	}
	body := bytes.TrimSpace(evidence[start:end])
	if len(body) == 0 {
		return courseSourceDescriptionReviewEvidenceBlock{}, fmt.Errorf("course source-description review evidence identity block is empty")
	}
	var block courseSourceDescriptionReviewEvidenceBlock
	if err := decodeCourseJSON(body, &block); err != nil {
		return courseSourceDescriptionReviewEvidenceBlock{}, fmt.Errorf("course source-description review evidence identity block is malformed: %w", err)
	}
	return block, nil
}

// Course assets, generation input and source review evidence share one exact
// member contract. Preserve existing parse diagnostics without allowing the
// legacy decoder's case folding, null scalars or replacement of invalid UTF-8.
func decodeCourseJSON[T any](data []byte, value *T) error {
	err := contentidentity.StrictJSON(data, value)
	if err != nil {
		var diagnostic T
		if legacy := decodeStrictCourseSourceDescriptionReviewJSON(data, &diagnostic); legacy != nil {
			return legacy
		}
	}
	return err
}

func decodeStrictCourseSourceDescriptionReviewJSON(data []byte, value any) error {
	if err := rejectDuplicateCourseSourceDescriptionReviewJSONMembers(data); err != nil {
		return err
	}
	return decodeStrictJSON(data, value)
}

func rejectDuplicateCourseSourceDescriptionReviewJSONMembers(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	return validateUniqueCourseSourceDescriptionReviewJSONMembers(decoder)
}

func validateUniqueCourseSourceDescriptionReviewJSONMembers(decoder *json.Decoder) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	delimiter, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	switch delimiter {
	case '{':
		seen := make(map[string]struct{})
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return err
			}
			key, ok := keyToken.(string)
			if !ok {
				return fmt.Errorf("expected JSON object member name")
			}
			if _, exists := seen[key]; exists {
				return fmt.Errorf("duplicate JSON object member name %q", key)
			}
			seen[key] = struct{}{}
			if err := validateUniqueCourseSourceDescriptionReviewJSONMembers(decoder); err != nil {
				return err
			}
		}
		return requireCourseSourceDescriptionReviewJSONDelimiter(decoder, '}')
	case '[':
		for decoder.More() {
			if err := validateUniqueCourseSourceDescriptionReviewJSONMembers(decoder); err != nil {
				return err
			}
		}
		return requireCourseSourceDescriptionReviewJSONDelimiter(decoder, ']')
	default:
		return fmt.Errorf("unexpected JSON delimiter %q", delimiter)
	}
}

func requireCourseSourceDescriptionReviewJSONDelimiter(decoder *json.Decoder, want json.Delim) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	if delimiter, ok := token.(json.Delim); !ok || delimiter != want {
		return fmt.Errorf("expected JSON delimiter %q", want)
	}
	return nil
}

func validateCourseSourceDescriptionReviewEvidenceBlock(block courseSourceDescriptionReviewEvidenceBlock, reviewID, reviewer string, current CourseSourceDescriptionReviewInputs, pageCount int) error {
	return checkCourseReviewBlock(block, reviewID, reviewer, "passed", current, pageCount)
}

func checkCourseReviewBlock(block courseSourceDescriptionReviewEvidenceBlock, reviewID, reviewer, decision string, current CourseSourceDescriptionReviewInputs, pageCount int) error {
	if block.ReviewID != reviewID {
		return fmt.Errorf("course source-description review evidence review_id %q does not match %q", block.ReviewID, reviewID)
	}
	if block.Reviewer != reviewer {
		return fmt.Errorf("course source-description review evidence reviewer %q does not match %q", block.Reviewer, reviewer)
	}
	if block.Decision != decision {
		return fmt.Errorf("course source-description review evidence decision must be %s, got %q", decision, block.Decision)
	}
	if block.ArtifactSHA256 != current.ArtifactSHA256 || block.CatalogSourceSHA256 != current.CatalogSourceSHA256 ||
		block.SourceDescriptionSchemaVersion != current.SchemaVersion || block.GeneratorContract != current.GeneratorContract || block.PromptVersion != current.PromptVersion {
		return fmt.Errorf("course source-description review evidence identity is stale")
	}
	if block.PageCount != pageCount {
		return fmt.Errorf("course source-description review evidence page_count=%d, want %d", block.PageCount, pageCount)
	}
	return nil
}

func coursePageCatalogIdentity(catalog *Catalog) (string, error) {
	if catalog == nil {
		return "", fmt.Errorf("catalog is required")
	}
	type identityPage struct {
		PageID       string `json:"page_id"`
		Route        string `json:"route"`
		SourceSHA256 string `json:"source_sha256"`
	}
	pages := make([]identityPage, 0, len(catalog.Pages))
	for _, page := range catalog.Pages {
		if sum(page.Source) != page.SourceSHA256 {
			return "", fmt.Errorf("%s: catalog source identity does not match complete English Page source", page.ID)
		}
		pages = append(pages, identityPage{PageID: page.ID, Route: page.Route, SourceSHA256: page.SourceSHA256})
	}
	data, err := json.Marshal(pages)
	if err != nil {
		return "", fmt.Errorf("encode course Page catalog identity: %w", err)
	}
	return hashBytes(data), nil
}

func decodeStrictJSON(data []byte, value any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			return fmt.Errorf("multiple JSON values")
		}
		return err
	}
	return nil
}

func validateCourseGeneration(pageID string, generation CourseMetadataGeneration) error {
	if strings.TrimSpace(generation.Provider) == "" || strings.TrimSpace(generation.Model) == "" {
		return fmt.Errorf("%s: generation provider and model are required", pageID)
	}
	generatedAt, err := time.Parse(time.RFC3339, generation.GeneratedAt)
	if err != nil || generatedAt.Location() != time.UTC {
		return fmt.Errorf("%s: generated_at must be RFC 3339 UTC", pageID)
	}
	return nil
}

func requireExactCourseDescriptionSet(descriptions map[string]string, catalog *Catalog, label string) error {
	expected := make(map[string]struct{}, len(catalog.Pages))
	for _, page := range catalog.Pages {
		expected[page.ID] = struct{}{}
	}
	for pageID := range descriptions {
		if _, ok := expected[pageID]; !ok {
			return fmt.Errorf("%s has extra page_id %q", label, pageID)
		}
	}
	var missing []string
	for _, page := range catalog.Pages {
		if _, ok := descriptions[page.ID]; !ok {
			missing = append(missing, page.ID)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("%s is missing page(s): %s", label, strings.Join(missing, ", "))
	}
	return nil
}
