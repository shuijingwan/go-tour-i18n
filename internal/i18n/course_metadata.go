package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	CourseMetadataSchemaVersion       = 1
	CourseMetadataGeneratorContract   = "course-seo-description-v1"
	CourseMetadataPromptVersion       = "course-seo-description-v1"
	CourseMetadataSchemaVersionV2     = 2
	CourseMetadataGeneratorContractV2 = "course-seo-localization-v2"
	CourseMetadataPromptVersionV2     = "course-seo-localization-v2"
	CourseDescriptionMinRunes         = 30
	CourseDescriptionMaxRunes         = 200
)

var (
	htmlTagRE       = regexp.MustCompile(`(?i)</?[a-z][^>]*>|<![a-z][^>]*>`)
	schemeURLRE     = regexp.MustCompile(`(?i)[a-z][a-z0-9+.-]*://`)
	wwwURLRE        = regexp.MustCompile(`(?i)\bwww\.`)
	bareDomainURLRE = regexp.MustCompile(`(?i)\b[a-z0-9](?:[a-z0-9-]{0,62}\.)+[a-z]{2,}(?:/\S*)?`)
	goSelectorRE    = regexp.MustCompile(`^[a-z][a-z0-9_]*\.[A-Z][A-Za-z0-9_]*$`)
)

// CourseMetadata is the complete locale-level SEO asset for the formal Page
// catalog. It is separate from TranslationUnit candidates and review evidence.
type CourseMetadata struct {
	SchemaVersion     int                  `json:"schema_version"`
	Locale            string               `json:"locale"`
	GeneratorContract string               `json:"generator_contract"`
	Pages             []CoursePageMetadata `json:"pages"`
}

// CoursePageMetadata binds one generated description to the persistent Page
// identity and every input whose change makes the description stale.
type CoursePageMetadata struct {
	PageID                  string                   `json:"page_id"`
	Route                   string                   `json:"route"`
	Description             string                   `json:"description"`
	SourceSHA256            string                   `json:"source_sha256"`
	SourceDescriptionSHA256 string                   `json:"source_description_sha256,omitempty"`
	TargetSHA256            string                   `json:"target_sha256"`
	GlossarySHA256          string                   `json:"glossary_sha256"`
	Generation              CourseMetadataGeneration `json:"generation"`
}

type CourseMetadataGeneration struct {
	Provider      string `json:"provider"`
	Model         string `json:"model"`
	PromptVersion string `json:"prompt_version"`
	GeneratedAt   string `json:"generated_at"`
}

// CourseMetadataAssemblyOptions contains generation provenance supplied by the
// offline caller. All content identities are derived from the repository.
type CourseMetadataAssemblyOptions struct {
	SchemaVersion int
	Locale        string
	Provider      string
	Model         string
	GeneratedAt   string
	Descriptions  []byte
}

// CourseMetadataRefreshOptions supplies only descriptions that must be
// regenerated. The existing formal metadata asset is the immutable base for
// every non-stale Page entry.
type CourseMetadataRefreshOptions struct {
	// An already-verified maintenance Bundle pins the selected native base.
	ExpectedBaseSHA256 string
	SchemaVersion      int
	Locale             string
	Provider           string
	Model              string
	GeneratedAt        string
	Descriptions       []byte
}

// CourseMetadataRevisionOptions supplies an explicit subset of descriptions
// that failed language review. The existing formal metadata asset must already
// be current; revision never repairs stale identity.
type CourseMetadataRevisionOptions struct {
	SchemaVersion int
	Locale        string
	Provider      string
	Model         string
	GeneratedAt   string
	Descriptions  []byte
}

type courseDescriptionsFile struct {
	Pages []courseDescriptionEntry `json:"pages"`
}

type courseDescriptionEntry struct {
	PageID      string `json:"page_id"`
	Description string `json:"description"`
}

// LoadCourseMetadata loads and strictly validates the committed formal asset.
func LoadCourseMetadata(root, locale string, catalog *Catalog) (*CourseMetadata, error) {
	if catalog == nil {
		return nil, fmt.Errorf("catalog is required")
	}
	if catalog.pageSEO == nil {
		if err := CheckCourseRefreshTransactionState(root, locale); err != nil {
			return nil, err
		}
	}
	metadataPath, err := courseMetadataInputPath(root, locale, catalog)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(metadataPath)
	if err != nil {
		return nil, fmt.Errorf("read course metadata: %w", err)
	}
	return loadCourseMetadataBytes(root, locale, catalog, data)
}

