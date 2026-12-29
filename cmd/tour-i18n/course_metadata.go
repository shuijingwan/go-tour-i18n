package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
)

func assembleCourseMetadata(root string, catalog *i18n.Catalog, args []string) error {
	fs := flag.NewFlagSet("course-metadata assemble", flag.ContinueOnError)
	locale := fs.String("locale", "", "target locale")
	descriptionsPath := fs.String("descriptions", "", "strict page_id and description JSON input")
	provider := fs.String("provider", "", "generation provider provenance")
	model := fs.String("model", "", "generation model provenance")
	generatedAt := fs.String("generated-at", "", "generation time (RFC 3339 UTC)")
	schemaVersion := fs.Int("schema-version", i18n.CourseMetadataSchemaVersion, "formal course metadata schema version")
	output := fs.String("output", "", "assembled formal metadata output path")
	if err := parseStageOrRecordFlags(fs, args); err != nil {
		return err
	}
	if *locale == "" || *descriptionsPath == "" || *provider == "" || *model == "" || *generatedAt == "" || *output == "" {
		return fmt.Errorf("--locale, --descriptions, --provider, --model, --generated-at, and --output are required")
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected course-metadata assemble arguments: %s", strings.Join(fs.Args(), " "))
	}
	descriptions, err := readRegularBundleFile(*descriptionsPath)
	if err != nil {
		return fmt.Errorf("read course descriptions: %w", err)
	}
	_, prior, err := courseOutputScope(root, *descriptionsPath, *output, filepath.Join("locales", *locale, "course-metadata.json"))
	if err != nil {
		return err
	}
	assembled, err := i18n.AssembleCourseMetadata(root, catalog, i18n.CourseMetadataAssemblyOptions{
		SchemaVersion: *schemaVersion, Locale: *locale, Provider: *provider, Model: *model, GeneratedAt: *generatedAt, Descriptions: descriptions,
	})
	if err != nil {
		return err
	}
	if prior != nil && *prior != "" {
		if _, err := i18n.CourseAssemblyBase(root, *locale, catalog, *schemaVersion, *prior, true); err != nil {
			return err
		}
	}
	if err := writeCourseMetadataCAS(*output, assembled, prior); err != nil {
		return err
	}
	fmt.Printf("assembled course metadata: %s (locale=%s schema_version=%d pages=%d)\n", *output, *locale, *schemaVersion, len(catalog.Pages))
	return nil
}

func refreshCourseMetadata(root string, catalog *i18n.Catalog, args []string) error {
	fs := flag.NewFlagSet("course-metadata refresh", flag.ContinueOnError)
	locale := fs.String("locale", "", "target locale")
	descriptionsPath := fs.String("descriptions", "", "strict stale page_id and description JSON input")
	provider := fs.String("provider", "", "generation provider provenance for stale Pages")
	model := fs.String("model", "", "generation model provenance for stale Pages")
	generatedAt := fs.String("generated-at", "", "generation time for stale Pages (RFC 3339 UTC)")
	schemaVersion := fs.Int("schema-version", 0, "required base schema version (defaults to the base asset version)")
	output := fs.String("output", "", "refreshed formal metadata output path")
	if err := parseStageOrRecordFlags(fs, args); err != nil {
		return err
	}
	if *locale == "" || *descriptionsPath == "" || *provider == "" || *model == "" || *generatedAt == "" || *output == "" {
		return fmt.Errorf("--locale, --descriptions, --provider, --model, --generated-at, and --output are required")
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected course-metadata refresh arguments: %s", strings.Join(fs.Args(), " "))
	}
	descriptions, err := readRegularBundleFile(*descriptionsPath)
	if err != nil {
		return fmt.Errorf("read course refresh descriptions: %w", err)
	}
	options := i18n.CourseMetadataRefreshOptions{
		SchemaVersion: *schemaVersion, Locale: *locale, Provider: *provider, Model: *model, GeneratedAt: *generatedAt, Descriptions: descriptions,
	}
	canonical, prior, err := courseOutputScope(root, *descriptionsPath, *output, filepath.Join("locales", *locale, "course-metadata.json"))
	if err != nil {
		return err
	}
	if canonical {
		// Native receipts may consume a closure predating reviewed Site
		// activation. Only its representation-owned proof can restore that SHA.
		sitecontent.AttachIntegratedSurfaceAuthority(catalog)
		if _, err := sitecontent.AttachSourceSuccessorHistory(root, catalog); err != nil {
			return err
		}
		_, stale, err := i18n.ApplyCourseMetadataRefresh(root, catalog, options)
		if err != nil {
			return err
		}
		fmt.Printf("refreshed course metadata: %s (locale=%s stale_pages=%d: %s)\n", *output, *locale, len(stale), strings.Join(stale, ", "))
		return nil
	}
	refreshed, stale, err := i18n.RefreshCourseMetadata(root, catalog, options)
	if err != nil {
		return err
	}
	if err := writeCourseMetadataCAS(*output, refreshed, prior); err != nil {
		return err
	}
	fmt.Printf("refreshed course metadata: %s (locale=%s stale_pages=%d: %s)\n", *output, *locale, len(stale), strings.Join(stale, ", "))
	return nil
}

