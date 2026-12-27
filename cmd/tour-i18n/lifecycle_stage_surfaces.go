package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
)

func stageCanonicalPrepare(root string, c *i18n.Catalog, r *lifecycleStageResult, fs *flag.FlagSet, apply *bool) func() error {
	snapshot := fs.String("snapshot-id", "", "already finalized and installed Snapshot")
	finalSHA := fs.String("finalization-sha256", "", "exact Finalization SHA")
	auth := fs.String("authorization", "", "existing canonical authorization path for readonly resume")
	course := fs.String("course-output", "", "optional new exact Course SEO refresh ZIP")
	promote := fs.Bool("promote", false, "explicit already approved native Promotion before current canonical authorization")
	return func() error {
		if *promote && (r.Package != "tour-v1" || !*apply || *auth != "") {
			return fmt.Errorf("explicit approved native Promotion requires --apply and excludes existing authorization resume")
		}
		if *auth == "" {
			if err := requireStageApply(*apply); err != nil {
				return err
			}
		} else if *apply {
			return fmt.Errorf("existing authorization resume forbids --apply")
		}
		if *course != "" {
			if r.Package != "tour-v1" {
				return fmt.Errorf("native Course SEO requires Tour scope")
			}
			if err := stageNewOutput(*course); err != nil {
				return err
			}
		}
		if err := i18n.RequireQualityCheckSnapshotScope(root, c, r.Locale, *snapshot, r.Package); err != nil {
			return err
		}
		fpath, _ := stageSnapshotPath(r.Locale, *snapshot, "finalization.json")
		if _, err := stageInput(filepath.Join(root, fpath), *finalSHA); err != nil {
			return err
		}
		if *promote {
			r.begin("promotion", true)
			receiptPath := ""
			plan, err := i18n.PromoteRetranslation(root, c, i18n.RetranslationPromoteOptions{Locale: r.Locale, SnapshotID: *snapshot, Apply: true, ReceiptPath: &receiptPath})
			if err != nil {
				return err
			}
			r.done("promotion", true)
			r.Facts["promotion"] = map[string]any{"unit_count": plan.UnitCount, "changed_count": plan.ChangedCount, "unchanged_count": plan.UnchangedCount}
			if receiptPath == "" {
				return fmt.Errorf("native Promotion receipt missing")
			}
			if err := r.artifact(root, receiptPath); err != nil {
				return err
			}
		}
		var a *i18n.CurrentTranslationAuthorization
		var p string
		var err error
		if *auth != "" {
			r.begin("canonical_authorization", false)
			a, err = i18n.CheckCurrentTranslationAuthorization(root, c, *auth)
			p = *auth
			if err != nil {
				return err
			}
			r.done("canonical_authorization", false)
		} else {
			a, p, err = stageEstablishAuthorization(root, c, r, *snapshot, true, "canonical_authorization")
			if err != nil {
				return err
			}
		}
		if a.Locale != r.Locale || a.Package != r.Package || a.Historical.Finalization.SnapshotID != *snapshot || !a.Ready() || len(a.Canonical) != len(a.Units) || len(a.Units) == 0 {
			return fmt.Errorf("exact current canonical authorization required")
		}
		if err := r.artifact(root, p); err != nil {
			return err
		}
		r.Facts["authorization_identity_sha256"] = a.Identity
		r.Facts["snapshot_id"] = *snapshot
		r.Facts["compatible_count"] = a.Compatible
		r.Facts["affected_count"] = a.Affected
		r.Facts["stale_count"] = a.Stale
		r.Facts["unknown_count"] = a.Unknown
		r.Facts["canonical_target_count"] = len(a.Canonical)
		if *course != "" {
			return stageCourseBundle(root, c, r, i18n.CourseMaintenanceGenerationBundleOptions{Locale: r.Locale, TaskKind: "refresh"}, *course)
		}
		r.Result = "PASS"
		r.Stop = "canonical_authorization_ready"
		return nil
	}
}

func stageEstablishAuthorization(root string, c *i18n.Catalog, r *lifecycleStageResult, snapshot string, canonical bool, step string) (*i18n.CurrentTranslationAuthorization, string, error) {
	existing, err := stageAuthorizationInventory(root, r.Locale, snapshot)
	if err != nil {
		return nil, "", err
	}
	r.begin(step, false)
	a, path, err := i18n.EstablishCurrentTranslationAuthorization(root, c, r.Locale, snapshot, canonical)
	if err != nil {
		return nil, "", err
	}
	r.done(step, !existing[filepath.Join(root, filepath.FromSlash(path))])
	return a, path, nil
}