func loadCourseMetadataBytes(root, locale string, catalog *Catalog, data []byte) (*CourseMetadata, error) {
	base, err := decodeCourseMetadata(data)
	if err != nil {
		return nil, fmt.Errorf("parse course metadata: %w", err)
	}
	inputs, err := loadCourseInputs(root, locale, catalog, base.SchemaVersion)
	if err != nil {
		return nil, err
	}
	return inputs.validate(base, locale, catalog, seoGlossaryCompatibility(root, locale, catalog, sum(inputs.glossary), nil))
}

// A single operation uses the same validated targets, glossary and (v2 only)
// reviewed source bytes for selection, transport and strict validation. A
// subsequent current-check or publication reads fresh inputs.
type courseInputs struct {
	targets    map[string][]byte
	glossary   []byte
	source     *CourseSourceDescriptions
	sourceData []byte
	review     string
}

func loadCourseInputs(root, locale string, catalog *Catalog, version int) (*courseInputs, error) {
	if catalog == nil {
		return nil, fmt.Errorf("catalog is required")
	}
	if err := requirePackageSEOV2(catalog, version); err != nil {
		return nil, err
	}
	if _, _, err := courseMetadataContract(version); err != nil {
		return nil, err
	}
	targets, glossary, err := loadReadyCourseMetadataInputs(root, locale, catalog)
	if err != nil {
		return nil, err
	}
	in := &courseInputs{targets: targets, glossary: glossary}
	if version == CourseMetadataSchemaVersionV2 {
		in.sourceData, err = readCompatibilityFile(root, courseSourceRepo(catalog))
		if err != nil {
			return nil, fmt.Errorf("read canonical source descriptions: %w", err)
		}
		in.source, in.review, err = reviewedCourseSource(root, catalog, in.sourceData)
		if err != nil {
			return nil, err
		}
	}
	return in, nil
}

func loadReadyCourseMetadataInputs(root, locale string, catalog *Catalog) (map[string][]byte, []byte, error) {
	if err := ValidateLocaleName(locale); err != nil {
		return nil, nil, err
	}
	if catalog.pageSEO == nil {
		if err := CheckCourseRefreshTransactionState(root, locale); err != nil {
			return nil, nil, err
		}
		if err := CheckPromotionTransactionState(root, locale); err != nil {
			return nil, nil, err
		}
	}
	glossary, err := readCompatibilityFile(root, glossaryReviewGlossaryPath(locale))
	if err != nil {
		return nil, nil, fmt.Errorf("read course metadata glossary: %w", err)
	}
	if catalog.pageSEO != nil {
		if catalog.pageSEO.locale != locale {
			return nil, nil, fmt.Errorf("Page SEO accepted targets are for a different locale")
		}
		return catalog.pageSEO.targets, glossary, nil
	}
	rules, err := parseGlossary(locale, bytes.NewReader(glossary))
	if err != nil {
		return nil, nil, err
	}
	statusPath, err := compatibilityPath(root, "locales/"+locale+"/status.tsv", false)
	if err != nil {
		return nil, nil, err
	}
	statuses, err := ReadStatuses(statusPath)
	if err != nil {
		return nil, nil, fmt.Errorf("read course metadata status: %w", err)
	}
	statusByID := make(map[string]*Status, len(statuses))
	for i := range statuses {
		if _, exists := statusByID[statuses[i].UnitID]; exists {
			return nil, nil, fmt.Errorf("course metadata status has duplicate unit_id %q", statuses[i].UnitID)
		}
		statusByID[statuses[i].UnitID] = &statuses[i]
	}
	targets := make(map[string][]byte, len(catalog.Pages))
	for _, page := range catalog.Pages {
		status, ok := statusByID[page.ID]
		if !ok {
			return nil, nil, fmt.Errorf("%s: formal locale status is missing", page.ID)
		}
		target, err := loadReadyCandidateWithGlossary(root, catalog, page.ID, locale, status, rules)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: load ready canonical Page target: %w", page.ID, err)
		}
		targets[page.ID] = target
	}
	return targets, glossary, nil
}