func recoverCourseMetadataHistory(root string, catalog *i18n.Catalog, args []string) error {
	fs := flag.NewFlagSet("course-metadata recover-history", flag.ContinueOnError)
	locale := fs.String("locale", "", "target locale")
	input := fs.String("input", "", "explicit exact historical metadata source (never inferred from Git)")
	apply := fs.Bool("apply", false, "save immutable archive and historical recovery authority")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *locale == "" || *input == "" || fs.NArg() != 0 {
		return fmt.Errorf("--locale and --input are required")
	}
	path, err := filepath.Abs(*input)
	if err != nil {
		return err
	}
	// Reject symlink components, including outside-repository supplied sources.
	for p := path; ; p = filepath.Dir(p) {
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlink recovery source")
		}
		if p == filepath.Dir(p) {
			break
		}
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("recovery source must be a regular file")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	sitecontent.AttachIntegratedSurfaceAuthority(catalog)
	e, evidence, err := i18n.RecoverCourseMetadataHistory(root, catalog, *locale, b, *apply)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(struct {
		Applied  bool                      `json:"applied"`
		Path     string                    `json:"evidence_path"`
		Evidence *i18n.CourseSEOTransition `json:"evidence"`
	}{*apply, evidence, e})
}

func reviseCourseMetadata(root string, catalog *i18n.Catalog, args []string) error {
	fs := flag.NewFlagSet("course-metadata revise", flag.ContinueOnError)
	locale := fs.String("locale", "", "target locale")
	descriptionsPath := fs.String("descriptions", "", "strict revised page_id and description JSON input")
	provider := fs.String("provider", "", "generation provider provenance for revised Pages")
	model := fs.String("model", "", "generation model provenance for revised Pages")
	generatedAt := fs.String("generated-at", "", "generation time for revised Pages (RFC 3339 UTC)")
	schemaVersion := fs.Int("schema-version", 0, "required base schema version (defaults to the base asset version)")
	output := fs.String("output", "", "revised formal metadata output path")
	if err := parseStageOrRecordFlags(fs, args); err != nil {
		return err
	}
	if *locale == "" || *descriptionsPath == "" || *provider == "" || *model == "" || *generatedAt == "" || *output == "" {
		return fmt.Errorf("--locale, --descriptions, --provider, --model, --generated-at, and --output are required")
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected course-metadata revise arguments: %s", strings.Join(fs.Args(), " "))
	}
	descriptions, err := readRegularBundleFile(*descriptionsPath)
	if err != nil {
		return fmt.Errorf("read course revision descriptions: %w", err)
	}
	_, prior, err := courseOutputScope(root, *descriptionsPath, *output, filepath.Join("locales", *locale, "course-metadata.json"))
	if err != nil {
		return err
	}
	revisedData, revised, err := i18n.ReviseCourseMetadata(root, catalog, i18n.CourseMetadataRevisionOptions{
		SchemaVersion: *schemaVersion, Locale: *locale, Provider: *provider, Model: *model, GeneratedAt: *generatedAt, Descriptions: descriptions,
	})
	if err != nil {
		return err
	}
	if err := writeCourseMetadataCAS(*output, revisedData, prior); err != nil {
		return err
	}
	fmt.Printf("revised course metadata: %s (locale=%s revised_pages=%d: %s)\n", *output, *locale, len(revised), strings.Join(revised, ", "))
	return nil
}

