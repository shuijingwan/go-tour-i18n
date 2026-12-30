package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/site"
	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "tour-i18n:", err)
		os.Exit(1)
	}
}

type repeatedStrings []string

func (values *repeatedStrings) String() string { return strings.Join(*values, ",") }

func (values *repeatedStrings) Set(value string) error {
	*values = append(*values, value)
	return nil
}

func parseTranslationContentPackageArgs(args []string) (string, []string, error) {
	if len(args) >= 2 && args[0] == "generation-bundle" && args[1] == "historical-construction-bytes" {
		return "", args, nil
	}
	if len(args) >= 2 && args[0] == "retranslation" && args[1] == "transport-recovery" {
		return "", args, nil
	}
	if len(args) >= 2 && args[0] == "generation-bundle" && (args[1] == "legacy-provenance" || args[1] == "reattest-consumed-fresh-surface") {
		return "", args, nil // This authority owns and requires its explicit selector.
	}
	// This authority entry point owns a required package flag and scopes a copy
	// before both inspection and record. Do not consume its explicit selection.
	if len(args) >= 2 && args[0] == "quality-check" && (args[1] == "snapshot" || args[1] == "current-validation-reopen" || args[1] == "representation-bridge") {
		return "", args, nil
	}
	contentPackage := ""
	for i := 0; i < len(args); i++ {
		if args[i] == "--content-package" {
			if contentPackage != "" || i+1 >= len(args) || args[i+1] == "" {
				return "", nil, fmt.Errorf("invalid --content-package")
			}
			contentPackage = args[i+1]
			args = append(append([]string{}, args[:i]...), args[i+2:]...)
			i--
		}
	}
	if contentPackage != "" && len(args) >= 2 && args[0] == "quality-check" && args[1] == "snapshot" {
		// Even a legacy prefix spelling must reach Snapshot's own parser/options,
		// never become an invisible catalog selection in the generic dispatcher.
		owned := append([]string{}, args[:2]...)
		owned = append(owned, "--content-package", contentPackage)
		return "", append(owned, args[2:]...), nil
	}
	if contentPackage != "" && (len(args) < 2 || (args[0] != "retranslation" && args[0] != "generation-bundle" && args[0] != "quality-check" && args[0] != "stage")) {
		return "", nil, fmt.Errorf("--content-package only supports the shared TranslationUnit lifecycle")
	}
	if contentPackage == "" && len(args) >= 2 && args[0] == "quality-check" && args[1] == "surface-withdrawal" {
		return "", nil, fmt.Errorf("surface-withdrawal requires explicit --content-package")
	}
	return contentPackage, args, nil
}