// AssembleCourseMetadata deterministically expands a complete page_id to
// description input into the formal schema. It performs no model calls and
// validates the assembled bytes with the same validator used by the loader.
func AssembleCourseMetadata(root string, catalog *Catalog, options CourseMetadataAssemblyOptions) ([]byte, error) {
	if catalog == nil {
		return nil, fmt.Errorf("catalog is required")
	}
	if options.SchemaVersion == 0 {
		options.SchemaVersion = CourseMetadataSchemaVersion
	}
	if err := requirePackageSEOV2(catalog, options.SchemaVersion); err != nil {
		return nil, err
	}
	contract, prompt, err := courseMetadataContract(options.SchemaVersion)
	if err != nil {
		return nil, err
	}
	descriptionByID, err := parseCourseDescriptions(options.Descriptions)
	if err != nil {
		return nil, err
	}
	if err := requireExactCourseDescriptionSet(descriptionByID, catalog, "course descriptions"); err != nil {
		return nil, err
	}

	inputs, err := loadCourseInputs(root, options.Locale, catalog, options.SchemaVersion)
	if err != nil {
		return nil, err
	}
	targets, glossary, sourceDescriptions := inputs.targets, inputs.glossary, inputs.source
	sourceByID := courseSourceDescriptionsByID(sourceDescriptions)
	metadata := CourseMetadata{
		SchemaVersion: options.SchemaVersion, Locale: options.Locale, GeneratorContract: contract,
		Pages: make([]CoursePageMetadata, 0, len(catalog.Pages)),
	}
	for _, page := range catalog.Pages {
		entry := CoursePageMetadata{
			PageID: page.ID, Route: page.Route, Description: descriptionByID[page.ID],
			SourceSHA256: page.SourceSHA256, TargetSHA256: sum(targets[page.ID]), GlossarySHA256: sum(glossary),
			Generation: CourseMetadataGeneration{
				Provider: options.Provider, Model: options.Model, PromptVersion: prompt, GeneratedAt: options.GeneratedAt,
			},
		}
		if options.SchemaVersion == CourseMetadataSchemaVersionV2 {
			entry.SourceDescriptionSHA256 = sum([]byte(sourceByID[page.ID].Description))
		}
		metadata.Pages = append(metadata.Pages, entry)
	}
	data, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode course metadata: %w", err)
	}
	data = append(data, '\n')
	if _, err := validateCourseMetadataWithSourceDescriptions(data, options.Locale, catalog, targets, glossary, sourceDescriptions); err != nil {
		return nil, fmt.Errorf("validate assembled course metadata: %w", err)
	}
	return data, nil
}

// RefreshCourseMetadata produces a complete current metadata asset while
// requiring new AI descriptions only for Pages whose existing metadata
// identity is stale. It never treats the previous description as new output.
func RefreshCourseMetadata(root string, catalog *Catalog, options CourseMetadataRefreshOptions) ([]byte, []string, error) {
	return refreshCourseMetadataWithCompatibilityStats(root, catalog, options, nil)
}

// Stats are invocation-local test instrumentation, not workflow state.
func refreshCourseMetadataWithCompatibilityStats(root string, catalog *Catalog, options CourseMetadataRefreshOptions, stats *glossaryCompatibilityPrepareStats) ([]byte, []string, error) {
	if catalog == nil {
		return nil, nil, fmt.Errorf("catalog is required")
	}
	basePath, err := courseMetadataInputPath(root, options.Locale, catalog)
	if err != nil {
		return nil, nil, err
	}
	baseData, err := os.ReadFile(basePath)
	if err != nil {
		return nil, nil, fmt.Errorf("read course metadata refresh base: %w", err)
	}
	return refreshCourseMetadataFromBase(root, catalog, options, baseData, nil, stats)
}