func courseMetadataSourceCommand(root string, catalog *i18n.Catalog, args []string) error {
	const usage = "usage: course-metadata source <inputs|assemble|revise|check|review-record|review-check> [flags]"
	if len(args) == 0 {
		return fmt.Errorf("%s", usage)
	}
	path := i18n.PackageSEOSourcePath(catalog)
	native := path == filepath.ToSlash(i18n.CourseSourceDescriptionsPath(""))
	switch args[0] {
	case "revise":
		if !native {
			return fmt.Errorf("source revise requires the native Tour Catalog")
		}
		return reviseCourseSource(root, args[1:])
	case "inputs":
		var pages repeatedStrings
		fs := flag.NewFlagSet("course-metadata source inputs", flag.ContinueOnError)
		fs.Var(&pages, "page-id", "Coordinator-authorized quality revision Page ID (repeatable)")
		if err := parseStageOrRecordFlags(fs, args[1:]); err != nil {
			return fmt.Errorf("usage: course-metadata source inputs [--page-id <id> ...]: %w", err)
		}
		if !native || fs.NArg() != 0 || len(args) > 1 && len(pages) == 0 {
			return fmt.Errorf("usage: course-metadata source inputs [--page-id <id> ...]")
		}
		if len(pages) > 0 {
			sha, err := courseOutputIdentity(i18n.CourseSourceDescriptionsPath(root))
			if err != nil {
				return err
			}
			registered, err := sitecontent.NativeCourseRevisionInputs(root, *sha)
			if err != nil {
				return err
			}
			plan, err := registered.QualityInputs(pages)
			if err != nil {
				return err
			}
			return printJSON(plan)
		}
		plan, err := sitecontent.NativeCourseSourceInputs(root)
		if err != nil {
			return err
		}
		return printJSON(plan)
	case "assemble":
		fs := flag.NewFlagSet("course-metadata source assemble", flag.ContinueOnError)
		descriptionsPath := fs.String("descriptions", "", "strict page_id and canonical English description JSON input")
		provider := fs.String("provider", "", "generation provider provenance")
		model := fs.String("model", "", "generation model provenance")
		generatedAt := fs.String("generated-at", "", "generation time (RFC 3339 UTC)")
		output := fs.String("output", "", "canonical source-description output path")
		baseSHA := fs.String("prior-sha256", "", "registered native source asset SHA from source inputs")
		catalogSHA := fs.String("catalog-source-sha256", "", "current native Page source identity from source inputs")
		if err := parseStageOrRecordFlags(fs, args[1:]); err != nil {
			return err
		}
		if *descriptionsPath == "" || *provider == "" || *model == "" || *generatedAt == "" || *output == "" || fs.NArg() != 0 {
			return fmt.Errorf("usage: course-metadata source assemble --descriptions <descriptions.json> --provider <provider> --model <model> --generated-at <RFC3339-UTC> --output <output>")
		}
		incremental := false
		fs.Visit(func(f *flag.Flag) {
			if f.Name == "prior-sha256" || f.Name == "catalog-source-sha256" {
				incremental = true
			}
		})
		if incremental && (!native || *output != path || !filepath.IsAbs(*descriptionsPath) || *baseSHA == "" || *catalogSHA == "") {
			return fmt.Errorf("incremental course source assembly requires both SHA pins, absolute --descriptions and exact repository-relative native output")
		}
		descriptions, err := readRegularBundleFile(*descriptionsPath)
		if err != nil {
			return fmt.Errorf("read course source descriptions: %w", err)
		}
		canonical, prior, err := courseOutputScope(root, *descriptionsPath, *output, path)
		if err != nil {
			return err
		}
		options := i18n.CourseSourceDescriptionAssemblyOptions{Provider: *provider, Model: *model, GeneratedAt: *generatedAt, Descriptions: descriptions}
		var data []byte
		if incremental {
			if !canonical || prior == nil || *prior != *baseSHA {
				return fmt.Errorf("course source predecessor SHA mismatch")
			}
			plan, err := sitecontent.NativeCourseSourceInputs(root)
			if err != nil {
				return err
			}
			if plan.PriorSHA256 != *baseSHA || plan.CatalogSourceSHA256 != *catalogSHA {
				return fmt.Errorf("course source inputs changed since selection")
			}
			data, err = plan.Assemble(options)
			if err != nil {
				return err
			}
			current, err := sitecontent.NativeCourseSourceInputs(root)
			if err != nil {
				return err
			}
			candidate, err := readRegularBundleFile(*descriptionsPath)
			if err != nil || !bytes.Equal(candidate, descriptions) || current.PriorSHA256 != *baseSHA ||
				current.CatalogSourceSHA256 != *catalogSHA || current.ReviewSHA256 != plan.ReviewSHA256 {
				return fmt.Errorf("course source inputs changed before installation")
			}
		} else {
			data, err = i18n.AssembleCourseSourceDescriptions(catalog, options)
		}
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(*output), 0755); err != nil {
			return fmt.Errorf("create course source-description output directory: %w", err)
		}
		if err := writeCourseMetadataCAS(*output, data, prior); err != nil {
			return err
		}
		fmt.Printf("assembled canonical English course source descriptions: %s (pages=%d)\n", *output, len(catalog.Pages))
		return nil
	case "check":
		if len(args) != 1 {
			return fmt.Errorf("usage: course-metadata source check")
		}
		asset, err := i18n.LoadCourseSourceDescriptions(root, catalog)
		if err != nil {
			return err
		}
		fmt.Printf("canonical English course source descriptions: PASS (pages=%d)\n", len(asset.Pages))
		return nil
	case "review-record":
		fs := flag.NewFlagSet("course-metadata source review-record", flag.ContinueOnError)
		reviewID := fs.String("review-id", "", "review identity")
		reviewer := fs.String("reviewer", "", "human reviewer")
		if err := parseStageOrRecordFlags(fs, args[1:]); err != nil {
			return err
		}
		if *reviewID == "" || *reviewer == "" || fs.NArg() != 0 {
			return fmt.Errorf("usage: course-metadata source review-record --review-id <review-id> --reviewer <reviewer>")
		}
		data, path, err := i18n.BuildCourseSourceDescriptionReviewGate(root, *reviewID, *reviewer, catalog)
		if err != nil {
			return err
		}
		if err := checkCourseOutputPath(path); err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return fmt.Errorf("create course source-description review directory: %w", err)
		}
		if err := writeCourseMetadataCAS(path, data, new(string)); err != nil {
			return err
		}
		fmt.Printf("canonical English course source-description review gate recorded: review_id=%s reviewer=%s path=%s\n", *reviewID, *reviewer, path)
		return nil
	case "review-check":
		if len(args) != 1 {
			return fmt.Errorf("usage: course-metadata source review-check")
		}
		identity, err := i18n.RequireCurrentCourseSourceDescriptionReview(root, catalog)
		if err != nil {
			return err
		}
		fmt.Printf("canonical English course source-description review gate: PASS (authority_sha256=%s)\n", identity)
		return nil
	default:
		return fmt.Errorf("%s", usage)
	}
}

