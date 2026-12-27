package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
)

const CourseLocalizationGenerationBundleSchemaVersion = 1

var courseLocalizationGenerationAuthorityPaths = []string{
	"AGENTS.md",
	"docs/WORKFLOW_HANDOFF.md",
	"docs/CHATGPT_LANGUAGE_GENERATION.md",
	"docs/CODEX_TRANSLATION.md",
	"docs/COURSE_SEO_METADATA.md",
	"docs/TRANSLATION_WORKFLOW.md",
}

func VerifyCurrentCourseLocalizationGenerationBundle(root, locale string, catalog *Catalog, bundle []byte) (CourseLocalizationGenerationBundleManifest, error) {
	files, err := ReadTransportBundle(bundle, 512, 256<<20)
	if err != nil {
		return CourseLocalizationGenerationBundleManifest{}, err
	}
	var manifest CourseLocalizationGenerationBundleManifest
	if err := decodeStrictBundleJSON(files["manifest.json"], &manifest); err != nil {
		return manifest, fmt.Errorf("parse Course SEO localization bundle manifest: %w", err)
	}
	if manifest.SchemaVersion != CourseLocalizationGenerationBundleSchemaVersion || manifest.Kind != "go-tour-i18n/course-seo-localization-generation-bundle" || manifest.Locale != locale {
		return manifest, fmt.Errorf("Course SEO localization bundle identity mismatch")
	}
	inventory := []CourseLocalizationGenerationBundleFile{manifest.Context, manifest.SourceDescriptions, manifest.Glossary, manifest.LocaleIdentity}
	inventory = append(inventory, manifest.Authority...)
	if len(files) != len(inventory)+1 {
		return manifest, fmt.Errorf("Course SEO localization bundle file set mismatch")
	}
	seen := map[string]bool{"manifest.json": true}
	for _, item := range inventory {
		if err := validateTransportBundlePath(item.BundlePath); err != nil {
			return manifest, err
		}
		data, ok := files[item.BundlePath]
		if seen[item.BundlePath] || !ok || sum(data) != item.SHA256 {
			return manifest, fmt.Errorf("Course SEO localization bundle member identity mismatch: %s", item.BundlePath)
		}
		seen[item.BundlePath] = true
	}
	current, currentManifest, err := ExportCourseLocalizationGenerationBundle(root, locale, catalog)
	if err != nil {
		return manifest, err
	}
	if !bytes.Equal(current, bundle) {
		return manifest, fmt.Errorf("Course SEO localization bundle is stale or non-canonical")
	}
	return currentManifest, nil
}

type CourseLocalizationGenerationBundleFile = TransportBundleFile

type CourseLocalizationGenerationPage struct {
	Index                   int    `json:"index"`
	PageID                  string `json:"page_id"`
	Route                   string `json:"route"`
	CanonicalDescription    string `json:"canonical_description"`
	EnglishSource           string `json:"english_source"`
	ReadyTarget             string `json:"ready_target"`
	SourceSHA256            string `json:"source_sha256"`
	SourceDescriptionSHA256 string `json:"source_description_sha256"`
	TargetSHA256            string `json:"target_sha256"`
}

type CourseLocalizationGenerationContext struct {
	SchemaVersion                     int                                `json:"schema_version"`
	Kind                              string                             `json:"kind"`
	Locale                            string                             `json:"locale"`
	GeneratorContract                 string                             `json:"generator_contract"`
	CanonicalSourceDescriptionsSHA256 string                             `json:"canonical_source_descriptions_sha256"`
	CanonicalReviewAuthoritySHA256    string                             `json:"canonical_review_authority_sha256"`
	GlossarySHA256                    string                             `json:"glossary_sha256"`
	LocaleIdentity                    Locale                             `json:"locale_identity"`
	Pages                             []CourseLocalizationGenerationPage `json:"pages"`
}