func stageCourseBundle(root string, c *i18n.Catalog, r *lifecycleStageResult, o i18n.CourseMaintenanceGenerationBundleOptions, output string) error {
	r.begin("course_bundle_current", false)
	b, m, err := i18n.ExportCourseMaintenanceGenerationBundle(root, c, o)
	if errors.Is(err, i18n.ErrNoStaleCoursePages) {
		r.done("course_selection", false)
		r.Result = "NO_WORK"
		r.Stop = "course_metadata_current"
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := i18n.VerifyCurrentCourseMaintenanceGenerationBundle(root, c, b); err != nil {
		return err
	}
	r.Facts["course_task"] = m.TaskKind
	r.Facts["selected_page_ids"] = m.SelectedPageIDs
	r.Facts["page_count"] = len(m.SelectedPageIDs)
	r.Facts["input_identity_sha256"] = m.InputIdentitySHA256
	r.done("course_bundle_current", false)
	if err := r.publish("course_bundle", output, b); err != nil {
		return err
	}
	r.Result = "PASS"
	r.Stop = "language_generation"
	return nil
}

func stageBundlePrepare(root string, c *i18n.Catalog, r *lifecycleStageResult, fs *flag.FlagSet, apply *bool) func() error {
	reviewID := fs.String("review-id", "", "Surface replacement or new Tour Stage A review ID")
	reviewer := fs.String("reviewer", "", "independent Tour reviewer for evidence scaffold")
	date := fs.String("date", "", "review date for evidence scaffold")
	task := fs.String("task", "", "course-localization, course-refresh, course-revise, page-seo-localization, page-seo-refresh, page-seo-revise, structured-initial, structured-revision, glossary-review, tour-surface, integrated-surface")
	output := fs.String("output", "", "new bundle output")
	finding := fs.String("finding", "", "repository-relative finding for revision")
	var pages, closures repeatedStrings
	fs.Var(&pages, "page-id", "exact SEO revise Page ID (repeatable)")
	fs.Var(&closures, "generation", "prospective Integrated Surface Closure (repeatable)")
	body := fs.String("closure", "", "body Closure for Page SEO")
	base := fs.String("base", "", "existing Page SEO base")
	full := fs.Bool("full-rereview", false, "explicit full Integrated Surface rereview")
	tourReview := fs.String("tour-review-id", "", "exact current Stage A for full rereview")
	return func() error {
		scaffold := *task == "tour-surface" && *reviewID != ""
		if scaffold {
			if !*apply || *reviewer == "" || *date == "" {
				return fmt.Errorf("Tour Surface scaffold requires explicit review identity, reviewer, date and --apply")
			}
			if err := checkTourScaffoldInputs(root, r.Locale, *reviewID, *reviewer, *date); err != nil {
				return err
			}
		} else if *apply || *reviewer != "" || *date != "" {
			return fmt.Errorf("bundle-only preparation does not authorize scaffold")
		}

		if err := stageNewOutput(*output); err != nil {
			return err
		}
		r.Facts["task"] = *task
		isPageSEO := strings.HasPrefix(*task, "page-seo-")
		seo := strings.HasPrefix(*task, "course-") || isPageSEO
		revise := *task == "course-revise" || *task == "page-seo-revise"
		if (*reviewID != "" && *task != "surface-replacement" && !scaffold) || (!isPageSEO && (*body != "" || *base != "")) || (!revise && len(pages) > 0) || (!revise && *task != "structured-revision" && *finding != "") || (*task != "integrated-surface" && (len(closures) > 0 || *full || *tourReview != "")) {
			return fmt.Errorf("flags outside selected task scope")
		}
		if isPageSEO {
			if r.Package == "tour-v1" || *body == "" || (*task == "page-seo-localization") == (*base != "") {
				return fmt.Errorf("Page SEO requires explicit package/closure and base only for maintenance")
			}
			if !strings.HasPrefix(*output, "tmp/") || filepath.ToSlash(filepath.Clean(*output)) != *output {
				return fmt.Errorf("Page SEO bundle requires repository-relative tmp/ output")
			}
			ref, err := sitecontent.ReferenceFile(root, *body)
			if err != nil {
				return err
			}
			c, err = sitecontent.LoadPageSEOCatalog(root, r.Package, r.Locale, *base, &ref)
			if err != nil {
				return err
			}
		} else if r.explicitPackage != "" {
			return fmt.Errorf("non-Page-SEO bundle uses the complete locale scope")
		}
		// The other tasks have their own corpus/source, exact finding or
		// closure readers. Tour tasks alone need the native Catalog.
		if c == nil && (seo || *task == "surface-replacement" || *task == "tour-surface") {
			var err error
			c, err = loadNativeCommandCatalog(root)
			if err != nil {
				return err
			}
		}
		if seo {
			switch *task {
			case "course-refresh", "course-revise", "page-seo-refresh", "page-seo-revise":
				mode := "refresh"
				if revise {
					mode = "revise"
				}
				return stageCourseBundle(root, c, r, i18n.CourseMaintenanceGenerationBundleOptions{Locale: r.Locale, TaskKind: mode, PageIDs: pages, FindingPath: *finding}, *output)
			case "course-localization", "page-seo-localization":
				b, m, err := i18n.ExportCourseLocalizationGenerationBundle(root, r.Locale, c)
				if err != nil {
					return err
				}
				if _, err := i18n.VerifyCurrentCourseLocalizationGenerationBundle(root, r.Locale, c, b); err != nil {
					return err
				}
				if !isPageSEO {
					path := filepath.Join(root, "locales", r.Locale, "course-metadata.json")
					prior, err := courseOutputIdentity(path)
					if err != nil {
						return err
					}
					if *prior != "" {
						if err := stageCourseV1Base(root, c, r, *prior); err != nil {
							return err
						}
					}
				}
				r.Facts["page_count"] = m.PageCount
				r.Facts["context_sha256"] = m.Context.SHA256
				r.done("seo_bundle_current", false)
				if err := r.publish("seo_bundle", *output, b); err != nil {
					return err
				}
				r.Result = "PASS"
				r.Stop = "language_generation"
				return nil
			}
		}
		var b []byte
		var surfaceManifest i18n.LocaleSurfaceReviewReviewerBundleManifest
		var err error
		stop := "independent_reviewer"
		switch *task {
		case "structured-initial", "structured-revision":
			var m *sitecontent.StructuredBundle
			if *task == "structured-revision" {
				f, e := sitecontent.ReferenceFile(root, *finding)
				if e != nil {
					return e
				}
				b, m, err = sitecontent.ExportStructuredAssetsRevision(root, r.Locale, f)
			} else {
				b, m, err = sitecontent.ExportStructuredAssets(root, r.Locale)
			}
			if errors.Is(err, sitecontent.ErrNoStructuredGenerationRequired) {
				r.done("structured_selection", false)
				r.Result = "NO_WORK"
				r.Stop = "structured_assets_current"
				return nil
			}
			if err != nil {
				return err
			}
			// The fresh Structured exporter already checks the canonical ZIP
			// and rechecks its complete readonly observation before return.
			// Import independently verifies the existing transport later.
			r.Facts["input_identity_sha256"] = m.Identity
			r.Facts["expected_outputs"] = m.Plan.Expected
			stop = "language_generation"
		case "glossary-generation", "surface-replacement":
			if *task == "glossary-generation" {
				if err := sitecontent.CheckUnifiedCorpus(root); err != nil {
					return err
				}
			}
			mode := i18n.LocaleGenerationTaskGlossary
			if *task == "surface-replacement" {
				mode = i18n.LocaleGenerationTaskSurfaceReplacement
				c = stageNativeTourSurfaceCatalog(c)
			}
			var m i18n.LocaleGenerationBundleManifest
			b, m, err = i18n.ExportLocaleGenerationBundle(root, c, i18n.LocaleGenerationBundleOptions{Locale: r.Locale, TaskKind: mode, ReviewID: *reviewID})
			if err != nil {
				return err
			}
			if _, err := i18n.VerifyCurrentLocaleGenerationBundle(root, c, b); err != nil {
				return err
			}
			r.Facts["input_identity_sha256"] = m.InputIdentitySHA256
			stop = "language_generation"
		case "glossary-review":
			if err := sitecontent.CheckUnifiedCorpus(root); err != nil {
				return err
			}
			var m i18n.GlossaryReviewerBundleManifest
			b, m, err = i18n.ExportGlossaryReviewerBundle(root, r.Locale, c)
			if err != nil {
				return err
			}
			if _, err := i18n.VerifyCurrentGlossaryReviewerBundle(root, r.Locale, c, b); err != nil {
				return err
			}
			r.Facts["manifest"] = m
		case "tour-surface":
			c = stageNativeTourSurfaceCatalog(c)
			var m i18n.LocaleSurfaceReviewReviewerBundleManifest
			b, m, err = i18n.ExportLocaleSurfaceReviewReviewerBundle(root, r.Locale, c)
			if err != nil {
				return err
			}
			// Same exact-byte currentness predicate as evidence-scaffold.
			current, _, err := i18n.ExportLocaleSurfaceReviewReviewerBundle(root, r.Locale, c)
			if err != nil || !bytes.Equal(current, b) {
				return fmt.Errorf("Surface Bundle stale: %v", err)
			}
			surfaceManifest = m
			r.Facts["coverage"] = m.Coverage
			r.Facts["package_sha256"] = m.ReviewPackage.SHA256
		case "integrated-surface":
			if len(closures) == 0 || !*full && *tourReview != "" {
				return fmt.Errorf("prospective closures required; Tour Stage A ID belongs to full rereview")
			}
			refs, err := siteContentReferencesInOrder(root, closures)
			if err != nil {
				return err
			}
			o := sitecontent.IntegratedSurfaceReviewerOptions{Locale: r.Locale, Closures: refs, FullRereview: *full, TourReviewID: *tourReview}
			var m *sitecontent.IntegratedSurfaceReviewerBundle
			b, m, err = sitecontent.ExportCurrentIntegratedSurfaceReviewerBundle(root, o)
			if err != nil {
				return err
			}
			r.Facts["scope_identity_sha256"] = m.ScopeIdentity
			r.Facts["review_required_count"] = m.ReviewRequiredCount
			r.Facts["carried_count"] = m.CarriedCount
		default:
			return fmt.Errorf("unknown bundle preparation task")
		}
		r.done("bundle_current", false)
		if err := r.publish("bundle", *output, b); err != nil {
			return err
		}
		if scaffold {
			r.begin("surface_evidence_scaffold", false)
			p, err := saveLocaleSurfaceReviewScaffold(root, r.Locale, *reviewID, *reviewer, *date, "", b, surfaceManifest)
			if err != nil {
				return err
			}
			r.done("surface_evidence_scaffold", true)
			if err := r.artifact(root, p); err != nil {
				return err
			}
		}
		r.Result = "PASS"
		r.Stop = stop
		return nil
	}
}

// A fresh v2 localization can replace a real v1 asset only on the explicit
// SHA-bound route. The ZIP is language input, not authority to overwrite it.
func stageCourseV1Base(root string, c *i18n.Catalog, r *lifecycleStageResult, sha string) error {
	ref, err := i18n.CourseAssemblyBase(root, r.Locale, c, 2, sha, false)
	if err != nil {
		return err
	}
	if ref == nil {
		return fmt.Errorf("native localization requires an absent output or an existing v1 asset; use refresh or revise for v2")
	}
	r.Facts["base_sha256"] = ref.SHA256
	r.Facts["base_schema_version"] = 1
	return nil
}

func stageSEOLand(root string, c *i18n.Catalog, r *lifecycleStageResult, fs *flag.FlagSet, apply *bool) func() error {
	task := fs.String("task", "", "localization, refresh, revise")
	bundle := fs.String("bundle", "", "original SEO Generation ZIP")
	sha := fs.String("bundle-sha256", "", "exact original ZIP SHA")
	input := fs.String("descriptions", "", "strict actual generated descriptions JSON")
	provider := fs.String("provider", "", "actual provider")
	model := fs.String("model", "", "actual model")
	at := fs.String("generated-at", "", "actual generation timestamp")
	version := fs.Int("schema-version", 0, "explicit SEO schema version")
	body := fs.String("closure", "", "registered Page SEO body Closure")
	base := fs.String("base", "", "registered Page SEO prior metadata")
	var baseSHA string
	fs.Func("base-sha256", "exact v1 file SHA for approved full native v2 localization", func(value string) error {
		if value == "" || baseSHA != "" {
			return fmt.Errorf("--base-sha256 requires one nonempty SHA")
		}
		baseSHA = value
		return nil
	})
	output := fs.String("output", "", "new repository-relative tmp/ Page SEO result")
	closure := fs.Bool("page-seo-closure", false, "explicitly finalize the selected Page SEO body Closure")
	return func() error {
		if err := requireStageApply(*apply); err != nil {
			return err
		}
		if *task != "localization" && *task != "refresh" && *task != "revise" || *provider == "" || *model == "" || *at == "" || (*version != 1 && *version != 2) {
			return fmt.Errorf("exact SEO task, schema version and provenance required")
		}
		native := r.Package == "tour-v1"
		if baseSHA != "" && (!native || *task != "localization" || *version != 2) {
			return fmt.Errorf("--base-sha256 is only for native v1 to v2 localization")
		}
		var ref sitecontent.Reference
		var err error
		var path string
		if native {
			if *body != "" || *base != "" || *output != "" || *closure {
				return fmt.Errorf("native SEO output is the canonical locale metadata")
			}
			if c == nil {
				c, err = loadNativeCommandCatalog(root)
				if err != nil {
					return err
				}
			}
			path = filepath.Join("locales", r.Locale, "course-metadata.json")
			if baseSHA != "" {
				if err := stageCourseV1Base(root, c, r, baseSHA); err != nil {
					return err
				}
			} else if *task == "localization" {
				if err := stageNewOutput(filepath.Join(root, path)); err != nil {
					return err
				}
			}
		} else {
			if *body == "" || *version != 2 || (*task == "localization") == (*base != "") || !strings.HasPrefix(*output, "tmp/") || filepath.ToSlash(filepath.Clean(*output)) != *output {
				return fmt.Errorf("registered Page SEO requires schema 2, body Closure, new tmp/ output and base for maintenance")
			}
			if err := stageNewOutput(filepath.Join(root, *output)); err != nil {
				return err
			}
			ref, err = sitecontent.ReferenceFile(root, *body)
			if err != nil {
				return err
			}
			c, err = sitecontent.LoadPageSEOCatalog(root, r.Package, r.Locale, *base, &ref)
			if err != nil {
				return err
			}
			path = *output
		}
		b, err := stageInput(*bundle, *sha)
		if err != nil {
			return err
		}
		d, err := readRegularBundleFile(*input)
		if err != nil {
			return err
		}
		var ids []string
		priorSHA := baseSHA
		if *task == "localization" {
			if *version != 2 {
				return fmt.Errorf("localization Bundle uses schema 2")
			}
			m, err := i18n.VerifyCurrentCourseLocalizationGenerationBundle(root, r.Locale, c, b)
			if err != nil {
				return err
			}
			if m.Locale != r.Locale {
				return fmt.Errorf("SEO Bundle locale mismatch")
			}
		} else {
			m, err := i18n.VerifyCurrentCourseMaintenanceGenerationBundle(root, c, b)
			if err != nil {
				return err
			}
			if m.Locale != r.Locale || m.TaskKind != *task {
				return fmt.Errorf("SEO Bundle locale/task mismatch")
			}
			for _, file := range m.Files {
				if file.BundlePath == "formal/course-metadata.json" {
					priorSHA = file.SHA256
				}
			}
			if priorSHA == "" {
				return fmt.Errorf("verified SEO Bundle is missing its base")
			}
			ids = m.SelectedPageIDs
			if err := i18n.CheckCourseDescriptionScope(d, ids); err != nil {
				return err
			}
		}
		r.done("seo_bundle_current", false)
		r.Facts["task"] = *task
		r.Facts["schema_version"] = *version
		r.Facts["total_page_count"] = len(c.Pages)
		r.Facts["selected_page_ids"] = ids
		r.Facts["provider"] = *provider
		r.Facts["model"] = *model
		r.Facts["generated_at"] = *at
		var data []byte
		r.begin("seo_validation", false)
		switch *task {
		case "localization":
			data, err = i18n.AssembleCourseMetadata(root, c, i18n.CourseMetadataAssemblyOptions{Locale: r.Locale, SchemaVersion: *version, Provider: *provider, Model: *model, GeneratedAt: *at, Descriptions: d})
		case "refresh":
			o := i18n.CourseMetadataRefreshOptions{Locale: r.Locale, SchemaVersion: *version, Provider: *provider, Model: *model, GeneratedAt: *at, Descriptions: d}
			if native {
				sitecontent.AttachIntegratedSurfaceAuthority(c)
				if _, err := sitecontent.AttachSourceSuccessorHistory(root, c); err != nil {
					return err
				}
				o.ExpectedBaseSHA256 = priorSHA
				var transition *i18n.CourseSEOTransition
				r.begin("native_refresh_transaction", true)
				transition, ids, err = i18n.ApplyCourseMetadataRefresh(root, c, o)
				var preflight *i18n.CourseRefreshInputError
				if errors.As(err, &preflight) || (err == nil && transition == nil) {
					r.Mutation = "none"
					r.FailedStep = "seo_validation"
				}
				if err == nil {
					if transition == nil {
						return fmt.Errorf("SEO refresh did not publish the requested exact transition")
					}
					r.Facts["transition_identity_sha256"] = transition.Identity
					r.Facts["old_metadata"] = transition.Old
					r.Facts["new_metadata"] = transition.New
					r.Facts["current_finalization"] = transition.CurrentFinalization
					r.done("native_refresh_transaction", true)
					for _, name := range []string{transition.Old.Path, transition.New.Path, i18n.CourseSEOTransitionPath(transition)} {
						if err := r.artifact(root, name); err != nil {
							return err
						}
					}

				}
			} else {
				data, ids, err = i18n.RefreshCourseMetadata(root, c, o)
			}
		case "revise":
			data, ids, err = i18n.ReviseCourseMetadata(root, c, i18n.CourseMetadataRevisionOptions{Locale: r.Locale, SchemaVersion: *version, Provider: *provider, Model: *model, GeneratedAt: *at, Descriptions: d})
		}
		if err != nil {
			return err
		}
		if data != nil {
			if baseSHA != "" {
				r.begin("archive_course_v1", true)
				archive, err := i18n.CourseAssemblyBase(root, r.Locale, c, *version, baseSHA, true)
				if err != nil {
					return err
				}
				if archive == nil {
					return fmt.Errorf("v1 archive required before replacement")
				}
				r.done("archive_course_v1", true)
				if err := r.artifact(root, archive.Path); err != nil {
					return err
				}
			}
			r.begin("seo_install", true)
			if native {
				err = writeCourseMetadataCAS(filepath.Join(root, path), data, &priorSHA)
			} else {
				err = sitecontent.SaveArtifact(root, path, data)
			}
			if err != nil {
				return err
			}
		}
		r.done("seo_install", true)
		if *task == "localization" {
			for _, page := range c.Pages {
				ids = append(ids, page.ID)
			}
		}
		r.Facts["selected_page_count"] = len(ids)
		r.Facts["unchanged_page_count"] = len(c.Pages) - len(ids)
		r.Facts["selected_page_ids"] = ids
		if err := r.artifact(root, path); err != nil {
			return err
		}
		if *closure {
			r.begin("page_seo_closure", true)
			p, err := sitecontent.FinalizePageSEOClosure(root, r.Locale, r.Package, ref, data)
			if err != nil {
				return err
			}
			r.done("page_seo_closure", true)
			asset := sitecontent.PageSEOReleaseInput(r.Package, r.Locale, data)
			if err := r.artifact(root, asset.Path); err != nil {
				return err
			}
			r.Facts["page_seo_asset"] = asset
			if err := r.artifact(root, p); err != nil {
				return err
			}
		}
		r.Result = "PASS"
		r.Stop = "seo_ready_for_surface"
		return nil
	}
}

func stageStructuredLand(root string, r *lifecycleStageResult, fs *flag.FlagSet, apply *bool) func() error {
	bundle := fs.String("bundle", "", "original structured Generation ZIP")
	sha := fs.String("bundle-sha256", "", "exact original ZIP SHA")
	input := fs.String("input", "", "strict actual structured Generation result")
	provider := fs.String("provider", "", "actual provider")
	model := fs.String("model", "", "actual model")
	session := fs.String("session", "", "actual generation session")
	at := fs.String("generated-at", "", "actual generation timestamp")
	return func() error {
		if err := requireStageApply(*apply); err != nil {
			return err
		}
		if r.Package != "tour-v1" || *provider == "" || *model == "" || *session == "" || *at == "" {
			return fmt.Errorf("structured generation requires locale-wide scope and full provenance")
		}
		b, err := stageInput(*bundle, *sha)
		if err != nil {
			return err
		}
		o, err := readRegularBundleFile(*input)
		if err != nil {
			return err
		}
		// Read only the frozen header for scope. Import owns CURRENT and all
		// output validation; avoid a separate full structured current-check.
		files, err := i18n.ReadTransportBundle(b, 8192, 128<<20)
		if err != nil {
			return err
		}
		var m sitecontent.StructuredBundle
		if err = contentidentity.StrictJSON(files["manifest.json"], &m); err != nil {
			return err
		}
		if m.Plan.Locale != r.Locale {
			return fmt.Errorf("structured Bundle locale mismatch")
		}
		generationDir := filepath.Join(root, "data/locale-language", r.Locale, "structured-generation")
		entries, err := os.ReadDir(generationDir)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		archive := filepath.Join(root, "data/locale-language", r.Locale, "structured-bundles", *sha+".zip")
		_, archiveErr := os.Lstat(archive)
		if archiveErr != nil && !os.IsNotExist(archiveErr) {
			return archiveErr
		}
		r.begin("structured_import", true)
		g, p, err := sitecontent.ImportStructuredAssets(root, b, o, sitecontent.Provenance{Provider: *provider, Model: *model, Session: *session, GeneratedAt: *at})
		if err != nil {
			return err
		}
		existing := false
		for _, entry := range entries {
			if entry.Name() == filepath.Base(p) {
				existing = true
				break
			}
		}
		created := !existing || os.IsNotExist(archiveErr)
		if !created {
			r.Mutation = "none"
		}
		r.done("structured_import", created)
		r.Facts["generation_identity_sha256"] = g.Identity
		r.Facts["output_count"] = len(g.Plan.Expected)
		r.Facts["generation"] = g.Provenance
		if err := r.artifact(root, g.Bundle.Path); err != nil {
			return err
		}
		if err := r.artifact(root, p); err != nil {
			return err
		}
		r.Result = "PASS"
		r.Stop = "structured_generation_ready"
		return nil
	}
}

// Native Surface transport and A authority bind the same Catalog projection
// as the standalone surface-review commands. Registered package discovery
// supplies reader capabilities, and is outside that native serialized scope.
func stageNativeTourSurfaceCatalog(c *i18n.Catalog) *i18n.Catalog {
	native := *c
	native.TranslationPackages = nil
	native.Adapted = nil
	native.TranslationScope = nil
	return &native
}

func stageTourSurfaceRecord(root string, c *i18n.Catalog, r *lifecycleStageResult, fs *flag.FlagSet, apply *bool) func() error {
	id := fs.String("review-id", "", "actual independent review ID")
	reviewer := fs.String("reviewer", "", "actual independent reviewer")
	sha := fs.String("evidence-sha256", "", "exact completed Markdown SHA")
	draft := fs.String("evidence-draft", "", "original Reviewer Markdown if no scaffold exists")
	bundle := fs.String("reviewer-bundle", "", "original Reviewer ZIP")
	bundleSHA := fs.String("bundle-sha256", "", "exact original ZIP SHA")
	return func() error {
		if err := requireStageApply(*apply); err != nil {
			return err
		}
		if r.Package != "tour-v1" || !i18n.ValidReviewID(*id) || strings.TrimSpace(*reviewer) == "" {
			return fmt.Errorf("native Tour Stage A and independent Reviewer identity required")
		}
		if err := i18n.CheckUnifiedLanguageRole(root, r.Locale, *reviewer, "reviewer"); err != nil {
			return err
		}
		c = stageNativeTourSurfaceCatalog(c)
		gate, err := i18n.LocaleSurfaceReviewAGatePath(root, r.Locale, *id)
		if err != nil {
			return err
		}
		if _, err := os.Lstat(gate); !os.IsNotExist(err) {
			return fmt.Errorf("Tour Stage A receipt must be new")
		}
		path := filepath.ToSlash(filepath.Join("data/locale-surface-reviews", r.Locale, *id+".md"))
		b, err := stageInput(*bundle, *bundleSHA)
		if err != nil {
			return err
		}
		current, _, err := i18n.ExportLocaleSurfaceReviewReviewerBundle(root, r.Locale, c)
		if err != nil || !bytes.Equal(current, b) {
			return fmt.Errorf("Surface Reviewer Bundle stale: %v", err)
		}
		r.done("surface_bundle_current", false)
		if err := stageReviewerEvidence(root, r, path, *draft, *sha); err != nil {
			return err
		}
		r.begin("surface_record_a", true)
		g, p, err := i18n.RecordLocaleSurfaceReviewA(root, r.Locale, *id, *reviewer, c)
		if err != nil {
			return err
		}
		r.done("surface_record_a", true)
		r.Facts["review_id"] = g.ReviewID
		r.Facts["reviewer"] = g.Reviewer
		if err := r.artifact(root, p); err != nil {
			return err
		}
		r.Result = "PASS"
		r.Stop = "tour_surface_a_ready"
		return nil
	}
}

// Inspect only exact Snapshot directories to distinguish new publication from
// the existing immutable writer's idempotent case.
func stageAuthorizationInventory(root, locale, snapshot string) (map[string]bool, error) {
	base := filepath.Join(root, "data/translation-authorizations", locale)
	scopes, err := os.ReadDir(base)
	paths := map[string]bool{}
	if os.IsNotExist(err) {
		return paths, nil
	}
	if err != nil {
		return nil, err
	}
	for _, scope := range scopes {
		if !scope.IsDir() {
			return nil, fmt.Errorf("unsafe authorization scope member")
		}
		dir := filepath.Join(base, scope.Name(), snapshot)
		entries, err := os.ReadDir(dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if !entry.Type().IsRegular() {
				return nil, fmt.Errorf("unsafe authorization member")
			}
			paths[filepath.Join(dir, entry.Name())] = true
		}
	}
	return paths, nil
}

// Land the exact Reviewer bytes once. The subsequent domain record owns its
// currentness and independent-role checks.
func stageReviewerEvidence(root string, r *lifecycleStageResult, relative, draft, expectedSHA string) error {
	if filepath.Ext(relative) != ".md" || !filepath.IsLocal(relative) || filepath.ToSlash(filepath.Clean(relative)) != relative {
		return fmt.Errorf("repository-relative Markdown evidence required")
	}
	path := filepath.Join(root, filepath.FromSlash(relative))
	input := path
	if draft != "" {
		input = draft
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			return fmt.Errorf("new Reviewer evidence target must be absent: %s", relative)
		}
	} else {
		ref, err := sitecontent.ReferenceFile(root, relative)
		if err != nil || ref.SHA256 != expectedSHA {
			return fmt.Errorf("Reviewer evidence identity mismatch: %v", err)
		}
	}
	raw, err := stageInput(input, expectedSHA)
	if err != nil {
		return err
	}
	if r.Stage == "tour-surface-record-a" {
		err = validateTourReviewEvidence(root, r.Locale, input, raw)
	} else {
		err = i18n.ValidateReviewerMarkdown(input, raw)
	}
	if err != nil {
		return err
	}
	if draft != "" {
		r.begin("review_evidence", false)
		if err := sitecontent.SaveArtifact(root, relative, raw); err != nil {
			return err
		}
	}
	r.done("review_evidence", draft != "")
	if err := r.artifact(root, relative); err != nil {
		return err
	}
	if r.Artifacts[len(r.Artifacts)-1].SHA256 != expectedSHA {
		return fmt.Errorf("Reviewer evidence changed before recording")
	}
	return nil
}