func reviseCourseSource(root string, args []string) error {
	fs := flag.NewFlagSet("course-metadata source revise", flag.ContinueOnError)
	var o i18n.CourseSourceRevisionOptions
	var pages repeatedStrings
	fs.Var(&pages, "page-id", "Coordinator-authorized Page ID (repeatable)")
	registered := fs.String("registered-sha256", "", "reviewed source file SHA at HEAD")
	fs.StringVar(&o.PriorSHA256, "prior-sha256", "", "installed failed asset SHA")
	fs.StringVar(&o.CatalogSourceSHA256, "catalog-source-sha256", "", "current Page Catalog identity")
	fs.StringVar(&o.RegisteredReviewSHA256, "registered-review-sha256", "", "registered English review authority for quality revision")
	fs.StringVar(&o.CorpusSHA256, "corpus-sha256", "", "registered corpus file SHA for quality revision")
	finding := fs.String("finding", "", "absolute path to the original quality report")
	findingSHA := fs.String("finding-sha256", "", "original quality report SHA")
	fs.StringVar(&o.ReviewID, "review-id", "", "failed full review ID")
	fs.StringVar(&o.Reviewer, "reviewer", "", "failed review identity")
	fs.StringVar(&o.EvidenceSHA256, "review-sha256", "", "failed Markdown file SHA")
	input := fs.String("descriptions", "", "absolute external replacement JSON")
	fs.StringVar(&o.DescriptionsSHA256, "descriptions-sha256", "", "exact generation input file SHA")
	fs.StringVar(&o.Provider, "provider", "", "generation provider")
	fs.StringVar(&o.Model, "model", "", "generation model")
	fs.StringVar(&o.GeneratedAt, "generated-at", "", "generation time (RFC 3339 UTC)")
	if err := parseStageOrRecordFlags(fs, args); err != nil {
		return err
	}
	if fs.NArg() != 0 || len(pages) == 0 || o.Provider == "" || o.Model == "" || o.GeneratedAt == "" {
		return fmt.Errorf("source revise requires explicit pages and generation provenance, without positional arguments")
	}
	// Reject even explicitly empty flags belonging to the other operation.
	var quality, failed bool
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "registered-review-sha256", "corpus-sha256", "finding", "finding-sha256":
			quality = true
		case "prior-sha256", "review-id", "reviewer", "review-sha256":
			failed = true
		}
	})
	pins := []string{*registered, o.CatalogSourceSHA256, o.DescriptionsSHA256}
	switch {
	case quality && !failed:
		if !filepath.IsAbs(*finding) || filepath.Clean(*finding) != *finding {
			return fmt.Errorf("registered revision requires a clean absolute --finding path")
		}
		pins = append(pins, o.RegisteredReviewSHA256, o.CorpusSHA256, *findingSHA)
		o.PriorSHA256 = *registered
	case failed && !quality && o.ReviewID != "" && o.Reviewer != "":
		pins = append(pins, o.PriorSHA256, o.EvidenceSHA256)
	default:
		return fmt.Errorf("source revise requires either registered quality inputs or a failed English review, never both")
	}
	for _, sha := range pins {
		if len(sha) != 64 || strings.Trim(sha, "0123456789abcdef") != "" {
			return fmt.Errorf("source revise requires all exact SHA-256 pins")
		}
	}
	rel, err := filepath.Rel(root, *input)
	if err != nil || !filepath.IsAbs(*input) || filepath.Clean(*input) != *input || filepath.IsLocal(rel) {
		return fmt.Errorf("source revise requires a clean absolute external --descriptions path")
	}
	o.PageIDs = pages
	output := i18n.CourseSourceDescriptionsPath(root)
	if err := checkCourseOutputPath(output); err != nil {
		return err
	}
	prepare := func() ([]byte, string, error) {
		b, err := readRegularBundleFile(*input)
		if err != nil {
			return nil, "", err
		}
		o.Descriptions = b
		if quality {
			// This report documents discovery only. It never supplies a gate
			// or the authorized set. Do not interpret its prose.
			report, err := readRegularBundleFile(*finding)
			if err != nil {
				return nil, "", err
			}
			if hashCommandBytes(report) != *findingSHA {
				return nil, "", fmt.Errorf("quality finding SHA mismatch")
			}
			if *findingSHA == o.DescriptionsSHA256 {
				return nil, "", fmt.Errorf("quality finding and generation output must be distinct")
			}
			if err := i18n.ValidateReviewerMarkdown(*finding, report); err != nil {
				return nil, "", err
			}
		}
		plan, err := sitecontent.NativeCourseRevisionInputs(root, *registered)
		if err != nil {
			return nil, "", err
		}
		data, err := plan.Revise(root, o)
		return data, plan.ReviewSHA256, err
	}
	data, authority, err := prepare()
	if err != nil {
		return err
	}
	current, currentAuthority, err := prepare()
	if err != nil {
		return err
	}
	if authority != currentAuthority || !bytes.Equal(data, current) {
		return fmt.Errorf("course source revision inputs changed before installation")
	}
	if err := writeCourseMetadataCAS(output, data, &o.PriorSHA256); err != nil {
		return err
	}
	if quality {
		fmt.Printf("revised registered English course source descriptions: revised=%d sha256=%s\n", len(pages), hashCommandBytes(data))
		return nil
	}
	fmt.Printf("revised canonical English course source descriptions: review_id=%s revised=%d sha256=%s\n", o.ReviewID, len(pages), hashCommandBytes(data))
	return nil
}

