package i18n

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const CourseMaintenanceGenerationBundleSchemaVersion = 1

var ErrNoStaleCoursePages = errors.New("course metadata has no stale Pages to refresh")

type CourseMaintenanceGenerationBundleOptions struct {
	Locale      string
	TaskKind    string
	PageIDs     []string
	FindingPath string
}

type CourseMaintenanceGenerationContext struct {
	SchemaVersion     int                               `json:"schema_version"`
	Kind              string                            `json:"kind"`
	TaskKind          string                            `json:"task_kind"`
	Locale            string                            `json:"locale"`
	SelectedPageIDs   []string                          `json:"selected_page_ids"`
	Instruction       string                            `json:"instruction"`
	ExpectedOutput    string                            `json:"expected_output"`
	BaseSchemaVersion int                               `json:"base_schema_version,omitempty"`
	GeneratorContract string                            `json:"generator_contract,omitempty"`
	Constraints       string                            `json:"constraints,omitempty"`
	Pages             []CourseMaintenanceGenerationPage `json:"pages,omitempty"`
}

type CourseMaintenanceGenerationPage struct {
	PageID         string             `json:"page_id"`
	Route          string             `json:"route"`
	EnglishSource  string             `json:"english_source"`
	ReadyTarget    string             `json:"ready_target"`
	SourceSHA256   string             `json:"source_sha256"`
	TargetSHA256   string             `json:"target_sha256"`
	GlossarySHA256 string             `json:"glossary_sha256"`
	BaseEntry      CoursePageMetadata `json:"base_entry"`
}

type CourseMaintenanceGenerationBundleManifest struct {
	SchemaVersion       int                   `json:"schema_version"`
	Kind                string                `json:"kind"`
	TaskKind            string                `json:"task_kind"`
	Locale              string                `json:"locale"`
	SelectedPageIDs     []string              `json:"selected_page_ids"`
	FindingPath         string                `json:"finding_path,omitempty"`
	InputIdentitySHA256 string                `json:"input_identity_sha256"`
	Files               []TransportBundleFile `json:"files"`
}