func run(args []string) (retErr error) {
	stageDispatched := false
	if len(args) > 0 && args[0] == "stage" {
		stage := ""
		if len(args) > 1 {
			stage = args[1]
		}
		defer func() {
			if retErr != nil && !stageDispatched {
				_ = json.NewEncoder(os.Stdout).Encode(lifecycleStageResult{Stage: stage, Result: "FAILED", Stop: "input_or_gate_failure", Mutation: "none", FailedStep: "catalog_or_arguments", Error: retErr.Error(), Completed: []string{}, Artifacts: []stageArtifact{}, Facts: map[string]any{}})
			}
		}()
	}
	finishMemoization := contentidentity.BeginMemoization()
	defer finishMemoization()
	originalArgs := append([]string(nil), args...)
	contentPackage, args, err := parseTranslationContentPackageArgs(args)
	if err != nil {
		return err
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	if err := loadProjectEnv(root); err != nil {
		return err
	}
	if len(args) == 0 {
		return fmt.Errorf("usage: tour-i18n <assets|catalog|git-checkpoint|upstream|content-scope|site-content|page|locale|status|candidate|translate|glossary-review|glossary-compatibility|review-evidence|generation-bundle|retranslation|quality-check|stage|course-metadata|page-seo|surface-review|first-production|indexnow|policy|build|preview|preview-browser-plan|publish|publish-batch|release-contract> <command or flags>")
	}
	if len(args) >= 2 && args[0] == "locale" && args[1] == "language-policy-adopt" {
		return localeLanguagePolicyAdoptionCommand(root, args[2:], os.Stdout)
	}
	if args[0] == "git-checkpoint" {
		return gitCheckpointCommand(root, args[1:], os.Stdout)
	}
	if args[0] == "content-scope" {
		return contentScopeCommand(root, args[1:])
	}
	if args[0] == "code-comments" {
		return codeCommentsCommand(root, args[1:])
	}
	if args[0] == "release-contract" {
		return releaseContractCommand(root, args[1:])
	}
	if args[0] == "preview-browser-plan" {
		return previewBrowserPlanCommand(root, args[1:])
	}
	if args[0] == "site-content" {
		return siteContentCommand(root, args[1:])
	}
	if args[0] == "page-seo" {
		return pageSEOCommand(root, args[1:])
	}
	if args[0] == "glossary-compatibility" {
		return glossaryCompatibilityCommand(root, args[1:])
	}
	if args[0] == "assets" {
		if len(args) < 2 {
			return fmt.Errorf("usage: tour-i18n assets <export --output|validate --input> <directory>")
		}
		switch args[1] {
		case "export":
			return exportAssets(root, args[2:])
		case "validate":
			return validateAssets(root, args[2:])
		default:
			return fmt.Errorf("usage: tour-i18n assets <export --output|validate --input> <directory>")
		}
	}
	if args[0] == "indexnow" {
		if len(args) < 2 || args[1] != "bootstrap" {
			return fmt.Errorf("usage: tour-i18n indexnow bootstrap --locale <locale> --release-dir <current-bundle> --key-file <path>")
		}
		return indexNowBootstrapCommand(root, args[2:])
	}
	if args[0] == "policy" {
		if len(args) < 2 || args[1] != "publication" {
			return fmt.Errorf("usage: tour-i18n policy publication --locale <locale>")
		}
		return publicationPolicyCommand(args[2:])
	}
	if args[0] == "review-evidence" {
		return reviewEvidenceCommand(args[1:])
	}
	// Locale-wide and self-contained stages own their source/receipt readers.
	// Only operations that actually use a TU Catalog construct one.
	if len(args) >= 2 {
		switch args[0] + " " + args[1] {
		case "stage glossary-land", "stage native-prepare", "stage native-land", "stage glossary-record", "stage bundle-prepare", "stage seo-land", "stage structured-land", "stage integrated-surface-record":
			stageDispatched = true
			return lifecycleStageCommand(root, nil, args[1], contentPackage, args[2:], os.Stdout)
		case "stage tour-surface-record-a":
			// Record consumes the same complete native Tour scope as its
			// Reviewer Bundle, independently of registered Site packages.
			catalog, err := loadNativeCommandCatalog(root)
			if err != nil {
				return err
			}
			stageDispatched = true
			return lifecycleStageCommand(root, catalog, args[1], contentPackage, args[2:], os.Stdout)
		case "glossary-review record":
			return recordGlossaryReviewCommand(root, args[2:])
		case "glossary-review check":
			return checkGlossaryReviewCommand(root, args[2:])
		case "glossary-review reviewer-bundle":
			return exportGlossaryReviewerBundleCommand(root, nil, args[2:])
		case "glossary-review reviewer-bundle-check":
			return checkGlossaryReviewerBundleCommand(root, nil, args[2:])
		case "generation-bundle locale-export":
			if contentPackage != "" {
				return fmt.Errorf("locale Generation Bundle forbids a content package selector")
			}
			return exportLocaleGenerationBundleCommand(root, nil, args[2:])
		case "generation-bundle locale-check":
			if contentPackage != "" {
				return fmt.Errorf("locale Generation Bundle forbids a content package selector")
			}
			return checkLocaleGenerationBundleCommand(root, nil, args[2:])
		}
	}
	var publish *publishOptions
	if args[0] == "publish" {
		options, err := parsePublishOptions(args[1:])
		if err != nil {
			return err
		}
		publish = &options
	}
	batchPublish := args[0] == "publish-batch"
	current, err := i18n.BuildSourceCatalog(root)
	if err != nil {
		return historicalConstructionHydrationError(root, args, err)
	}
	catalog, err := i18n.ReadCatalog(root)
	if err != nil {
		return historicalConstructionHydrationError(root, args, err)
	}
	// catalog write intentionally reconciles compatible source changes below;
	// every other command requires the committed source lock to match first.
	if len(args) < 2 || args[0] != "catalog" || args[1] != "write" {
		if err := i18n.HydrateCatalogSources(catalog, current); err != nil {
			return historicalConstructionHydrationError(root, args, err)
		}
	}
	if args[0] == "retranslation" || args[0] == "generation-bundle" || args[0] == "quality-check" || args[0] == "stage" {
		if err := attachCommandTranslationPackages(root, catalog, args); err != nil {
			return historicalConstructionHydrationError(root, args, err)
		}
		sitecontent.AttachIntegratedSurfaceAuthority(catalog)
		site.AttachPreviewFailureAuthority(catalog)
		if contentPackage != "" && args[0] != "stage" {
			catalog, err = i18n.SelectCurrentValidationReopenPackage(catalog, contentPackage)
			if err != nil {
				return err
			}
		}
		if contentPackage != "" && args[0] == "retranslation" && (args[1] == "promote" || args[1] == "recover-promotion") {
			return fmt.Errorf("页面 package 使用共享 A-only finalization 后的 package closure；不写 Tour canonical projection")
		}
	}
	if args[0] == "preview" {
		return previewCandidate(root, catalog, args[1:])
	}
	if args[0] == "build" {
		return buildLocale(root, catalog, args[1:])
	}
	if publish != nil {
		return publishBundle(root, catalog, *publish)
	}
	if batchPublish {
		return publishBatchCommand(root, catalog, args[1:])
	}
	if len(args) < 2 {
		return fmt.Errorf("usage: tour-i18n <assets|catalog|git-checkpoint|upstream|content-scope|site-content|page|locale|status|candidate|translate|glossary-review|glossary-compatibility|review-evidence|generation-bundle|retranslation|quality-check|stage|course-metadata|page-seo|surface-review|first-production|indexnow|policy|build|preview|preview-browser-plan|publish|publish-batch|release-contract> <command or flags>")
	}
	if args[0] == "stage" {
		stageDispatched = true
		return lifecycleStageCommand(root, catalog, args[1], contentPackage, args[2:], os.Stdout)
	}
	switch args[0] + " " + args[1] {
	case "quality-check representation-bridge":
		return sameUnitBridgeCommand(root, catalog, args[2:])
	case "quality-check surface-transport":
		return surfaceTransportCommand(root, catalog, args[2:])
	case "quality-check representation-reconcile":
		return reconcileRepresentationsCommand(root, catalog, args[2:])
	case "quality-check representation-revision":
		return representationRevisionCommand(root, catalog, args[2:])
	case "quality-check representation-fresh-generation":
		return representationFreshGenerationCommand(root, catalog, args[2:])
	case "quality-check representation-review-bundle":
		return representationReviewCommand(root, catalog, "bundle", args[2:])
	case "quality-check representation-review-current-check":
		return representationReviewCommand(root, catalog, "current-check", args[2:])
	case "quality-check representation-review-record":
		return representationReviewCommand(root, catalog, "record", args[2:])
	case "locale init":
		result, err := initializeLocaleCommand(root, catalog, args[2:])
		if err != nil {
			return err
		}
		fmt.Printf("Locale 骨架初始化：PASS\nlocale: %s\nlocale_dir: %s\nui_catalog: %s\nstatus: %d TranslationUnits（%d Page，%d Example）\n下一步：完成 glossary 与独立 Glossary Review；PASS 后生成 UI 与 metadata。promotion 后生成正式 course metadata，全部完成后删除 %s。\n",
			result.Locale, result.LocaleDir, result.UICatalog, result.UnitCount, result.PageCount, result.ExampleCount, localeInitIncompleteMarker)
		return nil
	case "generation-bundle export":
		return generationBundleLifecycleCommand(root, catalog, originalArgs)
	case "generation-bundle current-check":
		return generationBundleLifecycleCommand(root, catalog, originalArgs)
	case "generation-bundle legacy-provenance":
		return legacyGenerationProvenanceCommand(root, catalog, args[2:])
	case "generation-bundle reattest-consumed-fresh-surface":
		return consumedFreshSurfaceAuthorityCommand(root, catalog, args[2:], os.Stdout, i18n.ProcessConsumedFreshSurfaceAuthority)
	case "generation-bundle historical-construction-bytes":
		return historicalConstructionBytesCommand(root, catalog, args[2:])
	case "generation-bundle archive-imported":
		fs := flag.NewFlagSet("generation-bundle archive-imported", flag.ContinueOnError)
		path := fs.String("bundle", "", "original already imported Generation ZIP")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if *path == "" || fs.NArg() != 0 {
			return fmt.Errorf("--bundle is required")
		}
		b, err := readRegularBundleFile(*path)
		if err != nil {
			return err
		}
		archive, err := i18n.ArchiveImportedGenerationBundle(root, b)
		if err != nil {
			return err
		}
		fmt.Printf("Original imported Generation Bundle archived: %s\n", archive)
		return nil
	case "generation-bundle retry-handoff", "generation-bundle retry-handoff-check", "generation-bundle retry-handoff-unpack":
		return retryHandoffCommand(root, catalog, args[1], args[2:], contentPackage)
	case "generation-bundle result-pack":
		return packGenerationResultBundleCommand(root, catalog, args[2:])
	case "generation-bundle recover":
		return recoverGenerationBundleCommand(root, catalog, args[2:])
	case "generation-bundle import":
		return importGenerationResultBundleCommand(root, catalog, args[2:], contentPackage)
	case "course-metadata assemble":
		return assembleCourseMetadata(root, catalog, args[2:])
	case "course-metadata refresh":
		return refreshCourseMetadata(root, catalog, args[2:])
	case "course-metadata recover-history":
		return recoverCourseMetadataHistory(root, catalog, args[2:])
	case "course-metadata revise":
		return reviseCourseMetadata(root, catalog, args[2:])
	case "course-metadata localization-bundle":
		return exportCourseLocalizationGenerationBundleCommand(root, catalog, args[2:])
	case "course-metadata localization-bundle-check":
		return checkCourseLocalizationGenerationBundleCommand(root, catalog, args[2:])
	case "course-metadata generation-bundle":
		return exportCourseMaintenanceGenerationBundleCommand(root, catalog, args[2:])
	case "course-metadata generation-bundle-check":
		return checkCourseMaintenanceGenerationBundleCommand(root, catalog, args[2:])
	case "course-metadata source":
		return courseMetadataSourceCommand(root, catalog, args[2:])
	case "surface-review record-a":
		return recordLocaleSurfaceReviewACommand(root, catalog, args[2:])
	case "surface-review registry-baseline":
		return recordLocaleSurfaceReviewRegistryBaselineCommand(root, catalog, args[2:])
	case "surface-review export":
		return exportLocaleSurfaceReviewCommand(root, catalog, args[2:])
	case "surface-review reviewer-bundle":
		return exportLocaleSurfaceReviewReviewerBundleCommand(root, catalog, args[2:])
	case "surface-review evidence-scaffold":
		return scaffoldLocaleSurfaceReviewEvidenceCommand(root, catalog, args[2:])
	case "surface-review check-a":
		return checkLocaleSurfaceReviewACommand(root, catalog, args[2:])
	case "first-production finalize":
		return finalizeFirstProductionCommand(root, catalog, args[2:])
	case "first-production evidence-preflight":
		return firstProductionEvidencePreflightCommand(root, catalog, args[2:])
	case "catalog check":
		report, err := i18n.PreviewCatalog(catalog, current)
		if err != nil {
			return err
		}
		if !report.SafeForCatalogWrite() || report.Count(i18n.ContentChanged)+report.Count(i18n.Moved) != 0 {
			return fmt.Errorf("current English source differs from the formal catalog; catalog check does not migrate page IDs: run upstream preview")
		}
		if err := i18n.CheckCatalogFiles(root, catalog); err != nil {
			return err
		}
		fmt.Printf("catalog OK: %d published pages, %d conditional source records, %d play examples\n", len(catalog.Pages), len(catalog.Conditional), len(catalog.Examples))
		return nil
	case "catalog write":
		fs := flag.NewFlagSet("catalog write", flag.ContinueOnError)
		allowSourceChange := fs.Bool("allow-source-change", false, "rebuild catalogs after an explicitly verified manual upstream source update; page routes and conditional identities must be unchanged")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if len(fs.Args()) != 0 {
			return fmt.Errorf("unexpected catalog write arguments: %s", strings.Join(fs.Args(), " "))
		}
		var reconciled *i18n.Catalog
		if *allowSourceChange {
			reconciled, err = i18n.ReconcileCatalogAfterSourceChange(catalog, current)
		} else {
			legacy, legacyErr := i18n.BuildLegacySourceCatalog(root)
			if legacyErr != nil {
				return legacyErr
			}
			if hydrateErr := i18n.HydrateCatalogSources(catalog, current); hydrateErr != nil {
				if legacyErr := i18n.HydrateCatalogSources(catalog, legacy); legacyErr != nil {
					return hydrateErr
				}
			}
			report, previewErr := i18n.PreviewCatalog(catalog, current)
			if previewErr != nil {
				return previewErr
			}
			reconciled, err = i18n.ReconcileCatalog(catalog, current, report)
		}
		if err != nil {
			return err
		}
		pages, conditional, err := i18n.CatalogBytes(reconciled)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Join(root, "data"), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(root, "data", "tour-pages.tsv"), pages, 0644); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(root, "data", "tour-conditional-pages.tsv"), conditional, 0644); err != nil {
			return err
		}
		examples, err := i18n.ExampleCatalogBytes(current)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(root, "data", "tour-examples.tsv"), examples, 0644); err != nil {
			return err
		}
		fmt.Printf("wrote %d published pages, %d conditional source records, and %d play examples; persistent page IDs preserved\n", len(reconciled.Pages), len(reconciled.Conditional), len(current.Examples))
		return nil
	case "upstream preview":
		fs := flag.NewFlagSet("upstream preview", flag.ContinueOnError)
		sourceRoot := fs.String("source-root", "", "prospective website source root")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if *sourceRoot == "" {
			return fmt.Errorf("--source-root is required")
		}
		next, err := i18n.BuildSourceCatalog(*sourceRoot)
		if err != nil {
			return err
		}
		report, err := i18n.PreviewCatalog(catalog, next)
		if err != nil {
			return err
		}
		printPreview(root, *sourceRoot, next, report)
		return nil
	case "page export":
		return exportPage(root, catalog, args[2:])
	case "status init":
		locale, result, err := initializeLocaleStatusCommand(root, catalog, args[2:])
		if err != nil {
			return err
		}
		fmt.Printf("status initialized: %d translation units for %s (%d pages, %d examples)\n", result.Total, locale, result.Pages, result.Examples)
		return nil
	case "status check":
		fs := flag.NewFlagSet("status check", flag.ContinueOnError)
		locale := fs.String("locale", "", "locale")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if *locale == "" {
			return fmt.Errorf("--locale is required")
		}
		if err := i18n.CheckStatus(root, *locale, catalog); err != nil {
			return err
		}
		total, pages, examples, err := i18n.LocaleWorkflowUnitCounts(catalog)
		if err != nil {
			return err
		}
		fmt.Printf("status OK: %d translation units for %s (%d pages, %d examples)\n", total, *locale, pages, examples)
		return nil
	case "candidate validate":
		fs := flag.NewFlagSet("candidate validate", flag.ContinueOnError)
		locale := fs.String("locale", "", "locale")
		id := fs.String("id", "", "page id")
		file := fs.String("file", "", "candidate file")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if *locale == "" || *id == "" || *file == "" {
			return fmt.Errorf("--locale, --id, and --file are required")
		}
		if err := i18n.ValidateLocaleName(*locale); err != nil {
			return err
		}
		data, err := os.ReadFile(*file)
		if err != nil {
			return err
		}
		if err := i18n.ValidateCandidateForLocale(root, catalog, *id, *locale, data); err != nil {
			return err
		}
		fmt.Printf("candidate OK: locale=%s page_id=%s\n", *locale, *id)
		return nil
	case "retranslation export":
		return retranslationExportLifecycleCommand(root, catalog, originalArgs)
	case "retranslation artifact-check":
		return retranslationArtifactCheckCommand(root, catalog, contentPackage, args[2:], os.Stdout)
	case "retranslation terminate":
		return retranslationTerminateCommand(root, catalog, args[2:], os.Stdout)
	case "retranslation transport-recovery":
		return transportRecoveryCommand(root, catalog, args[2:])
	case "retranslation process":
		fs := flag.NewFlagSet("retranslation process", flag.ContinueOnError)
		locale := fs.String("locale", "", "target locale")
		batchID := fs.String("batch-id", "", "optional explicit batch id")
		jsonOutput := fs.Bool("json", false, "输出完整 machine-readable JSON")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if *locale == "" {
			return fmt.Errorf("--locale is required")
		}
		result, err := i18n.ProcessRetranslationBatch(root, catalog, i18n.RetranslationProcessOptions{Locale: *locale, BatchID: *batchID})
		if err != nil {
			return err
		}
		if result.NoPendingBatches {
			if *jsonOutput {
				return printJSON(result)
			}
			fmt.Printf("没有待处理的重译批次：%s。\n", *locale)
			return nil
		}
		return writeRetranslationProcessOutput(os.Stdout, result, *jsonOutput)
	case "retranslation progress":
		fs := flag.NewFlagSet("retranslation progress", flag.ContinueOnError)
		locale := fs.String("locale", "", "locale")
		jsonOutput := fs.Bool("json", false, "完整 JSON")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if *locale == "" || fs.NArg() != 0 {
			return fmt.Errorf("--locale is required")
		}
		r, err := i18n.BuildTranslationUnitProgress(root, catalog, *locale)
		if err != nil {
			return err
		}
		if *jsonOutput {
			return printJSON(r)
		}
		fmt.Printf("共享翻译单元机器状态：总数=%d，通过=%d，还原失败=%d，校验失败=%d，尚未生成=%d，输入过期=%d\n", r.Total, r.Passed, r.RestoreFailed, r.ValidationFailed, r.Missing, r.Stale)
		for _, u := range r.Units {
			if u.Status != "passed" && u.Status != "missing" {
				fmt.Printf("失败单元：%s；%s；%s\n", u.UnitID, u.Status, u.Error)
			}
		}
		if r.RestoreFailed+r.ValidationFailed+r.Stale > 0 {
			return errRetranslationProcessFailed
		}
		return nil
	case "retranslation retry":
		return retranslationRetryCommand(root, catalog, contentPackage, args[2:], os.Stdout)
	case "retranslation revalidate":
		fs := flag.NewFlagSet("retranslation revalidate", flag.ContinueOnError)
		locale := fs.String("locale", "", "target locale")
		batchID := fs.String("batch-id", "", "已处理批次 ID")
		unitID := fs.String("unit-id", "", "重验 candidate 或恢复还原失败的翻译单元 ID")
		jsonOutput := fs.Bool("json", false, "输出 machine-readable JSON")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if *locale == "" || *batchID == "" || *unitID == "" {
			return fmt.Errorf("--locale、--batch-id 和 --unit-id 为必填")
		}
		result, err := i18n.RevalidateRetranslationCandidate(root, catalog, i18n.RetranslationRevalidateOptions{Locale: *locale, BatchID: *batchID, UnitID: *unitID})
		if err != nil {
			return err
		}
		return writeRetranslationRevalidationOutput(os.Stdout, result, *jsonOutput)
	case "retranslation review":
		if len(args) < 3 || (args[2] != "check" && args[2] != "scope" && args[2] != "record" && args[2] != "record-batch" && args[2] != "supersede") {
			return fmt.Errorf("usage: tour-i18n retranslation review <check|scope|record|record-batch|supersede> ...")
		}
		if args[2] == "scope" {
			fs := flag.NewFlagSet("retranslation review scope", flag.ContinueOnError)
			locale := fs.String("locale", "", "target locale")
			snapshotID := fs.String("snapshot-id", "", "Candidate Snapshot id")
			jsonOutput := fs.Bool("json", false, "输出包含完整 pending 列表的 machine-readable JSON")
			if err := fs.Parse(args[3:]); err != nil {
				return err
			}
			if *locale == "" || *snapshotID == "" {
				return fmt.Errorf("--locale and --snapshot-id are required")
			}
			if fs.NArg() != 0 {
				return fmt.Errorf("unexpected retranslation review scope arguments: %s", strings.Join(fs.Args(), " "))
			}
			scope, err := i18n.BuildRetranslationReviewScope(root, catalog, i18n.RetranslationReviewScopeOptions{Locale: *locale, SnapshotID: *snapshotID})
			if err != nil {
				return err
			}
			if *jsonOutput {
				return printJSON(scope)
			}
			printRetranslationReviewScopeSummary(scope)
			return nil
		}
		if args[2] == "record-batch" {
			fs := flag.NewFlagSet("retranslation review record-batch", flag.ContinueOnError)
			locale := fs.String("locale", "", "target locale")
			snapshotID := fs.String("snapshot-id", "", "Candidate Snapshot id")
			startIndex := fs.Int("start-index", 1, "first stable Candidate Snapshot index (1-based)")
			limit := fs.Int("limit", i18n.DefaultRetranslationReviewBatchLimit, "maximum consecutive Candidate Snapshot units to record")
			rating := fs.String("rating", "", "quality rating: A, B, C, or D")
			decision := fs.String("decision", "", "workflow decision: approved or rejected")
			summary := fs.String("summary", "", "review summary")
			reviewer := fs.String("reviewer", "", "reviewer identifier")
			rubric := fs.String("rubric", "", "rubric identifier")
			var issues repeatedStrings
			fs.Var(&issues, "issue", "specific issue; repeat for multiple issues")
			if err := parseStageOrRecordFlags(fs, args[3:]); err != nil {
				return err
			}
			if *locale == "" || *snapshotID == "" || *rating == "" || *decision == "" || *summary == "" || *reviewer == "" || *rubric == "" {
				return fmt.Errorf("--locale, --snapshot-id, --rating, --decision, --summary, --reviewer, and --rubric are required")
			}
			if *startIndex < 1 {
				return fmt.Errorf("--start-index must be at least 1")
			}
			if *limit < 1 {
				return fmt.Errorf("--limit must be at least 1")
			}
			if fs.NArg() != 0 {
				return fmt.Errorf("unexpected retranslation review record-batch arguments: %s", strings.Join(fs.Args(), " "))
			}
			result, err := i18n.RecordRetranslationReviewBatch(root, catalog, i18n.RetranslationReviewBatchRecordOptions{
				Locale: *locale, SnapshotID: *snapshotID, StartIndex: *startIndex, Limit: *limit,
				Rating: *rating, Decision: *decision, Summary: *summary, Reviewer: *reviewer, Rubric: *rubric, Issues: issues,
			})
			if err != nil {
				return err
			}
			fmt.Printf("wrote batch review evidence: snapshot=%s indexes=%d-%d units=%d\n", result.SnapshotID, result.StartIndex, result.EndIndex, result.RecordedCount)
			return nil
		}
		if args[2] == "record" {
			fs := flag.NewFlagSet("retranslation review record", flag.ContinueOnError)
			locale := fs.String("locale", "", "target locale (used to locate the batch)")
			batchID := fs.String("batch-id", "", "batch id (used to locate the batch)")
			unitID := fs.String("unit-id", "", "translation unit id")
			rating := fs.String("rating", "", "quality rating: A, B, C, or D")
			decision := fs.String("decision", "", "workflow decision: approved or rejected")
			summary := fs.String("summary", "", "review summary")
			reviewer := fs.String("reviewer", "", "reviewer identifier")
			rubric := fs.String("rubric", "", "rubric identifier")
			var issues repeatedStrings
			fs.Var(&issues, "issue", "specific issue; repeat for multiple issues")
			if err := parseStageOrRecordFlags(fs, args[3:]); err != nil {
				return err
			}
			if *locale == "" || *batchID == "" || *unitID == "" || *rating == "" || *decision == "" || *summary == "" || *reviewer == "" || *rubric == "" {
				return fmt.Errorf("--locale, --batch-id, --unit-id, --rating, --decision, --summary, --reviewer, and --rubric are required")
			}
			if fs.NArg() != 0 {
				return fmt.Errorf("unexpected retranslation review record arguments: %s", strings.Join(fs.Args(), " "))
			}
			review, path, err := i18n.RecordRetranslationReview(root, catalog, i18n.RetranslationReviewRecordOptions{
				Locale: *locale, BatchID: *batchID, UnitID: *unitID, Rating: *rating, Decision: *decision,
				Summary: *summary, Issues: issues, Reviewer: *reviewer, Rubric: *rubric,
			})
			if err != nil {
				return err
			}
			fmt.Printf("wrote review evidence: %s (unit=%s decision=%s rating=%s)\n", path, review.UnitID, review.Decision, review.Rating)
			return nil
		}
		if args[2] == "supersede" {
			fs := flag.NewFlagSet("retranslation review supersede", flag.ContinueOnError)
			locale := fs.String("locale", "", "target locale")
			snapshotID := fs.String("snapshot-id", "", "Candidate Snapshot id")
			unitID := fs.String("unit-id", "", "translation unit id")
			rating := fs.String("rating", "", "must be A")
			decision := fs.String("decision", "", "must be approved")
			summary := fs.String("summary", "", "new Final Review summary")
			reviewer := fs.String("reviewer", "", "reviewer identifier")
			rubric := fs.String("rubric", "", "current rubric identifier")
			var issues repeatedStrings
			fs.Var(&issues, "issue", "specific issue; repeat for multiple issues")
			if err := parseStageOrRecordFlags(fs, args[3:]); err != nil {
				return err
			}
			if *locale == "" || *snapshotID == "" || *unitID == "" || *rating == "" || *decision == "" || *summary == "" || *reviewer == "" || *rubric == "" {
				return fmt.Errorf("--locale, --snapshot-id, --unit-id, --rating, --decision, --summary, --reviewer, and --rubric are required")
			}
			if fs.NArg() != 0 {
				return fmt.Errorf("unexpected retranslation review supersede arguments: %s", strings.Join(fs.Args(), " "))
			}
			result, err := i18n.SupersedeRetranslationReview(root, catalog, i18n.RetranslationReviewSupersedeOptions{
				Locale: *locale, SnapshotID: *snapshotID, UnitID: *unitID, Rating: *rating, Decision: *decision,
				Summary: *summary, Issues: issues, Reviewer: *reviewer, Rubric: *rubric,
			})
			if err != nil {
				return err
			}
			return printJSON(result)
		}
		fs := flag.NewFlagSet("retranslation review check", flag.ContinueOnError)
		locale := fs.String("locale", "", "target locale")
		batchID := fs.String("batch-id", "", "batch id")
		if err := fs.Parse(args[3:]); err != nil {
			return err
		}
		if *locale == "" || *batchID == "" {
			return fmt.Errorf("--locale and --batch-id are required")
		}
		if fs.NArg() != 0 {
			return fmt.Errorf("unexpected retranslation review check arguments: %s", strings.Join(fs.Args(), " "))
		}
		report, err := i18n.CheckRetranslationReviews(root, catalog, i18n.RetranslationReviewCheckOptions{Locale: *locale, BatchID: *batchID})
		if err != nil {
			return err
		}
		if report.Rejected == 0 {
			fmt.Printf("review OK: %d units approved\n", report.Approved)
		} else {
			fmt.Printf("review OK: %d units approved, %d units rejected\n", report.Approved, report.Rejected)
		}
		return nil
	case "quality-check authorization":
		return qualityCheckAuthorizationCommand(root, catalog, args[2:])
	case "quality-check reattest":
		return translationReattestationCommand(root, catalog, args[2:])
	case "retranslation recover-promotion":
		fs := flag.NewFlagSet("retranslation recover-promotion", flag.ContinueOnError)
		locale := fs.String("locale", "", "target locale")
		snapshotID := fs.String("snapshot-id", "", "historical finalized Snapshot")
		apply := fs.Bool("apply", false, "explicitly save historical recovery authority")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if *locale == "" || *snapshotID == "" || fs.NArg() != 0 {
			return fmt.Errorf("--locale and --snapshot-id are required")
		}
		e, path, err := i18n.RecoverHistoricalPromotion(root, catalog, *locale, *snapshotID, *apply)
		if err != nil {
			return err
		}
		fmt.Printf("Historical promotion recovery: PASS locale=%s snapshot=%s units=%d changed=%d applied=%t\n", e.Locale, e.SnapshotID, len(e.Membership), len(e.Units), *apply)
		for _, u := range e.Units {
			fmt.Printf("successor: %s old=%s new=%s\n", u.UnitID, u.OldSHA, u.NewSHA)
		}
		fmt.Printf("artifact: %s\nidentity: %s\n", path, e.Identity)
		return nil
	case "retranslation promote":
		fs := flag.NewFlagSet("retranslation promote", flag.ContinueOnError)
		locale := fs.String("locale", "", "target locale")
		snapshotID := fs.String("snapshot-id", "", "finalized full Candidate Snapshot id")
		apply := fs.Bool("apply", false, "apply the fully validated promotion plan")
		jsonOutput := fs.Bool("json", false, "输出包含完整 units 列表的 machine-readable JSON")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if *locale == "" || *snapshotID == "" {
			return fmt.Errorf("--locale and --snapshot-id are required")
		}
		if fs.NArg() != 0 {
			return fmt.Errorf("unexpected retranslation promote arguments: %s", strings.Join(fs.Args(), " "))
		}
		result, err := i18n.PromoteRetranslation(root, catalog, i18n.RetranslationPromoteOptions{Locale: *locale, SnapshotID: *snapshotID, Apply: *apply})
		if err != nil {
			return err
		}
		return writeRetranslationPromotionOutput(os.Stdout, result, *apply, *jsonOutput)
	case "quality-check preview-failure":
		return previewFailureCommand(root, catalog, args[2:])
	case "quality-check surface-withdrawal":
		return surfaceWithdrawalCommand(root, catalog, args[2:])
	case "quality-check surface-reopen":
		return qualityCheckSurfaceReopenCommand(root, catalog, args[2:])
	case "quality-check current-validation-reopen":
		return currentValidationReopenCommand(root, catalog, args[2:])
	case "quality-check preflight":
		fs := flag.NewFlagSet("quality-check preflight", flag.ContinueOnError)
		locale := fs.String("locale", "", "target locale")
		snapshotID := fs.String("snapshot-id", "", "prospective or active Candidate Snapshot")
		previousSnapshotID := fs.String("previous-snapshot-id", "", "selected predecessor for exact A carry-forward")
		fullRereview := fs.Bool("full-rereview", false, "explicitly select a full repeated review with no predecessor")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if *locale == "" || *snapshotID == "" || fs.NArg() != 0 {
			return fmt.Errorf("usage: quality-check preflight --locale <locale> --snapshot-id <snapshot> [--previous-snapshot-id <snapshot>|--full-rereview]")
		}
		if *previousSnapshotID != "" && *fullRereview {
			return fmt.Errorf("--previous-snapshot-id and --full-rereview are mutually exclusive")
		}
		report, err := i18n.BuildQualityCheckPreflight(root, catalog, i18n.QualityCheckPreflightOptions{Locale: *locale, SnapshotID: *snapshotID, PreviousSnapshotID: *previousSnapshotID, FullRereview: *fullRereview})
		if err != nil {
			return err
		}
		return printJSON(report)
	case "quality-check scope":
		fs := flag.NewFlagSet("quality-check scope", flag.ContinueOnError)
		locale := fs.String("locale", "", "target locale")
		snapshotID := fs.String("snapshot-id", "", "current Candidate Snapshot id")
		previousSnapshotID := fs.String("previous-snapshot-id", "", "previous Quality Check Snapshot id for carry-forward")
		fullRereview := fs.Bool("full-rereview", false, "select the complete independent rereview scope")
		jsonOutput := fs.Bool("json", false, "输出包含完整 carry-forward/pending 列表的 machine-readable JSON")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if *locale == "" || *snapshotID == "" {
			return fmt.Errorf("--locale and --snapshot-id are required")
		}
		if fs.NArg() != 0 {
			return fmt.Errorf("unexpected quality-check scope arguments: %s", strings.Join(fs.Args(), " "))
		}
		scope, err := i18n.BuildQualityCheckScope(root, catalog, i18n.QualityCheckScopeOptions{
			Locale: *locale, SnapshotID: *snapshotID, PreviousSnapshotID: *previousSnapshotID,
			FullRereview: *fullRereview,
		})
		if err != nil {
			return err
		}
		if *jsonOutput {
			return printJSON(scope)
		}
		printQualityCheckScopeSummary(scope)
		return nil
	case "quality-check reviewer-bundle":
		fs := flag.NewFlagSet("quality-check reviewer-bundle", flag.ContinueOnError)
		locale := fs.String("locale", "", "target locale")
		snapshotID := fs.String("snapshot-id", "", "current Candidate Snapshot id")
		previousSnapshotID := fs.String("previous-snapshot-id", "", "previous Quality Check Snapshot id for carry-forward")
		fullRereview := fs.Bool("full-rereview", false, "select the complete next same-kind rereview working set")
		startIndex := fs.Int("start-index", 0, "first pending stable Candidate Snapshot index; defaults to first reviewable pending unit")
		limit := fs.Int("limit", 0, "bounded working set (1–60); omit for complete first-round selection")
		output := fs.String("output", "", "reviewer upload ZIP output")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if *locale == "" || *snapshotID == "" || *output == "" || fs.NArg() != 0 {
			return fmt.Errorf("usage: quality-check reviewer-bundle --locale <locale> --snapshot-id <snapshot-id> [--previous-snapshot-id <snapshot-id>] [--start-index <stable-index>] [--limit 1..60] --output <output.zip>")
		}
		data, manifest, err := i18n.ExportQualityCheckReviewerBundle(root, catalog, i18n.QualityCheckReviewerBundleOptions{
			Locale: *locale, SnapshotID: *snapshotID, PreviousSnapshotID: *previousSnapshotID,
			StartIndex: *startIndex, Limit: *limit,
			FullRereview: *fullRereview,
		})
		if err != nil {
			return err
		}
		path, err := writeNewTransportOutput(*output, data)
		if err != nil {
			return err
		}
		fmt.Printf("Quality Check reviewer bundle exported: %s (locale=%s snapshot=%s kind=%s indexes=%d-%d units=%d identity=%s)\n",
			path, manifest.Locale, manifest.SnapshotID, manifest.WorkingSetKind, manifest.StartIndex, manifest.EndIndex, manifest.UnitCount, manifest.InputIdentitySHA256)
		return nil
	case "quality-check reviewer-bundle-check":
		fs := flag.NewFlagSet("quality-check reviewer-bundle-check", flag.ContinueOnError)
		bundlePath := fs.String("bundle", "", "reviewer ZIP to verify against the current working tree")
		fullRereview := fs.Bool("full-rereview", false, "verify the complete rereview before its first record")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if *bundlePath == "" || fs.NArg() != 0 {
			return fmt.Errorf("usage: quality-check reviewer-bundle-check --bundle <reviewer.zip>")
		}
		bundle, err := readRegularBundleFile(*bundlePath)
		if err != nil {
			return err
		}
		manifest, err := i18n.VerifyCurrentQualityCheckReviewerBundle(root, catalog, bundle, *fullRereview)
		if err != nil {
			return err
		}
		fmt.Printf("Quality Check reviewer bundle: CURRENT (locale=%s snapshot=%s kind=%s indexes=%d-%d units=%d identity=%s)\n",
			manifest.Locale, manifest.SnapshotID, manifest.WorkingSetKind, manifest.StartIndex, manifest.EndIndex, manifest.UnitCount, manifest.InputIdentitySHA256)
		return nil
	case "quality-check record":
		return qualityCheckRecordCommand(root, catalog, args[2:], os.Stdout)
	case "quality-check correct":
		return qualityCheckCorrectCommand(root, catalog, args[2:], os.Stdout)
	case "quality-check finalize":
		fs := flag.NewFlagSet("quality-check finalize", flag.ContinueOnError)
		locale := fs.String("locale", "", "target locale")
		snapshotID := fs.String("snapshot-id", "", "full Candidate Snapshot id")
		previousSnapshotID := fs.String("previous-snapshot-id", "", "finalized predecessor for incremental carry-forward")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if *locale == "" || *snapshotID == "" {
			return fmt.Errorf("--locale and --snapshot-id are required")
		}
		if fs.NArg() != 0 {
			return fmt.Errorf("unexpected quality-check finalize arguments: %s", strings.Join(fs.Args(), " "))
		}
		_, path, err := i18n.FinalizeQualityCheck(root, catalog, i18n.QualityCheckFinalizeOptions{Locale: *locale, SnapshotID: *snapshotID, PreviousSnapshotID: *previousSnapshotID})
		if err != nil {
			return err
		}
		fmt.Printf("wrote quality-check finalization: %s\n", path)
		return nil
	case "quality-check record-batch":
		fs := flag.NewFlagSet("quality-check record-batch", flag.ContinueOnError)
		locale := fs.String("locale", "", "target locale")
		reviewerSession := fs.String("reviewer-session", "", "独立 Reviewer session")
		snapshotID := fs.String("snapshot-id", "", "Candidate Snapshot id")
		previousSnapshotID := fs.String("previous-snapshot-id", "", "previous Quality Check Snapshot id for carry-forward")
		fullRereview := fs.Bool("full-rereview", false, "explicitly accept a full repeated review with no predecessor")
		startIndex := fs.Int("start-index", 0, "first stable Candidate Snapshot index (default 1 in bounded mode)")
		limit := fs.Int("limit", 0, "maximum TranslationUnits in bounded mode (default 60)")
		var bundles repeatedStrings
		fs.Var(&bundles, "reviewer-bundle", "current Reviewer ZIP defining the exact judgment set")
		rating := fs.String("rating", "", "Quality Check rating: A, B, C, or D")
		finding := fs.String("finding", "", "finding shared by this explicit unit group; required for B/C/D")
		if err := parseStageOrRecordFlags(fs, args[2:]); err != nil {
			return err
		}
		if *locale == "" || *snapshotID == "" || *rating == "" {
			return fmt.Errorf("--locale, --snapshot-id, and --rating are required")
		}
		if fs.NArg() != 0 {
			return fmt.Errorf("unexpected quality-check record-batch arguments: %s", strings.Join(fs.Args(), " "))
		}
		if len(bundles) > 0 {
			mixed := false
			fs.Visit(func(f *flag.Flag) { mixed = mixed || f.Name == "start-index" || f.Name == "limit" })
			if mixed {
				return fmt.Errorf("--reviewer-bundle is mutually exclusive with --start-index and --limit")
			}
		}
		bundle, err := readQualityCheckRecordBundle(bundles)
		if err != nil {
			return err
		}
		result, err := i18n.RecordQualityCheckResultBatch(root, catalog, i18n.QualityCheckRecordBatchOptions{
			ReviewerBundle:  bundle,
			ReviewerSession: *reviewerSession,
			Locale:          *locale, SnapshotID: *snapshotID, PreviousSnapshotID: *previousSnapshotID, FullRereview: *fullRereview,
			StartIndex: *startIndex, Limit: *limit, Rating: *rating, Finding: *finding,
		})
		if err != nil {
			return err
		}
		return printJSON(result)
	case "quality-check backfill-finding":
		fs := flag.NewFlagSet("quality-check backfill-finding", flag.ContinueOnError)
		locale := fs.String("locale", "", "target locale")
		snapshotID := fs.String("snapshot-id", "", "Candidate Snapshot id")
		unitID := fs.String("unit-id", "", "existing B/C/D TranslationUnit result")
		finding := fs.String("finding", "", "finding to add")
		if err := parseStageOrRecordFlags(fs, args[2:]); err != nil {
			return err
		}
		if *locale == "" || *snapshotID == "" || *unitID == "" || *finding == "" {
			return fmt.Errorf("--locale, --snapshot-id, --unit-id, and --finding are required")
		}
		if fs.NArg() != 0 {
			return fmt.Errorf("unexpected quality-check backfill-finding arguments: %s", strings.Join(fs.Args(), " "))
		}
		result, err := i18n.BackfillQualityCheckFinding(root, catalog, i18n.QualityCheckFindingBackfillOptions{Locale: *locale, SnapshotID: *snapshotID, UnitID: *unitID, Finding: *finding})
		if err != nil {
			return err
		}
		return printJSON(result)
	case "quality-check snapshot":
		return qualityCheckSnapshotCommand(root, catalog, args[2:])
	case "translate run":
		fs := flag.NewFlagSet("translate run", flag.ContinueOnError)
		locale := fs.String("locale", "", "target locale")
		id := fs.String("id", "", "persistent page_id")
		dev := fs.Bool("dev", false, "development calibration mode: one attempt per command; never use for production batch translation")
		devAttempts := fs.Int("dev-attempts", 1, "development attempts in one command (1-3; requires --dev)")
		rawInput := fs.Bool("raw-input", false, "experimental: send the hydrated production page without protected-token replacement or response restore")
		minimalProtect := fs.Bool("minimal-protect", false, "experimental: protect only complete .play directive lines")
		devStaticContext := fs.Bool("dev-static-context", false, "experimental dev-only: add protected static code as read-only translation context")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if *locale == "" || *id == "" {
			return fmt.Errorf("--locale and --id are required")
		}
		if *rawInput && *minimalProtect {
			return fmt.Errorf("--raw-input and --minimal-protect are mutually exclusive")
		}
		if *devStaticContext && !*dev {
			return fmt.Errorf("--dev-static-context requires --dev")
		}
		if *devStaticContext && *rawInput {
			return fmt.Errorf("--dev-static-context cannot be used with --raw-input")
		}
		if *devStaticContext && *minimalProtect {
			return fmt.Errorf("--dev-static-context cannot be used with --minimal-protect")
		}
		devAttemptsSet := false
		fs.Visit(func(f *flag.Flag) {
			devAttemptsSet = devAttemptsSet || f.Name == "dev-attempts"
		})
		if devAttemptsSet && !*dev {
			return fmt.Errorf("--dev-attempts requires --dev")
		}
		runnerDevAttempts := 0
		if *dev {
			runnerDevAttempts = *devAttempts
		}
		runner := i18n.TranslationRunner{Root: root, Catalog: catalog, Dev: *dev, DevAttempts: runnerDevAttempts, RawInput: *rawInput, MinimalProtect: *minimalProtect, DevStaticContext: *devStaticContext}
		result, err := runner.Run(context.Background(), *id, *locale, os.Getenv("ZHIPU_API_KEY"))
		if err != nil {
			return err
		}
		return printJSON(result)
	case "translate recover-network":
		fs := flag.NewFlagSet("translate recover-network", flag.ContinueOnError)
		locale := fs.String("locale", "", "target locale")
		id := fs.String("id", "", "persistent page_id")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if *locale == "" || *id == "" {
			return fmt.Errorf("--locale and --id are required")
		}
		result, err := i18n.RecoverNetworkBlockedTranslation(root, catalog, *id, *locale, nil)
		if err != nil {
			return err
		}
		return printJSON(result)
	case "translate revalidate-response":
		fs := flag.NewFlagSet("translate revalidate-response", flag.ContinueOnError)
		locale := fs.String("locale", "", "target locale")
		id := fs.String("id", "", "persistent page_id")
		attempt := fs.Int("attempt", 0, "historical attempt number")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if *locale == "" || *id == "" || *attempt <= 0 {
			return fmt.Errorf("--locale, --id, and positive --attempt are required")
		}
		result, err := i18n.RevalidateSavedTranslationResponse(root, catalog, *id, *locale, *attempt, nil)
		if err != nil {
			return err
		}
		return printJSON(result)
	case "translate show":
		fs := flag.NewFlagSet("translate show", flag.ContinueOnError)
		locale := fs.String("locale", "", "target locale")
		id := fs.String("id", "", "persistent page_id")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if *locale == "" || *id == "" {
			return fmt.Errorf("--locale and --id are required")
		}
		status, candidate, err := i18n.LoadTranslationResult(root, *id, *locale)
		if err != nil {
			return err
		}
		return printJSON(struct {
			*i18n.Status
			Candidate string `json:"candidate_content"`
		}{status, candidate})
	default:
		return fmt.Errorf("unknown command %q", args[0]+" "+args[1])
	}
}