// A repository output is either the exact selected asset or a staging
// file. Check ancestors before classifying the path so a staging alias
// cannot overwrite a canonical file without its transaction.
func courseOutputScope(root, input, output, canonical string) (bool, *string, error) {
	if err := checkCourseOutputPath(output); err != nil {
		return false, nil, err
	}
	base, err := filepath.Abs(root)
	if err != nil {
		return false, nil, err
	}
	dest, err := filepath.Abs(output)
	if err != nil {
		return false, nil, err
	}
	src, err := filepath.Abs(input)
	if err != nil {
		return false, nil, err
	}
	if dest == src {
		return false, nil, fmt.Errorf("SEO descriptions must be separate from output")
	}
	relative, err := filepath.Rel(base, dest)
	if err != nil {
		return false, nil, err
	}
	if relative == filepath.FromSlash(canonical) {
		prior, err := courseOutputIdentity(dest)
		return true, prior, err
	}
	rootJSON := filepath.Base(relative) == relative && filepath.Ext(relative) == ".json"
	if rootJSON {
		// Repository roots also hold immutable plans and evidence. A loose
		// staging name may be created, never installed over existing bytes.
		return false, new(string), nil
	}
	if filepath.IsLocal(relative) && !strings.HasPrefix(filepath.ToSlash(relative), "tmp/") {
		return false, nil, fmt.Errorf("repository SEO output must be %s or a staging file (top-level JSON or tmp/)", canonical)
	}
	return false, nil, nil
}