// The history verifier uses the same refresh contract with exact archived base
// bytes and a reconstructed, verified pre-refresh compatibility world.
func refreshCourseMetadataFromBase(root string, catalog *Catalog, options CourseMetadataRefreshOptions, baseData []byte, compatibility func(CoursePageMetadata) bool, stats *glossaryCompatibilityPrepareStats) ([]byte, []string, error) {
	base, err := decodeCourseMetadata(baseData)
	if err != nil {
		return nil, nil, fmt.Errorf("parse course metadata refresh base: %w", err)
	}
	if err := requirePackageSEOV2(catalog, base.SchemaVersion); err != nil {
		return nil, nil, err
	}
	if _, _, err := courseMetadataContract(base.SchemaVersion); err != nil {
		return nil, nil, fmt.Errorf("course metadata refresh base: %w", err)
	}
	if options.SchemaVersion != 0 && base.SchemaVersion != options.SchemaVersion {
		return nil, nil, fmt.Errorf("course metadata refresh base schema_version=%d, requested %d", base.SchemaVersion, options.SchemaVersion)
	}
	if base.Locale != options.Locale {
		return nil, nil, fmt.Errorf("course metadata refresh base locale %q does not match requested locale %q", base.Locale, options.Locale)
	}
	baseByID, err := courseMetadataBaseIndex(base, catalog)
	if err != nil {
		return nil, nil, err
	}
	if _, _, err := pageSEOSourceSuccessorEvidence(root, catalog, base); err != nil {
		return nil, nil, err
	}
	inputs, err := loadCourseInputs(root, options.Locale, catalog, base.SchemaVersion)
	if err != nil {
		return nil, nil, err
	}
	targets, glossary, sourceDescriptions := inputs.targets, inputs.glossary, inputs.source
	glossaryHash := sum(glossary)
	contract, prompt, _ := courseMetadataContract(base.SchemaVersion)
	sourceByID := courseSourceDescriptionsByID(sourceDescriptions)
	staleByID := make(map[string]bool, len(catalog.Pages))
	// Share the lazy compatibility world across every Page and final validation.
	if compatibility == nil {
		compatibility = seoGlossaryCompatibility(root, options.Locale, catalog, glossaryHash, stats)
	}
	stale := selectStaleCourseMetadataPages(base, catalog, baseByID, targets, glossaryHash, sourceByID, compatibility)
	for _, id := range stale {
		staleByID[id] = true
	}
	descriptionByID, err := parseCourseDescriptions(options.Descriptions)
	if err != nil {
		return nil, nil, err
	}
	for pageID := range descriptionByID {
		if _, ok := baseByID[pageID]; !ok {
			return nil, nil, fmt.Errorf("course refresh descriptions has extra page_id %q", pageID)
		}
		if !staleByID[pageID] {
			return nil, nil, fmt.Errorf("course refresh descriptions has non-stale page_id %q", pageID)
		}
	}
	if missing := missingCourseDescriptionIDs(stale, descriptionByID); len(missing) > 0 {
		return nil, nil, fmt.Errorf("course refresh descriptions is missing stale page(s): %s", strings.Join(missing, ", "))
	}

	metadata := CourseMetadata{
		SchemaVersion: base.SchemaVersion, Locale: options.Locale, GeneratorContract: contract,
		Pages: make([]CoursePageMetadata, 0, len(catalog.Pages)),
	}
	for _, page := range catalog.Pages {
		entry := baseByID[page.ID]
		if staleByID[page.ID] {
			entry = CoursePageMetadata{
				PageID: page.ID, Route: page.Route, Description: descriptionByID[page.ID],
				SourceSHA256: page.SourceSHA256, TargetSHA256: sum(targets[page.ID]), GlossarySHA256: glossaryHash,
				Generation: CourseMetadataGeneration{Provider: options.Provider, Model: options.Model, PromptVersion: prompt, GeneratedAt: options.GeneratedAt},
			}
			if base.SchemaVersion == CourseMetadataSchemaVersionV2 {
				entry.SourceDescriptionSHA256 = sum([]byte(sourceByID[page.ID].Description))
			}
		}
		metadata.Pages = append(metadata.Pages, entry)
	}
	data, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("encode refreshed course metadata: %w", err)
	}
	data = append(data, '\n')
	if _, err := validateCourseMetadataWithSourceDescriptions(data, options.Locale, catalog, targets, glossary, sourceDescriptions, compatibility); err != nil {
		return nil, nil, fmt.Errorf("validate refreshed course metadata: %w", err)
	}
	return data, stale, nil
}