// This is run's export dispatch boundary after source/catalog hydration and
// package registration. It owns shared flag selection, then invokes the real
// exporter/current receipt reader; the export options parser does not own it.
func retranslationExportLifecycleCommand(root string, catalog *i18n.Catalog, args []string) error {
	contentPackage, remaining, err := parseTranslationContentPackageArgs(args)
	if err != nil {
		return err
	}
	if len(remaining) < 2 || remaining[0] != "retranslation" || remaining[1] != "export" {
		return fmt.Errorf("retranslation export lifecycle command required")
	}
	if hasRecoveryExportFlag(remaining[2:]) {
		return transportRecoveryExportCommand(root, catalog, contentPackage, remaining[2:])
	}
	if contentPackage != "" {
		// Reuse the complete native/registered selector. Never clear an explicit
		// caller scope or manufacture a registry entry for canonical native Tour.
		catalog, err = i18n.SelectCurrentValidationReopenPackage(catalog, contentPackage)
		if err != nil {
			return err
		}
	} else {
		options, _, err := parseRetranslationExportOptions(remaining[2:])
		if err != nil {
			return err
		}
		if options.SurfaceReopenID != "" {
			// Keep legacy implicit native exports, but a current-validation
			// authority requires the formal explicit package selector. Let the
			// existing current reader prove the receipt kind, never infer it
			// from a filename/reopen ID or an unvalidated JSON header.
			receipt, err := i18n.CheckQualityCheckSurfaceReopen(root, catalog, options.Locale, options.SurfaceReopenID)
			if err != nil {
				return err
			}
			if receipt.AuthoritySource == i18n.CurrentValidationAuthority {
				return fmt.Errorf("current-validation export requires exactly one explicit --content-package")
			}
		}
	}
	return retranslationExportCommand(root, catalog, remaining[2:])
}