func checkCourseOutputPath(output string) error {
	path, err := i18n.LocalTransportPath(output)
	if err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("unsafe SEO output path: %s", path)
	}
	return nil
}

func courseOutputIdentity(output string) (*string, error) {
	b, err := readRegularBundleFile(output)
	if os.IsNotExist(err) {
		return new(string), nil
	}
	if err != nil {
		return nil, err
	}
	sha := hashCommandBytes(b)
	return &sha, nil
}

func writeCourseMetadataAtomic(output string, data []byte) error {
	return writeCourseMetadataCAS(output, data, nil)
}

// nil is a replaceable staging file. Empty SHA requires an absent target,
// otherwise recheck the exact prior immediately before the atomic rename.
func writeCourseMetadataCAS(output string, data []byte, prior *string) (err error) {
	if strings.TrimSpace(output) == "" {
		return fmt.Errorf("course metadata output path is required")
	}
	output, err = filepath.Abs(output)
	if err != nil {
		return fmt.Errorf("resolve course metadata output: %w", err)
	}
	if err := checkCourseOutputPath(output); err != nil {
		return err
	}
	parent := filepath.Dir(output)
	info, err := os.Stat(parent)
	if err != nil {
		return fmt.Errorf("inspect course metadata output parent: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("course metadata output parent %q is not a directory", parent)
	}
	temporary, err := os.CreateTemp(parent, "."+filepath.Base(output)+".staging-")
	if err != nil {
		return fmt.Errorf("create course metadata staging file: %w", err)
	}
	temporaryPath := temporary.Name()
	defer func() {
		_ = temporary.Close()
		if err != nil {
			_ = os.Remove(temporaryPath)
		}
	}()
	if err = temporary.Chmod(0644); err != nil {
		return fmt.Errorf("set course metadata staging mode: %w", err)
	}
	if _, err = temporary.Write(data); err != nil {
		return fmt.Errorf("write course metadata staging file: %w", err)
	}
	if err = temporary.Sync(); err != nil {
		return fmt.Errorf("sync course metadata staging file: %w", err)
	}
	if err = temporary.Close(); err != nil {
		return fmt.Errorf("close course metadata staging file: %w", err)
	}
	if prior != nil {
		if *prior == "" {
			if err := os.Link(temporaryPath, output); err != nil {
				return fmt.Errorf("install new SEO file: %w", err)
			}
			return os.Remove(temporaryPath)
		}
		current, err := courseOutputIdentity(output)
		if err != nil || *current != *prior {
			return fmt.Errorf("SEO base changed before installation: %s", output)
		}
	}
	if err = os.Rename(temporaryPath, output); err != nil {
		return fmt.Errorf("install course metadata output: %w", err)
	}
	return nil
}