// ReviseCourseMetadata replaces descriptions and generation provenance for an
// explicit language-quality revision subset. The base asset must pass current
// strict validation so stale identity remains the exclusive domain of refresh.
func ReviseCourseMetadata(root string, catalog *Catalog, options CourseMetadataRevisionOptions) ([]byte, []string, error) {
	if catalog == nil {
		return nil, nil, fmt.Errorf("catalog is required")
	}
	descriptionByID, err := parseCourseDescriptions(options.Descriptions)
	if err != nil {
		return nil, nil, err
	}
	if len(descriptionByID) == 0 {
		return nil, nil, fmt.Errorf("course revision descriptions must select at least one page")
	}
	basePath, err := courseMetadataInputPath(root, options.Locale, catalog)
	if err != nil {
		return nil, nil, err
	}
	baseData, err := os.ReadFile(basePath)
	if err != nil {
		return nil, nil, fmt.Errorf("read course metadata revision base: %w", err)
	}
	base, err := decodeCourseMetadata(baseData)
	if err != nil {
		return nil, nil, fmt.Errorf("parse course metadata revision base: %w", err)
	}
	if err := requirePackageSEOV2(catalog, base.SchemaVersion); err != nil {
		return nil, nil, err
	}
	contract, prompt, err := courseMetadataContract(base.SchemaVersion)
	if err != nil {
		return nil, nil, fmt.Errorf("course metadata revision base: %w", err)
	}
	if options.SchemaVersion != 0 && base.SchemaVersion != options.SchemaVersion {
		return nil, nil, fmt.Errorf("course metadata revision base schema_version=%d, requested %d", base.SchemaVersion, options.SchemaVersion)
	}
	if base.Locale != options.Locale {
		return nil, nil, fmt.Errorf("course metadata revision base locale %q does not match requested locale %q", base.Locale, options.Locale)
	}
	inputs, err := loadCourseInputs(root, options.Locale, catalog, base.SchemaVersion)
	if err != nil {
		return nil, nil, err
	}
	targets, glossary, sourceDescriptions := inputs.targets, inputs.glossary, inputs.source
	sourceByID := courseSourceDescriptionsByID(sourceDescriptions)
	compatible := seoGlossaryCompatibility(root, options.Locale, catalog, sum(glossary), nil)
	validatedBase, err := inputs.validate(base, options.Locale, catalog, compatible)
	if err != nil {
		return nil, nil, fmt.Errorf("course metadata revision base is not current and valid; use course-metadata refresh for stale identity: %w", err)
	}
	baseByID := make(map[string]CoursePageMetadata, len(validatedBase.Pages))
	for _, entry := range validatedBase.Pages {
		baseByID[entry.PageID] = entry
	}
	for pageID := range descriptionByID {
		if _, ok := baseByID[pageID]; !ok {
			return nil, nil, fmt.Errorf("course revision descriptions has unknown page_id %q", pageID)
		}
	}

	glossaryHash := sum(glossary)
	revised := make([]string, 0, len(descriptionByID))
	metadata := CourseMetadata{
		SchemaVersion: base.SchemaVersion, Locale: options.Locale, GeneratorContract: contract,
		Pages: make([]CoursePageMetadata, 0, len(catalog.Pages)),
	}
	for _, page := range catalog.Pages {
		entry := baseByID[page.ID]
		description, selected := descriptionByID[page.ID]
		if selected {
			entry = CoursePageMetadata{
				PageID: page.ID, Route: page.Route, Description: description,
				SourceSHA256: page.SourceSHA256, TargetSHA256: sum(targets[page.ID]), GlossarySHA256: glossaryHash,
				Generation: CourseMetadataGeneration{Provider: options.Provider, Model: options.Model, PromptVersion: prompt, GeneratedAt: options.GeneratedAt},
			}
			if base.SchemaVersion == CourseMetadataSchemaVersionV2 {
				entry.SourceDescriptionSHA256 = sum([]byte(sourceByID[page.ID].Description))
			}
			revised = append(revised, page.ID)
		}
		metadata.Pages = append(metadata.Pages, entry)
	}
	data, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("encode revised course metadata: %w", err)
	}
	data = append(data, '\n')
	if _, err := validateCourseMetadataWithSourceDescriptions(data, options.Locale, catalog, targets, glossary, sourceDescriptions, compatible); err != nil {
		return nil, nil, fmt.Errorf("validate revised course metadata: %w", err)
	}
	return data, revised, nil
}

func parseCourseDescriptions(data []byte) (map[string]string, error) {
	var descriptions courseDescriptionsFile
	if err := decodeCourseJSON(data, &descriptions); err != nil {
		return nil, fmt.Errorf("parse course descriptions: %w", err)
	}
	descriptionByID := make(map[string]string, len(descriptions.Pages))
	for _, entry := range descriptions.Pages {
		if _, exists := descriptionByID[entry.PageID]; exists {
			return nil, fmt.Errorf("course descriptions has duplicate page_id %q", entry.PageID)
		}
		descriptionByID[entry.PageID] = entry.Description
	}
	return descriptionByID, nil
}

func decodeCourseMetadata(data []byte) (*CourseMetadata, error) {
	var metadata CourseMetadata
	if err := decodeCourseJSON(data, &metadata); err != nil {
		return nil, err
	}
	return &metadata, nil
}