func retranslationExportCommand(root string, catalog *i18n.Catalog, args []string) error {
	exportOptions, jsonOutput, err := parseRetranslationExportOptions(args)
	if err != nil {
		return err
	}
	result, err := i18n.ExportRetranslationBatch(root, catalog, exportOptions)
	if err != nil {
		return err
	}
	if jsonOutput {
		return printJSON(result)
	}
	if result.AllExported {
		completedKind := exportOptions.UnitKind
		if completedKind == "" {
			completedKind = i18n.UnitKindPage
		}
		fmt.Printf("没有需要导出的翻译单元：%s 的 %s 已全部完成重译输入导出。\n", exportOptions.Locale, completedKind)
		return nil
	}
	printRetranslationExportSummary(result)
	return nil
}

func parseRetranslationExportOptions(args []string) (i18n.RetranslationExportOptions, bool, error) {
	fs := flag.NewFlagSet("retranslation export", flag.ContinueOnError)
	locale := fs.String("locale", "", "target locale")
	batchID := fs.String("batch-id", "", "optional explicit batch id")
	generator := fs.String("generator", string(i18n.RetranslationGeneratorCodex), "automatic batch generator: codex (default) or chatgpt")
	unitKind := fs.String("unit-kind", "", "自动选批的翻译单元类型：page（默认）或 example")
	limit := fs.Int("limit", 0, "有界批次 1–60；正常未开始首轮省略以选择完整同类集合")
	jsonOutput := fs.Bool("json", false, "输出完整 machine-readable JSON")
	allowReexport := fs.Bool("allow-reexport", false, "allow explicitly requested page ids to be exported again")
	glossaryStale := fs.Bool("glossary-stale", false, "re-export only requested units whose current glossary regenerates different protected input")
	previousSnapshotID := fs.String("previous-snapshot-id", "", "exact predecessor Snapshot identity containing QC feedback or bound by --surface-reopen-id")
	bridgeID := fs.String("representation-bridge-id", "", "recorded same-Unit ordinary QC transport bridge; requires exact ordinary revision")
	surfaceReopenID := fs.String("surface-reopen-id", "", "exact revision authorization receipt: Surface/Preview reopen or QC B/C/D representation reconciliation; requires --allow-reexport and --previous-snapshot-id")
	var unitIDs repeatedStrings
	fs.Var(&unitIDs, "id", "optional translation unit id; repeat for multiple units")
	if err := fs.Parse(args); err != nil {
		return i18n.RetranslationExportOptions{}, false, err
	}
	if *locale == "" {
		return i18n.RetranslationExportOptions{}, false, fmt.Errorf("--locale is required")
	}
	selectedGenerator := i18n.RetranslationGenerator(*generator)
	if err := i18n.ValidateRetranslationGenerator(selectedGenerator); err != nil {
		return i18n.RetranslationExportOptions{}, false, err
	}
	if *glossaryStale && !*allowReexport {
		return i18n.RetranslationExportOptions{}, false, fmt.Errorf("--glossary-stale requires --allow-reexport")
	}
	if *glossaryStale && (*previousSnapshotID != "" || *surfaceReopenID != "") {
		return i18n.RetranslationExportOptions{}, false, fmt.Errorf("--glossary-stale cannot be combined with --previous-snapshot-id or --surface-reopen-id")
	}
	if *allowReexport && *previousSnapshotID == "" && !*glossaryStale {
		return i18n.RetranslationExportOptions{}, false, fmt.Errorf("--allow-reexport revision mode requires --previous-snapshot-id")
	}
	return i18n.RetranslationExportOptions{
		Locale: *locale, BatchID: *batchID, Generator: selectedGenerator,
		UnitIDs: unitIDs, UnitKind: i18n.UnitKind(*unitKind), Limit: *limit, CompleteInitial: *limit == 0,
		RepresentationBridgeID: *bridgeID, AllowReexport: *allowReexport, PreviousSnapshotID: *previousSnapshotID, SurfaceReopenID: *surfaceReopenID, GlossaryStale: *glossaryStale,
	}, *jsonOutput, nil
}