// ExportCourseMaintenanceGenerationBundle transports schema-v1 maintenance input
// or the complete schema-v2 localization context with the current base. The
// existing refresh/revise commands remain the only formal mutation path.
func ExportCourseMaintenanceGenerationBundle(root string, catalog *Catalog, options CourseMaintenanceGenerationBundleOptions) ([]byte, CourseMaintenanceGenerationBundleManifest, error) {
	if options.TaskKind != "refresh" && options.TaskKind != "revise" {
		return nil, CourseMaintenanceGenerationBundleManifest{}, fmt.Errorf("course maintenance generation task must be refresh or revise")
	}
	if catalog == nil {
		return nil, CourseMaintenanceGenerationBundleManifest{}, fmt.Errorf("catalog is required")
	}
	if err := ValidateLocaleName(options.Locale); err != nil {
		return nil, CourseMaintenanceGenerationBundleManifest{}, err
	}
	basePath, err := courseMetadataInputPath(root, options.Locale, catalog)
	if err != nil {
		return nil, CourseMaintenanceGenerationBundleManifest{}, err
	}
	rel, err := filepath.Rel(root, basePath)
	if err != nil {
		return nil, CourseMaintenanceGenerationBundleManifest{}, err
	}
	baseRepo := filepath.ToSlash(rel)
	baseData, err := os.ReadFile(basePath)
	if err != nil {
		return nil, CourseMaintenanceGenerationBundleManifest{}, fmt.Errorf("read course metadata maintenance base: %w", err)
	}
	base, err := decodeCourseMetadata(baseData)
	if err != nil || base.Locale != options.Locale {
		return nil, CourseMaintenanceGenerationBundleManifest{}, fmt.Errorf("invalid course maintenance generation base for %s: %v", options.Locale, err)
	}
	if err := requirePackageSEOV2(catalog, base.SchemaVersion); err != nil {
		return nil, CourseMaintenanceGenerationBundleManifest{}, err
	}
	if _, _, err := courseMetadataContract(base.SchemaVersion); err != nil {
		return nil, CourseMaintenanceGenerationBundleManifest{}, err
	}
	inputs, err := loadCourseGenerationInputs(root, options.Locale, catalog, base.SchemaVersion)
	if err != nil {
		return nil, CourseMaintenanceGenerationBundleManifest{}, err
	}
	baseByID, err := courseMetadataBaseIndex(base, catalog)
	if err != nil {
		return nil, CourseMaintenanceGenerationBundleManifest{}, err
	}
	compatible := seoGlossaryCompatibility(root, options.Locale, catalog, sum(inputs.glossary), nil)

	selected := []string{}
	if options.TaskKind == "refresh" {
		if len(options.PageIDs) != 0 || options.FindingPath != "" {
			return nil, CourseMaintenanceGenerationBundleManifest{}, fmt.Errorf("course refresh generation derives the exact stale subset; page IDs and finding are not accepted")
		}
		selected, err = inputs.stalePages(options.Locale, catalog, base, baseByID, compatible)
		if err != nil {
			return nil, CourseMaintenanceGenerationBundleManifest{}, err
		}
		if len(selected) == 0 {
			return nil, CourseMaintenanceGenerationBundleManifest{}, ErrNoStaleCoursePages
		}
	} else {
		if len(options.PageIDs) == 0 || options.FindingPath == "" {
			return nil, CourseMaintenanceGenerationBundleManifest{}, fmt.Errorf("course revise generation requires page IDs and a repository finding path")
		}
		if _, err := inputs.validate(base, options.Locale, catalog, compatible); err != nil {
			return nil, CourseMaintenanceGenerationBundleManifest{}, fmt.Errorf("course revise generation base is not current: %w", err)
		}
		known := make(map[string]bool, len(catalog.Pages))
		for _, page := range catalog.Pages {
			known[page.ID] = true
		}
		seen := map[string]bool{}
		for _, pageID := range options.PageIDs {
			if !known[pageID] || seen[pageID] {
				return nil, CourseMaintenanceGenerationBundleManifest{}, fmt.Errorf("invalid or duplicate course revise page_id %q", pageID)
			}
			seen[pageID] = true
			selected = append(selected, pageID)
		}
		sort.Slice(selected, func(i, j int) bool {
			return catalogPageIndex(catalog, selected[i]) < catalogPageIndex(catalog, selected[j])
		})
	}

	type entry struct {
		path, repositoryPath string
		data                 []byte
	}
	entries := []entry{{"formal/course-metadata.json", baseRepo, baseData}}
	if ref, data, err := pageSEOSourceSuccessorEvidence(root, catalog, base); err != nil {
		return nil, CourseMaintenanceGenerationBundleManifest{}, err
	} else if data != nil {
		entries = append(entries, entry{"formal/source-successor-manifest.json", ref.Path, data})
	}
	if base.SchemaVersion == CourseMetadataSchemaVersionV2 {
		files, localization, err := courseLocalizationEntries(root, options.Locale, catalog, inputs)
		if err != nil {
			return nil, CourseMaintenanceGenerationBundleManifest{}, err
		}
		if _, err := localization.encode(files); err != nil {
			return nil, CourseMaintenanceGenerationBundleManifest{}, err
		}
		for _, file := range files {
			entries = append(entries, entry{"localization/" + file.Path, "", file.Data})
		}
	}
	findingRepo := ""
	if options.FindingPath != "" {
		findingFull, err := filepath.Abs(options.FindingPath)
		if err != nil {
			return nil, CourseMaintenanceGenerationBundleManifest{}, err
		}
		rootAbs, err := filepath.Abs(root)
		if err != nil || !pathWithinRoot(rootAbs, findingFull) {
			return nil, CourseMaintenanceGenerationBundleManifest{}, fmt.Errorf("course revise finding must be a file inside the repository")
		}
		rel, err := filepath.Rel(rootAbs, findingFull)
		if err != nil {
			return nil, CourseMaintenanceGenerationBundleManifest{}, err
		}
		findingRepo = filepath.ToSlash(rel)
		findingData, err := readCompatibilityFile(root, findingRepo)
		if err != nil {
			return nil, CourseMaintenanceGenerationBundleManifest{}, fmt.Errorf("read course revise finding: %w", err)
		}
		if len(bytes.TrimSpace(findingData)) == 0 {
			return nil, CourseMaintenanceGenerationBundleManifest{}, fmt.Errorf("empty course revise finding")
		}
		entries = append(entries, entry{"formal/reviewer-finding", findingRepo, findingData})
	}
	context := CourseMaintenanceGenerationContext{
		SchemaVersion:   CourseMaintenanceGenerationBundleSchemaVersion,
		Kind:            "go-tour-i18n/course-seo-maintenance-generation-context",
		TaskKind:        options.TaskKind,
		Locale:          options.Locale,
		SelectedPageIDs: selected,
		ExpectedOutput:  "localized-descriptions.json",
		Instruction:     "Generate only the selected page_id/description JSON subset. Canonical English description remains the exclusive semantic-scope authority; do not modify formal course metadata or claim review approval.",
	}
	if base.SchemaVersion == CourseMetadataSchemaVersion {
		targets, glossary := inputs.targets, inputs.glossary
		context.BaseSchemaVersion = base.SchemaVersion
		context.GeneratorContract = CourseMetadataGeneratorContract
		context.Instruction = "Generate only the exact selected stale Page subset using each Page's complete English source, complete ready canonical locale target, current glossary and base entry under course-seo-description-v1. Do not use canonical source-description authority, change the metadata schema, or claim review approval. Output only {\"pages\":[{\"page_id\":\"...\",\"description\":\"...\"}]}; never output hashes, routes, schema or provenance."
		if options.TaskKind == "revise" {
			context.Instruction = "Revise only the exact selected Page descriptions using the complete English source, ready canonical locale target, current glossary, base entry and reviewer finding under course-seo-description-v1. Preserve the existing semantic scope and resolve the specified language defects. Do not use canonical source-description authority, change the metadata schema, or claim review approval. Output only {\"pages\":[{\"page_id\":\"...\",\"description\":\"...\"}]}; never output hashes, routes, schema or provenance."
		}
		context.Constraints = "Each Page independently: faithful to its complete source and ready target, current glossary consistency, 30–200 Unicode code points, plain text, no duplicated descriptions; base descriptions are maintenance context, not an additional semantic authority."
		wanted := map[string]bool{}
		for _, id := range selected {
			wanted[id] = true
		}
		for _, page := range catalog.Pages {
			if wanted[page.ID] {
				context.Pages = append(context.Pages, CourseMaintenanceGenerationPage{PageID: page.ID, Route: page.Route, EnglishSource: string(page.Source), ReadyTarget: string(targets[page.ID]), SourceSHA256: page.SourceSHA256, TargetSHA256: sum(targets[page.ID]), GlossarySHA256: sum(glossary), BaseEntry: baseByID[page.ID]})
			}
		}
		glossaryRepo := filepath.ToSlash(filepath.Join("locales", options.Locale, "glossary.yaml"))
		entries = append(entries, entry{"formal/glossary.yaml", glossaryRepo, glossary})
		for _, name := range courseLocalizationGenerationAuthorityPaths {
			data, err := readCompatibilityFile(root, name)
			if err != nil {
				return nil, CourseMaintenanceGenerationBundleManifest{}, err
			}
			entries = append(entries, entry{"authority/" + name, name, data})
		}
	}
	contextData, err := json.MarshalIndent(context, "", "  ")
	if err != nil {
		return nil, CourseMaintenanceGenerationBundleManifest{}, err
	}
	entries = append(entries, entry{"generation-context.json", "", append(contextData, '\n')})
	sort.Slice(entries, func(i, j int) bool { return entries[i].path < entries[j].path })
	files := make([]TransportBundleFile, 0, len(entries))
	zipEntries := make([]TransportBundleEntry, 0, len(entries))
	var identity strings.Builder
	for _, item := range entries {
		file := NewTransportBundleFile(item.path, item.repositoryPath, item.data)
		files = append(files, file)
		zipEntries = append(zipEntries, TransportBundleEntry{Path: item.path, Data: item.data})
		identity.WriteString(file.BundlePath + "\x00" + file.SHA256 + "\x00")
	}
	manifest := CourseMaintenanceGenerationBundleManifest{
		SchemaVersion:       CourseMaintenanceGenerationBundleSchemaVersion,
		Kind:                "go-tour-i18n/course-seo-maintenance-generation-bundle",
		TaskKind:            options.TaskKind,
		Locale:              options.Locale,
		SelectedPageIDs:     selected,
		FindingPath:         findingRepo,
		InputIdentitySHA256: sum([]byte(identity.String())),
		Files:               files,
	}
	manifestData, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, CourseMaintenanceGenerationBundleManifest{}, err
	}
	bundle, err := WriteDeterministicTransportBundle(append(manifestData, '\n'), zipEntries)
	if err != nil {
		return nil, CourseMaintenanceGenerationBundleManifest{}, err
	}
	return bundle, manifest, nil
}