func courseMetadataContract(schemaVersion int) (string, string, error) {
	switch schemaVersion {
	case CourseMetadataSchemaVersion:
		return CourseMetadataGeneratorContract, CourseMetadataPromptVersion, nil
	case CourseMetadataSchemaVersionV2:
		return CourseMetadataGeneratorContractV2, CourseMetadataPromptVersionV2, nil
	default:
		return "", "", fmt.Errorf("course metadata schema_version=%d is unsupported", schemaVersion)
	}
}

func courseSourceDescriptionsByID(source *CourseSourceDescriptions) map[string]CourseSourceDescriptionPage {
	if source == nil {
		return nil
	}
	byID := make(map[string]CourseSourceDescriptionPage, len(source.Pages))
	for _, page := range source.Pages {
		byID[page.PageID] = page
	}
	return byID
}

func courseMetadataBaseIndex(metadata *CourseMetadata, catalog *Catalog) (map[string]CoursePageMetadata, error) {
	expected := make(map[string]struct{}, len(catalog.Pages))
	for _, page := range catalog.Pages {
		expected[page.ID] = struct{}{}
	}
	entries := make(map[string]CoursePageMetadata, len(metadata.Pages))
	seenBaseIDs := make(map[string]bool, len(metadata.Pages))
	for i, entry := range metadata.Pages {
		if seenBaseIDs[entry.PageID] {
			return nil, fmt.Errorf("course metadata refresh base has duplicate page_id %q", entry.PageID)
		}
		seenBaseIDs[entry.PageID] = true
		id := entry.PageID
		if metadata.SchemaVersion == CourseMetadataSchemaVersionV2 && i < len(catalog.Pages) && id != catalog.Pages[i].ID {
			page := catalog.Pages[i]
			if !catalog.pageSEO.predecessorPageMatches(entry, page) {
				return nil, fmt.Errorf("course metadata refresh base page %d has page_id %q, want catalog page_id %q", i, entry.PageID, page.ID)
			}
			id = page.ID
		}
		if _, ok := expected[id]; !ok {
			return nil, fmt.Errorf("course metadata refresh base has extra page_id %q", entry.PageID)
		}
		if _, exists := entries[id]; exists {
			return nil, fmt.Errorf("course metadata refresh base has duplicate page_id %q", entry.PageID)
		}
		entries[id] = entry
	}
	missing := make([]string, 0)
	for _, page := range catalog.Pages {
		if _, ok := entries[page.ID]; !ok {
			missing = append(missing, page.ID)
		}
	}
	if len(missing) > 0 || len(entries) != len(catalog.Pages) {
		sort.Strings(missing)
		return nil, fmt.Errorf("course metadata refresh base page set does not match current catalog; missing page(s): %s", strings.Join(missing, ", "))
	}
	return entries, nil
}

func courseMetadataEntryIsStale(metadata *CourseMetadata, entry CoursePageMetadata, page Page, target []byte, glossaryHash string, sourceByID map[string]CourseSourceDescriptionPage, compatible ...bool) bool {
	contract, prompt, err := courseMetadataContract(metadata.SchemaVersion)
	if err != nil {
		return true
	}
	stale := metadata.GeneratorContract != contract || entry.PageID != page.ID || entry.Route != page.Route ||
		entry.SourceSHA256 != page.SourceSHA256 || entry.TargetSHA256 != sum(target) ||
		(entry.GlossarySHA256 != glossaryHash && (len(compatible) == 0 || !compatible[0])) || entry.Generation.PromptVersion != prompt
	if metadata.SchemaVersion == CourseMetadataSchemaVersionV2 {
		source, ok := sourceByID[page.ID]
		stale = stale || !ok || entry.SourceDescriptionSHA256 != sum([]byte(source.Description))
	}
	return stale
}

func missingCourseDescriptionIDs(stale []string, descriptions map[string]string) []string {
	missing := make([]string, 0)
	for _, pageID := range stale {
		if _, ok := descriptions[pageID]; !ok {
			missing = append(missing, pageID)
		}
	}
	return missing
}

func validateCourseMetadata(data []byte, locale string, catalog *Catalog, targets map[string][]byte, glossary []byte) (*CourseMetadata, error) {
	return validateCourseMetadataWithSourceDescriptions(data, locale, catalog, targets, glossary, nil)
}