type CourseLocalizationGenerationBundleManifest struct {
	SchemaVersion      int                                      `json:"schema_version"`
	Kind               string                                   `json:"kind"`
	Locale             string                                   `json:"locale"`
	PageCount          int                                      `json:"page_count"`
	Context            CourseLocalizationGenerationBundleFile   `json:"context"`
	SourceDescriptions CourseLocalizationGenerationBundleFile   `json:"source_descriptions"`
	Glossary           CourseLocalizationGenerationBundleFile   `json:"glossary"`
	LocaleIdentity     CourseLocalizationGenerationBundleFile   `json:"locale_identity"`
	Authority          []CourseLocalizationGenerationBundleFile `json:"authority"`
}

// ExportCourseLocalizationGenerationBundle creates a deterministic ZIP transport
// for schema-v2 Course SEO generation. It does not change Course SEO authority,
// metadata, status, or any review gate.
func ExportCourseLocalizationGenerationBundle(root, locale string, catalog *Catalog) ([]byte, CourseLocalizationGenerationBundleManifest, error) {
	inputs, err := loadCourseGenerationInputs(root, locale, catalog, CourseMetadataSchemaVersionV2)
	if err != nil {
		return nil, CourseLocalizationGenerationBundleManifest{}, err
	}
	entries, manifest, err := courseLocalizationEntries(root, locale, catalog, inputs)
	if err != nil {
		return nil, CourseLocalizationGenerationBundleManifest{}, err
	}
	manifestData, err := manifest.encode(entries)
	if err != nil {
		return nil, CourseLocalizationGenerationBundleManifest{}, err
	}
	bundle, err := WriteDeterministicTransportBundle(manifestData, entries)
	if err != nil {
		return nil, CourseLocalizationGenerationBundleManifest{}, err
	}
	return bundle, manifest, nil
}

func loadCourseGenerationInputs(root, locale string, catalog *Catalog, version int) (*courseInputs, error) {
	if err := RequireNewLanguageGlossaryReview(root, locale); err != nil {
		return nil, err
	}
	if _, err := localeWorkflowDirectory(root, locale); err != nil {
		return nil, err
	}
	return loadCourseInputs(root, locale, catalog, version)
}

// Keep the standalone transport limits even when embedding its payload.
func (m CourseLocalizationGenerationBundleManifest) encode(entries []TransportBundleEntry) ([]byte, error) {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, err
	}
	b = append(b, '\n')
	remaining := int64(256<<20) - int64(len(b))
	for _, entry := range entries {
		remaining -= int64(len(entry.Data))
	}
	if len(entries)+1 > 512 || remaining < 0 {
		return nil, fmt.Errorf("course localization exceeds transport limits")
	}
	return b, nil
}