func initializeLocaleStatusCommand(root string, catalog *i18n.Catalog, args []string) (string, *i18n.StatusInitializationResult, error) {
	fs := flag.NewFlagSet("status init", flag.ContinueOnError)
	locale := fs.String("locale", "", "locale")
	if err := fs.Parse(args); err != nil {
		return "", nil, err
	}
	if *locale == "" {
		return "", nil, fmt.Errorf("--locale is required")
	}
	if fs.NArg() != 0 {
		return "", nil, fmt.Errorf("unexpected status init arguments: %s", strings.Join(fs.Args(), " "))
	}
	result, err := i18n.InitializeLocaleStatus(root, *locale, catalog)
	if err != nil {
		return "", nil, err
	}
	return *locale, result, nil
}

func previewCandidate(root string, catalog *i18n.Catalog, args []string) error {
	options, err := parsePreviewOptions(args)
	if err != nil {
		return err
	}
	if !previewRequiresLocaleSurfaceReviewAGate(options) {
		tempRoot := filepath.Join(os.TempDir(), "go-tour-i18n-preview", options.Locale, strings.ReplaceAll(options.ID, "/", "-"))
		preview, err := i18n.BuildCandidatePreview(root, catalog, options.ID, options.Locale, tempRoot)
		if err != nil {
			return err
		}
		fmt.Printf("preview URL: http://%s/tour/%s\n", options.HTTPAddr, options.ID)
		fmt.Printf("temporary content: %s\n", preview.ContentDir)
		command := exec.Command("go", "run", "./tour", "-http", options.HTTPAddr, "-openbrowser=false", "-content", preview.ContentDir, "-locale", options.Locale)
		command.Dir = root
		command.Stdout = os.Stdout
		command.Stderr = os.Stderr
		command.Stdin = os.Stdin
		return command.Run()
	}
	if err := requireFullLocalePreviewGate(root, catalog, options.Locale); err != nil {
		return err
	}

	tempRoot, err := os.MkdirTemp("", "go-tour-i18n-preview-"+strings.ReplaceAll(options.Locale, "/", "-")+"-")
	if err != nil {
		return fmt.Errorf("create preview directory: %w", err)
	}
	defer os.RemoveAll(tempRoot)
	projection, err := i18n.BuildLocaleProjection(root, catalog, options.Locale, tempRoot)
	if err != nil {
		_ = os.RemoveAll(tempRoot)
		return err
	}
	handler, err := newFullLocalePreviewHandler(root, projection.ContentDir, projection.Locale)
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", options.HTTPAddr)
	if err != nil {
		return err
	}
	defer listener.Close()
	fmt.Printf("local complete preview URL: http://%s/\n", listener.Addr())
	fmt.Printf("projection: locale=%s ready=%d pending=%d blocked=%d pages=%d articles=%d\n",
		projection.Locale, projection.Ready, projection.Pending, projection.Blocked, projection.PageCount, projection.ArticleCount)
	fmt.Printf("temporary content: %s\n", projection.ContentDir)
	return (&http.Server{Handler: handler}).Serve(listener)
}