func VerifyCurrentCourseMaintenanceGenerationBundle(root string, catalog *Catalog, bundle []byte) (CourseMaintenanceGenerationBundleManifest, error) {
	files, err := ReadTransportBundle(bundle, 1024, 512<<20)
	if err != nil {
		return CourseMaintenanceGenerationBundleManifest{}, err
	}
	var manifest CourseMaintenanceGenerationBundleManifest
	if err := decodeStrictBundleJSON(files["manifest.json"], &manifest); err != nil {
		return manifest, err
	}
	if manifest.SchemaVersion != CourseMaintenanceGenerationBundleSchemaVersion || manifest.Kind != "go-tour-i18n/course-seo-maintenance-generation-bundle" {
		return manifest, fmt.Errorf("course maintenance generation bundle has incompatible contract")
	}
	if err := ValidateTransportBundleInventory(files, manifest.Files, true); err != nil {
		return manifest, err
	}
	finding := ""
	if manifest.FindingPath != "" {
		finding = filepath.Join(root, filepath.FromSlash(manifest.FindingPath))
	}
	pageIDs := manifest.SelectedPageIDs
	if manifest.TaskKind == "refresh" {
		pageIDs = nil
	}
	current, currentManifest, err := ExportCourseMaintenanceGenerationBundle(root, catalog, CourseMaintenanceGenerationBundleOptions{Locale: manifest.Locale, TaskKind: manifest.TaskKind, PageIDs: pageIDs, FindingPath: finding})
	if err != nil {
		return manifest, err
	}
	if !bytes.Equal(current, bundle) {
		return manifest, fmt.Errorf("course maintenance generation bundle is stale or non-canonical")
	}
	return currentManifest, nil
}