func validateCourseMetadataWithSourceDescriptions(data []byte, locale string, catalog *Catalog, targets map[string][]byte, glossary []byte, sourceDescriptions *CourseSourceDescriptions, compatible ...func(CoursePageMetadata) bool) (*CourseMetadata, error) {
	metadata, err := decodeCourseMetadata(data)
	if err != nil {
		return nil, fmt.Errorf("parse course metadata: %w", err)
	}
	in := courseInputs{targets: targets, glossary: glossary, source: sourceDescriptions}
	return in.validate(metadata, locale, catalog, compatible...)
}

func (in *courseInputs) validate(metadata *CourseMetadata, locale string, catalog *Catalog, compatible ...func(CoursePageMetadata) bool) (*CourseMetadata, error) {
	targets, glossary, sourceDescriptions := in.targets, in.glossary, in.source
	if err := requirePackageSEOV2(catalog, metadata.SchemaVersion); err != nil {
		return nil, err
	}
	contract, prompt, err := courseMetadataContract(metadata.SchemaVersion)
	if err != nil {
		return nil, err
	}
	if metadata.Locale != locale {
		return nil, fmt.Errorf("course metadata locale %q does not match requested locale %q", metadata.Locale, locale)
	}
	if metadata.GeneratorContract != contract {
		return nil, fmt.Errorf("course metadata generator_contract %q is stale; want %q", metadata.GeneratorContract, contract)
	}
	var sourceByID map[string]CourseSourceDescriptionPage
	if metadata.SchemaVersion == CourseMetadataSchemaVersionV2 {
		if sourceDescriptions == nil {
			return nil, fmt.Errorf("course metadata schema v2 requires current canonical English source descriptions")
		}
		sourceByID = courseSourceDescriptionsByID(sourceDescriptions)
	}
	glossaryHash := sum(glossary)
	return validateCoursePageEntries(metadata, catalog, prompt, func(page Page, entry CoursePageMetadata) error {
		if entry.SourceSHA256 != page.SourceSHA256 {
			return fmt.Errorf("%s: source_sha256 is stale", entry.PageID)
		}
		if metadata.SchemaVersion == CourseMetadataSchemaVersion {
			if entry.SourceDescriptionSHA256 != "" {
				return fmt.Errorf("%s: source_description_sha256 is not valid in schema v1", entry.PageID)
			}
		} else {
			source, ok := sourceByID[entry.PageID]
			if !ok || entry.SourceDescriptionSHA256 != sum([]byte(source.Description)) {
				return fmt.Errorf("%s: source_description_sha256 is stale", entry.PageID)
			}
		}
		target, ok := targets[entry.PageID]
		if !ok {
			return fmt.Errorf("%s: canonical Page target is missing", entry.PageID)
		}
		if entry.TargetSHA256 != sum(target) {
			return fmt.Errorf("%s: target_sha256 is stale", entry.PageID)
		}
		if entry.GlossarySHA256 != glossaryHash && (len(compatible) == 0 || !compatible[0](entry)) {
			return fmt.Errorf("%s: glossary_sha256 is stale", entry.PageID)
		}
		return nil
	})
}