func requireFullLocalePreviewGate(root string, catalog *i18n.Catalog, locale string) error {
	if err := requireLocaleInitializationComplete(root, locale); err != nil {
		return err
	}
	return i18n.RequireCurrentLocaleSurfaceReviewA(root, locale, catalog)
}

func previewRequiresLocaleSurfaceReviewAGate(options previewOptions) bool { return options.ID == "" }

type previewOptions struct {
	Locale   string
	ID       string
	HTTPAddr string
}

func parsePreviewOptions(args []string) (previewOptions, error) {
	fs := flag.NewFlagSet("preview", flag.ContinueOnError)
	locale := fs.String("locale", "", "candidate locale")
	id := fs.String("id", "", "persistent page_id")
	httpAddr := fs.String("http", "127.0.0.1:3999", "preview host:port")
	if err := fs.Parse(args); err != nil {
		return previewOptions{}, err
	}
	if *locale == "" {
		return previewOptions{}, fmt.Errorf("--locale is required")
	}
	if fs.NArg() != 0 {
		return previewOptions{}, fmt.Errorf("unexpected preview arguments: %s", strings.Join(fs.Args(), " "))
	}
	return previewOptions{Locale: *locale, ID: *id, HTTPAddr: *httpAddr}, nil
}

func buildLocale(root string, catalog *i18n.Catalog, args []string) error {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	locale := fs.String("locale", "", "locale")
	output := fs.String("output", "", "projection output directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *locale == "" {
		return fmt.Errorf("--locale is required")
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected build arguments: %s", strings.Join(fs.Args(), " "))
	}
	if err := requireLocaleInitializationComplete(root, *locale); err != nil {
		return err
	}
	outputRoot := *output
	automatic := false
	if outputRoot == "" {
		var err error
		outputRoot, err = os.MkdirTemp("", "go-tour-i18n-build-"+strings.ReplaceAll(*locale, "/", "-")+"-")
		if err != nil {
			return fmt.Errorf("create build directory: %w", err)
		}
		automatic = true
	}
	projection, _, err := buildReleaseContent(root, catalog, *locale, outputRoot)
	if err != nil {
		if automatic {
			_ = os.RemoveAll(outputRoot)
		}
		return err
	}
	fmt.Printf("locale projection: %s\n", projection.Root)
	fmt.Printf("Tour content: %s\n", projection.ContentDir)
	fmt.Printf("locale=%s ready=%d pending=%d blocked=%d pages=%d articles=%d\n",
		projection.Locale, projection.Ready, projection.Pending, projection.Blocked, projection.PageCount, projection.ArticleCount)
	return nil
}