func stageGlossaryRecord(root string, r *lifecycleStageResult, fs *flag.FlagSet, apply *bool) func() error {
	bundle := fs.String("reviewer-bundle", "", "original unified Reviewer ZIP")
	sha := fs.String("bundle-sha256", "", "exact original ZIP SHA")
	id := fs.String("review-id", "", "independent review ID")
	reviewer := fs.String("reviewer", "", "actual independent Reviewer")
	generation := fs.String("generation-session", "", "actual Generation session")
	decision := fs.String("decision", "", "passed or failed")
	var findings repeatedStrings
	fs.Var(&findings, "finding", "exact independent finding (repeatable)")
	return func() error {
		if r.Package != "tour-v1" || !i18n.ValidReviewID(*id) || *reviewer == "" || *generation == "" || *reviewer == *generation || (*decision != "passed" && *decision != "failed") || (*decision == "passed") != (len(findings) == 0) {
			return fmt.Errorf("locale-wide independent Glossary Review identity and exact decision required")
		}
		p := i18n.UnifiedGlossaryReviewPath(r.Locale, *id)
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(p))); !os.IsNotExist(err) {
			return fmt.Errorf("Glossary Review destination must be new")
		}
		b, err := stageInput(*bundle, *sha)
		if err != nil {
			return err
		}
		// The current-check verifies the complete inventory and original ZIP
		// before any write. The domain writer rechecks on publication.
		mCurrent, err := i18n.CheckUnifiedGlossaryBundle(root, b)
		if err != nil {
			return err
		}
		if mCurrent.Locale != r.Locale || mCurrent.Role != "reviewer" {
			return fmt.Errorf("Glossary Reviewer Bundle scope mismatch")
		}
		if err := i18n.CheckNewUnifiedGlossaryDecision(root, r.Locale, *reviewer, *generation, *decision, findings); err != nil {
			return err
		}
		r.Facts["reviewer_bundle_current"] = true
		r.Facts["input_identity_sha256"] = mCurrent.Identity
		r.Facts["glossary_sha256"] = mCurrent.GlossarySHA
		r.Facts["corpus_identity_sha256"] = mCurrent.CorpusSHA
		if !*apply {
			r.begin("glossary_apply_authorization", false)
			return requireStageApply(*apply)
		}
		r.begin("glossary_record", true)
		review, path, err := i18n.RecordUnifiedGlossaryReview(root, b, *id, *reviewer, *generation, *decision, findings)
		if err != nil {
			return err
		}
		r.done("glossary_record", true)
		r.Facts["review"] = review
		if err := r.artifact(root, path); err != nil {
			return err
		}
		r.Stop = "glossary_revision_required"
		if review.Decision == "passed" {
			r.begin("glossary_current", false)
			ref, err := i18n.RequireUnifiedGlossaryReview(root, r.Locale)
			if err != nil || ref.Path != path {
				return fmt.Errorf("new Glossary Review is not the exact current authority: %v", err)
			}
			r.done("glossary_current", false)
			r.Stop = "glossary_ready"
		}
		r.Result = "PASS"
		return nil
	}
}