// CurrentCourseMetadataStalePages exposes the existing maintenance selection
// to the read-only locale work inventory.
func CurrentCourseMetadataStalePages(root, locale string, catalog *Catalog, data []byte) ([]string, error) {
	result, err := AssessCourseMetadata(root, locale, catalog, data)
	if err != nil {
		return nil, err
	}
	return result.Stale, nil
}

// CourseMetadataAssessment is an in-memory inventory, never an approval.
// A v2 Surface decision must bind both current English authorities, even when
// the description texts are unchanged and no Page needs generation.
type CourseMetadataAssessment struct {
	Stale        []string
	SourceSHA256 string
	ReviewSHA256 string
}

// MatchesSurfaceInputs checks only the Course subset of an independent
// Surface proof. Reissuing the English review can change this match without
// making any individual localized description stale.
func (a *CourseMetadataAssessment) MatchesSurfaceInputs(in LocaleSurfaceReviewAInputs, metadataSHA, glossarySHA string) bool {
	return len(a.Stale) == 0 && in.CourseMetadataSHA256 == metadataSHA && in.GlossarySHA256 == glossarySHA &&
		in.CourseSourceDescriptionsSHA256 == a.SourceSHA256 && in.CourseSourceDescriptionReviewSHA256 == a.ReviewSHA256
}

func AssessCourseMetadata(root, locale string, catalog *Catalog, data []byte) (*CourseMetadataAssessment, error) {
	base, err := decodeCourseMetadata(data)
	if err != nil {
		return nil, err
	}
	if base.Locale != locale {
		return nil, fmt.Errorf("course metadata locale mismatch")
	}
	inputs, err := loadCourseInputs(root, locale, catalog, base.SchemaVersion)
	if err != nil {
		return nil, err
	}
	baseByID, err := courseMetadataBaseIndex(base, catalog)
	if err != nil {
		return nil, err
	}
	stale, err := inputs.stalePages(locale, catalog, base, baseByID, seoGlossaryCompatibility(root, locale, catalog, sum(inputs.glossary), nil))
	if err != nil {
		return nil, err
	}
	result := &CourseMetadataAssessment{Stale: stale, ReviewSHA256: inputs.review}
	if inputs.source != nil {
		result.SourceSHA256 = sum(inputs.sourceData)
	}
	return result, nil
}

// An empty stale set is a positive claim of currentness. Identity comparison
// alone says nothing about invalid provenance, text or duplicate descriptions.
func (in *courseInputs) stalePages(locale string, catalog *Catalog, base *CourseMetadata, baseByID map[string]CoursePageMetadata, compatible func(CoursePageMetadata) bool) ([]string, error) {
	stale := selectStaleCourseMetadataPages(base, catalog, baseByID, in.targets, sum(in.glossary), courseSourceDescriptionsByID(in.source), compatible)
	if len(stale) == 0 {
		if _, err := in.validate(base, locale, catalog, compatible); err != nil {
			return nil, err
		}
	}
	return stale, nil
}

// Both refresh execution and maintenance transport select through this same
// existing entry predicate and prepared glossary compatibility world.
func selectStaleCourseMetadataPages(base *CourseMetadata, catalog *Catalog, baseByID map[string]CoursePageMetadata, targets map[string][]byte, glossaryHash string, sourceByID map[string]CourseSourceDescriptionPage, compatible func(CoursePageMetadata) bool) []string {
	stale := []string{}
	for _, page := range catalog.Pages {
		if courseMetadataEntryIsStale(base, baseByID[page.ID], page, targets[page.ID], glossaryHash, sourceByID, compatible(baseByID[page.ID])) {
			stale = append(stale, page.ID)
		}
	}
	return stale
}

func catalogPageIndex(catalog *Catalog, pageID string) int {
	for index, page := range catalog.Pages {
		if page.ID == pageID {
			return index
		}
	}
	return len(catalog.Pages)
}