func loadProjectEnv(root string) error {
	path := filepath.Join(root, ".env")
	values, err := godotenv.Read(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("load project .env: %w", err)
	}
	for key, value := range values {
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("load project .env variable %q: %w", key, err)
		}
	}
	return nil
}

func printJSON(value any) error {
	return writeJSON(os.Stdout, value)
}

func writeJSON(w io.Writer, value any) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func printRetranslationExportSummary(result *i18n.RetranslationExportResult) {
	fmt.Printf("重译导出：PASS\n")
	fmt.Printf("batch_id: %s\nlocale: %s\nunit_kind: %s\nunit_count: %d\nbatch_path: %s\n",
		result.BatchID, result.Locale, result.UnitKind, result.UnitCount, result.BatchPath)
}

var errRetranslationProcessFailed = errors.New("retranslation process completed with restore or validation failures")

func writeRetranslationProcessOutput(w io.Writer, result *i18n.RetranslationProcessResult, jsonOutput bool) error {
	failed := result.RestoreFailed != 0 || result.ValidationFailed != 0
	if jsonOutput {
		if err := writeJSON(w, result); err != nil {
			return err
		}
		if failed {
			return errRetranslationProcessFailed
		}
		return nil
	}
	overall := "PASS"
	if failed {
		overall = "FAILED"
	}
	fmt.Fprintf(w, "重译处理：%s\n", overall)
	fmt.Fprintf(w, "batch_id: %s\nlocale: %s\nunit_count: %d\nrestore_passed: %d\nrestore_failed: %d\nvalidation_passed: %d\nvalidation_failed: %d\n",
		result.BatchID, result.Locale, result.UnitCount, result.RestorePassed, result.RestoreFailed, result.ValidationPassed, result.ValidationFailed)
	for _, unit := range result.Units {
		if unit.Status == "passed" {
			continue
		}
		fmt.Fprintf(w, "失败 Unit：unit_id=%s status=%s validation_path=%s", unit.UnitID, unit.Status, unit.ValidationPath)
		if unit.CandidatePath != "" {
			fmt.Fprintf(w, " candidate_path=%s", unit.CandidatePath)
		}
		if unit.Error != "" {
			fmt.Fprintf(w, " reason=%q", unit.Error)
		}
		fmt.Fprintln(w)
	}
	if failed {
		return errRetranslationProcessFailed
	}
	return nil
}

func writeRetranslationRetryOutput(w io.Writer, result *i18n.RetranslationProcessResult, unitID string, jsonOutput bool) error {
	if jsonOutput {
		return writeJSON(w, result)
	}
	var target *i18n.RetranslationUnitResult
	for i := range result.Units {
		if result.Units[i].UnitID == unitID {
			target = &result.Units[i]
			break
		}
	}
	if target == nil {
		return fmt.Errorf("retry result does not contain translation unit %q", unitID)
	}
	overall := "PASS"
	if target.Status != "passed" {
		overall = "FAILED"
	}
	fmt.Fprintf(w, "重译重试：%s\n", overall)
	fmt.Fprintf(w, "batch_id: %s\nlocale: %s\nunit_id: %s\nattempt: %d\nstatus: %s\n", result.BatchID, result.Locale, target.UnitID, result.RetryAttempt, target.Status)
	fmt.Fprintf(w, "unit_count: %d\nrestore_passed: %d\nrestore_failed: %d\nvalidation_passed: %d\nvalidation_failed: %d\n",
		result.UnitCount, result.RestorePassed, result.RestoreFailed, result.ValidationPassed, result.ValidationFailed)
	if target.Status == "passed" {
		return nil
	}
	fmt.Fprintf(w, "失败 Unit：unit_id=%s status=%s validation_path=%s", target.UnitID, target.Status, target.ValidationPath)
	if target.CandidatePath != "" {
		fmt.Fprintf(w, " candidate_path=%s", target.CandidatePath)
	}
	if target.Error != "" {
		fmt.Fprintf(w, " reason=%q", target.Error)
	}
	fmt.Fprintln(w)
	return nil
}