func stageIntegratedSurfaceRecord(root string, r *lifecycleStageResult, fs *flag.FlagSet, apply *bool) func() error {
	bundle := singleReviewValue(fs, "reviewer-bundle", "original Integrated Surface Reviewer ZIP")
	sha := singleReviewValue(fs, "bundle-sha256", "exact original ZIP SHA")
	input := singleReviewValue(fs, "input", "actual independent Reviewer result JSON")
	inputSHA := singleReviewValue(fs, "input-sha256", "exact result JSON SHA")
	draft := singleReviewValue(fs, "evidence-draft", "original Reviewer Markdown if not yet saved")
	return func() error {
		if err := requireStageApply(*apply); err != nil {
			return err
		}
		if r.Package != "tour-v1" {
			return fmt.Errorf("Integrated Surface requires locale-wide scope")
		}
		data, err := stageInput(*input, *inputSHA)
		if err != nil {
			return err
		}
		var review sitecontent.IntegratedSurfaceReceipt
		if err := contentidentity.StrictJSON(data, &review); err != nil {
			return err
		}
		if review.Scope.Locale != r.Locale || !i18n.ValidReviewID(review.ReviewID) || review.Identity != "" || review.Schema != sitecontent.IntegratedSurfaceSchema {
			return fmt.Errorf("Integrated Surface result scope mismatch")
		}
		if err := sitecontent.ValidateIntegratedSurfaceEvidencePath(review.Evidence.Path); err != nil {
			return err
		}
		p := filepath.Join(root, "data/locale-language", r.Locale, "surface", review.ReviewID+".json")
		if _, err := os.Lstat(p); !os.IsNotExist(err) {
			return fmt.Errorf("Integrated Surface receipt must be new")
		}
		b, err := stageInput(*bundle, *sha)
		if err != nil {
			return err
		}
		// The shared recorder verifies the complete current bundle and
		// exact judgment before allowing evidence to land. Read the ZIP once.
		r.begin("integrated_surface_record", false)
		recorded, path, err := sitecontent.RecordIntegratedSurfaceWithReviewerBundle(root, data, b, func(evidence sitecontent.Reference) error {
			if err := stageReviewerEvidence(root, r, evidence.Path, *draft, evidence.SHA256); err != nil {
				return err
			}
			r.begin("integrated_surface_record", false)
			return nil
		})
		if err != nil {
			return err
		}
		r.done("integrated_bundle_current", false)
		r.done("integrated_surface_record", true)
		r.Facts["review_id"] = recorded.ReviewID
		r.Facts["reviewer"] = recorded.Reviewer
		r.Facts["decision"] = recorded.Decision
		r.Facts["scope_identity_sha256"] = recorded.Scope.Identity
		r.Facts["exact_findings"] = recorded.ExactFindings
		r.Facts["findings"] = recorded.Findings
		if err := r.artifact(root, path); err != nil {
			return err
		}
		r.Stop = "surface_revision_required"
		if recorded.Decision == "passed" {
			r.Stop = "integrated_surface_ready"
		}
		r.Result = "PASS"
		return nil
	}
}