// Maintenance embeds these same bytes without a throwaway inner ZIP.
func courseLocalizationEntries(root, locale string, catalog *Catalog, inputs *courseInputs) ([]TransportBundleEntry, CourseLocalizationGenerationBundleManifest, error) {
	sourceDescriptions, sourceDescriptionsData, reviewAuthority := inputs.source, inputs.sourceData, inputs.review
	targets, glossaryData := inputs.targets, inputs.glossary
	if len(sourceDescriptions.Pages) != len(catalog.Pages) {
		return nil, CourseLocalizationGenerationBundleManifest{}, fmt.Errorf("course source-description page count mismatch")
	}

	localeRepo := filepath.ToSlash(filepath.Join("locales", locale, "locale.json"))
	localeData, err := readCompatibilityFile(root, localeRepo)
	if err != nil {
		return nil, CourseLocalizationGenerationBundleManifest{}, fmt.Errorf("read locale identity: %w", err)
	}
	var localeIdentity Locale
	if err := decodeCourseJSON(localeData, &localeIdentity); err != nil {
		return nil, CourseLocalizationGenerationBundleManifest{}, fmt.Errorf("parse locale identity: %w", err)
	}
	if localeIdentity.Locale != locale {
		return nil, CourseLocalizationGenerationBundleManifest{}, fmt.Errorf("locale identity mismatch: %q", localeIdentity.Locale)
	}

	context := CourseLocalizationGenerationContext{
		SchemaVersion:                     CourseLocalizationGenerationBundleSchemaVersion,
		Kind:                              "go-tour-i18n/course-seo-localization-context",
		Locale:                            locale,
		GeneratorContract:                 "course-seo-localization-v2",
		CanonicalSourceDescriptionsSHA256: sum(sourceDescriptionsData),
		CanonicalReviewAuthoritySHA256:    reviewAuthority,
		GlossarySHA256:                    sum(glossaryData),
		LocaleIdentity:                    localeIdentity,
		Pages:                             make([]CourseLocalizationGenerationPage, 0, len(catalog.Pages)),
	}
	for i, page := range catalog.Pages {
		canonical := sourceDescriptions.Pages[i]
		if canonical.PageID != page.ID || canonical.Route != page.Route || canonical.SourceSHA256 != page.SourceSHA256 {
			return nil, CourseLocalizationGenerationBundleManifest{}, fmt.Errorf("course source-description identity mismatch at page %d", i+1)
		}
		target, ok := targets[page.ID]
		if !ok {
			return nil, CourseLocalizationGenerationBundleManifest{}, fmt.Errorf("%s: ready target missing", page.ID)
		}
		context.Pages = append(context.Pages, CourseLocalizationGenerationPage{
			Index:                   i + 1,
			PageID:                  page.ID,
			Route:                   page.Route,
			CanonicalDescription:    canonical.Description,
			EnglishSource:           string(page.Source),
			ReadyTarget:             string(target),
			SourceSHA256:            page.SourceSHA256,
			SourceDescriptionSHA256: sum([]byte(canonical.Description)),
			TargetSHA256:            sum(target),
		})
	}

	contextData, err := json.MarshalIndent(context, "", "  ")
	if err != nil {
		return nil, CourseLocalizationGenerationBundleManifest{}, err
	}
	contextData = append(contextData, '\n')

	glossaryRepo := filepath.ToSlash(filepath.Join("locales", locale, "glossary.yaml"))
	sourceDescriptionsRepo := filepath.ToSlash(courseSourceRepo(catalog))
	manifest := CourseLocalizationGenerationBundleManifest{
		SchemaVersion:      CourseLocalizationGenerationBundleSchemaVersion,
		Kind:               "go-tour-i18n/course-seo-localization-generation-bundle",
		Locale:             locale,
		PageCount:          len(context.Pages),
		Context:            CourseLocalizationGenerationBundleFile{BundlePath: "course-seo-localization.json", SHA256: sum(contextData)},
		SourceDescriptions: CourseLocalizationGenerationBundleFile{BundlePath: "formal/source-descriptions.json", RepositoryPath: sourceDescriptionsRepo, SHA256: sum(sourceDescriptionsData)},
		Glossary:           CourseLocalizationGenerationBundleFile{BundlePath: "formal/glossary.yaml", RepositoryPath: glossaryRepo, SHA256: sum(glossaryData)},
		LocaleIdentity:     CourseLocalizationGenerationBundleFile{BundlePath: "formal/locale.json", RepositoryPath: localeRepo, SHA256: sum(localeData)},
		Authority:          make([]CourseLocalizationGenerationBundleFile, 0, len(courseLocalizationGenerationAuthorityPaths)),
	}

	entries := []TransportBundleEntry{
		{Path: "course-seo-localization.json", Data: contextData},
		{Path: "formal/source-descriptions.json", Data: sourceDescriptionsData},
		{Path: "formal/glossary.yaml", Data: glossaryData},
		{Path: "formal/locale.json", Data: localeData},
	}
	authorities := courseLocalizationGenerationAuthorityPaths
	if catalog.pageSEO != nil {
		authorities = append(append([]string(nil), authorities...), "docs/PAGE_SEO.md")
	}
	for _, repoPath := range authorities {
		data, err := readCompatibilityFile(root, repoPath)
		if err != nil {
			return nil, CourseLocalizationGenerationBundleManifest{}, fmt.Errorf("read Course SEO authority %s: %w", repoPath, err)
		}
		bundlePath := filepath.ToSlash(filepath.Join("authority", repoPath))
		manifest.Authority = append(manifest.Authority, CourseLocalizationGenerationBundleFile{
			BundlePath:     bundlePath,
			RepositoryPath: repoPath,
			SHA256:         sum(data),
		})
		entries = append(entries, TransportBundleEntry{Path: bundlePath, Data: data})
	}

	return entries, manifest, nil
}