func writeRetranslationRevalidationOutput(w io.Writer, result *i18n.RetranslationRevalidationResult, jsonOutput bool) error {
	if jsonOutput {
		if err := writeJSON(w, result); err != nil {
			return err
		}
		if result.Status != "passed" {
			return errRetranslationProcessFailed
		}
		return nil
	}
	overall := "PASS"
	if result.Status != "passed" {
		overall = "FAILED"
	}
	fmt.Fprintf(w, "重译重新验证：%s\n", overall)
	fmt.Fprintf(w, "batch_id: %s\nlocale: %s\nunit_id: %s\nattempt: %d\nrevalidation: %d\nprevious_status: %s\nstatus: %s\n", result.BatchID, result.Locale, result.UnitID, result.Attempt, result.Revalidation, result.PreviousStatus, result.Status)
	fmt.Fprintf(w, "history_path: %s\nvalidation_path: %s\nresult_path: %s\nvalidation_passed: %d\nvalidation_failed: %d\n", result.HistoryPath, result.ValidationPath, result.ResultPath, result.ValidationPassed, result.ValidationFailed)
	fmt.Fprintf(w, "restore_passed: %d\nrestore_failed: %d\n", result.RestorePassed, result.RestoreFailed)
	if result.ResultHistoryPath != "" {
		fmt.Fprintf(w, "result_history_path: %s\n", result.ResultHistoryPath)
	}
	if result.Error != "" {
		fmt.Fprintf(w, "reason: %q\n", result.Error)
	}
	if result.Status != "passed" {
		return errRetranslationProcessFailed
	}
	return nil
}

func writeRetranslationPromotionOutput(w io.Writer, plan *i18n.RetranslationPromotionPlan, applied, jsonOutput bool) error {
	if jsonOutput {
		return writeJSON(w, plan)
	}
	status := "READY"
	mode := "dry-run"
	if applied {
		status = "APPLIED"
		mode = "apply"
	} else if !plan.CanApply {
		status = "BLOCKED"
	}
	fmt.Fprintf(w, "重译提升：%s\n", status)
	fmt.Fprintf(w, "locale: %s\nmode: %s\nunit_count: %d（%d Page，%d Example）\n", plan.Locale, mode, plan.UnitCount, plan.PageCount, plan.ExampleCount)
	if plan.ReviewApprovedCount != 0 || len(plan.MissingReview) != 0 || len(plan.RejectedReview) != 0 || len(plan.InvalidReview) != 0 {
		fmt.Fprintf(w, "legacy_review_approved_count: %d\n", plan.ReviewApprovedCount)
	}
	fmt.Fprintf(w, "changed: %d\nunchanged: %d\neof_normalized: %d\ncan_apply: %t\n",
		plan.ChangedCount, plan.UnchangedCount, plan.EOFNormalizedCount, plan.CanApply)
	if applied {
		fmt.Fprintln(w, "applied: true")
		return nil
	}
	if plan.CanApply {
		fmt.Fprintln(w, "下一步：添加 --apply 应用此 promotion plan。")
		return nil
	}
	writePromotionFailures := func(label string, values []string) {
		if len(values) == 0 {
			return
		}
		fmt.Fprintf(w, "%s (%d):\n", label, len(values))
		for _, value := range values {
			fmt.Fprintf(w, "- %s\n", value)
		}
	}
	writePromotionFailures("missing_evidence", plan.MissingEvidence)
	writePromotionFailures("legacy_missing_review", plan.MissingReview)
	writePromotionFailures("legacy_rejected_review", plan.RejectedReview)
	writePromotionFailures("legacy_invalid_review", plan.InvalidReview)
	return nil
}

func printQualityCheckScopeSummary(scope *i18n.QualityCheckScope) {
	fmt.Printf("Quality Check scope：locale=%s snapshot=%s total=%d current=%d carry_forward=%d pending=%d A/B/C/D=%d/%d/%d/%d ready_for_finalization=%t\n",
		scope.Locale, scope.SnapshotID, scope.UnitCount, scope.CurrentResultCount, scope.CarryForwardCount,
		scope.PendingCount, scope.ACount, scope.BCount, scope.CCount, scope.DCount, scope.ReadyForFinalization)
	printQualityCheckPending(scope.Pending)
}

func printQualityCheckPending(units []i18n.QualityCheckScopeUnit) {
	limit := i18n.DefaultQualityCheckBatchLimit
	if len(units) < limit {
		limit = len(units)
	}
	if limit > 0 {
		for i := 1; i < limit; i++ {
			if units[i].UnitKind != units[0].UnitKind {
				limit = i
				break
			}
		}
	}
	for _, unit := range units[:limit] {
		fmt.Printf("pending: index=%d unit_id=%s unit_kind=%s batch_id=%s reason=%s action=%s\n",
			unit.Index, unit.UnitID, unit.UnitKind, unit.BatchID, unit.Reason, unit.RequiredAction)
	}
	if len(units) > limit {
		fmt.Printf("其余 pending Unit：%d；使用 --json 获取完整列表。\n", len(units)-limit)
	}
}

func printRetranslationReviewScopeSummary(scope *i18n.RetranslationReviewScope) {
	fmt.Printf("Final Review scope：locale=%s snapshot=%s total=%d reusable=%d pending=%d\n",
		scope.Locale, scope.SnapshotID, scope.UnitCount, scope.ReusableCount, scope.PendingCount)
	limit := i18n.DefaultRetranslationReviewBatchLimit
	if len(scope.Pending) < limit {
		limit = len(scope.Pending)
	}
	if limit > 0 {
		for i := 1; i < limit; i++ {
			if scope.Pending[i].UnitKind != scope.Pending[0].UnitKind {
				limit = i
				break
			}
		}
	}
	for _, unit := range scope.Pending[:limit] {
		fmt.Printf("pending: index=%d unit_id=%s unit_kind=%s batch_id=%s reason=%s action=%s\n",
			unit.Index, unit.UnitID, unit.UnitKind, unit.BatchID, unit.Reason, unit.RequiredAction)
	}
	if len(scope.Pending) > limit {
		fmt.Printf("其余 pending Unit：%d；使用 --json 获取完整列表。\n", len(scope.Pending)-limit)
	}
}

func printPreview(root, sourceRoot string, next *i18n.Catalog, report *i18n.PreviewReport) {
	fmt.Printf("catalog baseline: %s/data/tour-pages.tsv\n", root)
	fmt.Printf("source root: %s\n", sourceRoot)
	fmt.Printf("published pages: %d\n", len(next.Pages))
	fmt.Printf("conditional source records: %d\n", len(next.Conditional))
	fmt.Printf("example source records: %d\n", len(next.Examples))
	fmt.Println("Page:")
	for _, kind := range i18n.ChangeKinds {
		fmt.Printf("%s: %d\n", kind, report.Count(kind))
	}
	fmt.Println("Example:")
	for _, kind := range []i18n.ChangeKind{i18n.Unchanged, i18n.ContentChanged, i18n.Added, i18n.Removed} {
		fmt.Printf("%s: %d\n", kind, report.ExampleCount(kind))
	}
	for _, kind := range i18n.ChangeKinds {
		fmt.Printf("conditional %s: %d\n", kind, report.ConditionalCount(kind))
	}
	for _, change := range append(append([]i18n.PageChange(nil), report.Changes...), report.ConditionalChanges...) {
		if change.Kind == i18n.Unchanged {
			continue
		}
		fmt.Printf("detail: kind=%s page_id=%q old=%s:%d %s %q %s new=%s:%d %s %q %s reason=%q\n",
			change.Kind, change.PageID,
			change.OldArticle, change.OldSectionNumber, change.OldRoute, change.OldSourceTitle, change.OldSourceSHA256,
			change.NewArticle, change.NewSectionNumber, change.NewRoute, change.NewSourceTitle, change.NewSourceSHA256,
			change.Reason)
	}
	for _, change := range report.ExampleChanges {
		if change.Kind == i18n.Unchanged {
			continue
		}
		translation := "upstream drift only; not in translation workflow"
		if change.NewEligibleTranslation {
			translation = "eligible translation example; retranslation may be required"
		}
		fmt.Printf("example detail: kind=%s example_path=%q old_sha256=%s old_eligible=%t new_sha256=%s new_eligible=%t classification_changed=%t reason=%q action=%q\n",
			change.Kind, change.ExamplePath, change.OldSourceSHA256, change.OldEligibleTranslation,
			change.NewSourceSHA256, change.NewEligibleTranslation, change.ClassificationChanged, change.Reason, translation)
	}
	fmt.Printf("safe for catalog write: %t\n", report.SafeForCatalogWrite())
	fmt.Printf("manual mapping required: %t\n", report.NeedsManualMapping())
}

func exportPage(root string, catalog *i18n.Catalog, args []string) error {
	fs := flag.NewFlagSet("page export", flag.ContinueOnError)
	id := fs.String("id", "", "page id")
	output := fs.String("output", "", "output path or -")
	force := fs.Bool("force", false, "overwrite output")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *id == "" || *output == "" {
		return fmt.Errorf("--id and --output are required")
	}
	page, err := catalog.Page(*id)
	if err != nil {
		return err
	}
	if *output == "-" {
		_, err = os.Stdout.Write(page.Source)
		return err
	}
	if !*force {
		if _, err := os.Stat(*output); err == nil {
			return fmt.Errorf("output %s already exists (use --force)", *output)
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	if err := os.WriteFile(*output, page.Source, 0644); err != nil {
		return err
	}
	data, err := os.ReadFile(*output)
	if err != nil {
		return err
	}
	if !bytes.Equal(data, page.Source) {
		return fmt.Errorf("export verification failed")
	}
	fmt.Printf("exported %s to %s sha256=%s\n", *id, *output, page.SourceSHA256)
	return nil
}