// Current readers compare each input with its live authority. Archiving an
// old v1 before full v2 assembly checks the old pins' form, not their freshness.
// Both paths require the same exact inventory, text and real provenance.
func validateCoursePageEntries(metadata *CourseMetadata, catalog *Catalog, prompt string, checkInputs func(Page, CoursePageMetadata) error) (*CourseMetadata, error) {
	if metadata.SchemaVersion == CourseMetadataSchemaVersionV2 && len(metadata.Pages) != len(catalog.Pages) {
		return nil, fmt.Errorf("course metadata pages=%d, catalog pages=%d", len(metadata.Pages), len(catalog.Pages))
	}

	expected := make(map[string]Page, len(catalog.Pages))
	for _, page := range catalog.Pages {
		expected[page.ID] = page
	}
	seenPages := make(map[string]struct{}, len(metadata.Pages))
	seenRoutes := make(map[string]string, len(metadata.Pages))
	seenDescriptions := make(map[string]string, len(metadata.Pages))
	seenNormalized := make(map[string]string, len(metadata.Pages))
	for i, entry := range metadata.Pages {
		if _, ok := seenPages[entry.PageID]; ok {
			return nil, fmt.Errorf("course metadata has duplicate page_id %q", entry.PageID)
		}
		seenPages[entry.PageID] = struct{}{}
		page, ok := expected[entry.PageID]
		if !ok {
			return nil, fmt.Errorf("course metadata has extra page_id %q", entry.PageID)
		}
		if metadata.SchemaVersion == CourseMetadataSchemaVersionV2 && entry.PageID != catalog.Pages[i].ID {
			return nil, fmt.Errorf("course metadata page %d has page_id %q, want catalog page_id %q", i, entry.PageID, catalog.Pages[i].ID)
		}
		if prior := seenRoutes[entry.Route]; prior != "" {
			return nil, fmt.Errorf("course metadata pages %q and %q have duplicate route %q", prior, entry.PageID, entry.Route)
		}
		seenRoutes[entry.Route] = entry.PageID
		if entry.Route != page.Route {
			return nil, fmt.Errorf("%s: route %q is stale; want %q", entry.PageID, entry.Route, page.Route)
		}
		if err := checkInputs(page, entry); err != nil {
			return nil, err
		}
		if entry.Generation.PromptVersion != prompt {
			return nil, fmt.Errorf("%s: prompt_version %q is stale; want %q", entry.PageID, entry.Generation.PromptVersion, prompt)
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
			return nil, fmt.Errorf("course metadata pages %q and %q have exact duplicate descriptions", prior, entry.PageID)
		}
		seenDescriptions[entry.Description] = entry.PageID
		normalized := normalizeCourseDescription(entry.Description)
		if prior := seenNormalized[normalized]; prior != "" {
			return nil, fmt.Errorf("course metadata pages %q and %q have normalized duplicate descriptions", prior, entry.PageID)
		}
		seenNormalized[normalized] = entry.PageID
	}

	var missing []string
	for _, page := range catalog.Pages {
		if _, ok := seenPages[page.ID]; !ok {
			missing = append(missing, page.ID)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return nil, fmt.Errorf("course metadata is missing page(s): %s", strings.Join(missing, ", "))
	}
	if len(metadata.Pages) != len(catalog.Pages) {
		return nil, fmt.Errorf("course metadata pages=%d, catalog pages=%d", len(metadata.Pages), len(catalog.Pages))
	}
	return metadata, nil
}

func validateCourseDescription(description string) error {
	if strings.TrimSpace(description) == "" {
		return fmt.Errorf("description is empty")
	}
	if description != strings.TrimSpace(description) {
		return fmt.Errorf("description has leading or trailing whitespace")
	}
	for _, r := range description {
		if r == '\n' || r == '\r' || unicode.IsControl(r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r) {
			return fmt.Errorf("description must be one paragraph without control characters or line breaks")
		}
	}
	if htmlTagRE.MatchString(description) {
		return fmt.Errorf("description contains an HTML tag")
	}
	if strings.Contains(description, "```") || strings.Contains(description, "~~~") {
		return fmt.Errorf("description contains a Markdown code fence")
	}
	if containsCourseDescriptionURL(description) {
		return fmt.Errorf("description contains a URL")
	}
	length := utf8.RuneCountInString(description)
	if length < CourseDescriptionMinRunes {
		return fmt.Errorf("description length=%d, minimum=%d Unicode code points", length, CourseDescriptionMinRunes)
	}
	if length > CourseDescriptionMaxRunes {
		return fmt.Errorf("description length=%d, maximum=%d Unicode code points", length, CourseDescriptionMaxRunes)
	}
	if normalizeCourseDescription(description) == "" {
		return fmt.Errorf("description has no letters or numbers")
	}
	return nil
}

func containsCourseDescriptionURL(description string) bool {
	if schemeURLRE.MatchString(description) || wwwURLRE.MatchString(description) {
		return true
	}
	for _, match := range bareDomainURLRE.FindAllString(description, -1) {
		// A lowercase package qualifier followed by an exported Go identifier,
		// such as io.Reader, is a selector rather than a bare domain.
		if goSelectorRE.MatchString(match) {
			continue
		}
		return true
	}
	return false
}

func normalizeCourseDescription(description string) string {
	var normalized strings.Builder
	for _, r := range strings.ToLower(description) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			normalized.WriteRune(r)
		}
	}
	return normalized.String()
}

// CheckCourseDescriptionScope uses the strict normal description decoder to
// bind a maintenance output to its exact explicitly selected Generation set.
func CheckCourseDescriptionScope(data []byte, pageIDs []string) error {
	descriptions, err := parseCourseDescriptions(data)
	if err != nil {
		return err
	}
	if len(descriptions) != len(pageIDs) {
		return fmt.Errorf("course description output exact-set mismatch")
	}
	for _, id := range pageIDs {
		if _, ok := descriptions[id]; !ok {
			return fmt.Errorf("course description output missing %s", id)
		}
	}
	return nil
}
