package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/releasecontract"
)

type sealedBuildInput struct {
	Path, Identity string
}

type publishBatchOptions struct {
	Builds     map[string]sealedBuildInput
	OutputRoot string
	Locales    []string
	JSON       bool
}

type publishBatchRelease struct {
	InputBuildSHA256 string `json:"input_build_sha256,omitempty"`
	Locale           string `json:"locale"`
	PublishedAt      string `json:"published_at"`
	ReleaseDir       string `json:"release_dir"`
	Result           string `json:"result"`
}

type publishBatchResult struct {
	RepositoryHead string                `json:"repository_head"`
	Releases       []publishBatchRelease `json:"releases"`
}

var publishBatchClock = time.Now
var publishBatchRepositoryIdentity = inspectPublishBatchRepository
var publishBatchBundle = publishBundle

func parsePublishBatchOptions(args []string) (publishBatchOptions, error) {
	fs := flag.NewFlagSet("publish-batch", flag.ContinueOnError)
	outputRoot := fs.String("output-root", "", "parent directory for generated release bundles")
	jsonOutput := fs.Bool("json", false, "write a machine-readable summary to stdout")
	var locales, builds repeatedStrings
	fs.Var(&builds, "sealed-build", "locale=SHA256SUMS-identity=directory; supply exactly once per selected locale")
	fs.Var(&locales, "locale", "locale to publish; repeat for multiple locales")
	if err := fs.Parse(args); err != nil {
		return publishBatchOptions{}, err
	}
	if strings.TrimSpace(*outputRoot) == "" {
		return publishBatchOptions{}, fmt.Errorf("--output-root is required")
	}
	if len(locales) == 0 {
		return publishBatchOptions{}, fmt.Errorf("at least one --locale is required")
	}
	if fs.NArg() != 0 {
		return publishBatchOptions{}, fmt.Errorf("unexpected publish-batch arguments: %s", strings.Join(fs.Args(), " "))
	}
	o := publishBatchOptions{OutputRoot: *outputRoot, Locales: locales, JSON: *jsonOutput}
	if len(builds) > 0 {
		o.Builds = make(map[string]sealedBuildInput, len(builds))
		for _, spec := range builds {
			fields := strings.SplitN(spec, "=", 3)
			if len(fields) != 3 || i18n.ValidateLocaleName(fields[0]) != nil || !releasecontract.ValidSHA(fields[1]) || strings.TrimSpace(fields[2]) == "" {
				return publishBatchOptions{}, fmt.Errorf("--sealed-build requires locale=SHA256SUMS-identity=directory")
			}
			if _, found := o.Builds[fields[0]]; found {
				return publishBatchOptions{}, fmt.Errorf("duplicate --sealed-build for %s", fields[0])
			}
			o.Builds[fields[0]] = sealedBuildInput{Path: fields[2], Identity: fields[1]}
		}
		if err := o.checkBuildSelection(); err != nil {
			return publishBatchOptions{}, err
		}
	}
	return o, nil
}

// A selected batch has one mode. Never fall back to rendering if an explicit
// list omitted a binding or used an unknown locale.
func (o publishBatchOptions) checkBuildSelection() error {
	if o.Builds == nil {
		return nil
	}
	if len(o.Builds) != len(o.Locales) {
		return fmt.Errorf("--sealed-build must match the exact selected locale set")
	}
	for _, locale := range o.Locales {
		if b := o.Builds[locale]; b.Path == "" || !releasecontract.ValidSHA(b.Identity) {
			return fmt.Errorf("missing sealed input for %s", locale)
		}
	}
	return nil
}

func inspectPublishBatchRepository(root string) (string, error) {
	status := exec.Command("git", "status", "--porcelain", "--untracked-files=normal")
	status.Dir = root
	dirty, err := status.Output()
	if err != nil {
		return "", fmt.Errorf("inspect repository working tree: %w", err)
	}
	if len(bytes.TrimSpace(dirty)) != 0 {
		return "", fmt.Errorf("repository working tree must be clean before batch publish")
	}
	head := exec.Command("git", "rev-parse", "HEAD")
	head.Dir = root
	value, err := head.Output()
	if err != nil {
		return "", fmt.Errorf("read repository HEAD: %w", err)
	}
	result := strings.TrimSpace(string(value))
	if matched, _ := regexp.MatchString(`^[0-9a-f]{40,64}$`, result); !matched {
		return "", fmt.Errorf("repository HEAD is not a full hexadecimal object ID")
	}
	return result, nil
}

func preflightPublishBatch(root string, catalog *i18n.Catalog, options publishBatchOptions) (string, string, error) {
	if err := options.checkBuildSelection(); err != nil {
		return "", "", err
	}
	outputRoot, err := i18n.LocalTransportPath(options.OutputRoot)
	if err != nil {
		return "", "", fmt.Errorf("resolve output root: %w", err)
	}
	info, err := os.Lstat(outputRoot)
	if err != nil {
		return "", "", fmt.Errorf("inspect output root: %w", err)
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", "", fmt.Errorf("output root must be a real directory")
	}
	repositoryRoot, err := filepath.Abs(root)
	if err != nil {
		return "", "", err
	}
	if relative, relErr := filepath.Rel(repositoryRoot, outputRoot); relErr == nil &&
		(relative == "." || (relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)))) {
		return "", "", fmt.Errorf("output root must be outside the repository")
	}
	// Check every input directory before the first release can create
	// anything under the shared output root.
	buildPaths := make(map[string]bool, len(options.Builds))
	seen := make(map[string]bool, len(options.Locales))
	for _, locale := range options.Locales {
		if err := i18n.ValidateLocaleName(locale); err != nil {
			return "", "", err
		}
		if seen[locale] {
			return "", "", fmt.Errorf("duplicate locale %q", locale)
		}
		seen[locale] = true
		if options.Builds != nil {
			path, err := reviewedBuildPath(options.Builds[locale].Path, outputRoot)
			if err != nil {
				return "", "", fmt.Errorf("locale %s sealed input: %w", locale, err)
			}
			if buildPaths[path] {
				return "", "", fmt.Errorf("duplicate sealed build directory: %s", path)
			}
			buildPaths[path] = true
		}
		if err := requireLocaleInitializationComplete(root, locale); err != nil {
			return "", "", err
		}
		if err := i18n.CheckStatus(root, locale, catalog); err != nil {
			return "", "", fmt.Errorf("locale %s publish readiness: %w", locale, err)
		}
		statuses, err := i18n.ReadStatuses(filepath.Join(root, "locales", locale, "status.tsv"))
		if err != nil {
			return "", "", err
		}
		for _, status := range statuses {
			if status.State != "ready" {
				return "", "", fmt.Errorf("locale %s publish readiness: %s=%s", locale, status.UnitID, status.State)
			}
		}
	}
	head, err := publishBatchRepositoryIdentity(root)
	if err != nil {
		return "", "", err
	}
	return outputRoot, head, nil
}

func executePublishBatch(root string, catalog *i18n.Catalog, options publishBatchOptions, output io.Writer) (*publishBatchResult, error) {
	outputRoot, head, err := preflightPublishBatch(root, catalog, options)
	if err != nil {
		return nil, err
	}
	result := &publishBatchResult{RepositoryHead: head}
	shortHead := head[:12]
	for _, locale := range options.Locales {
		publishedAt := publishBatchClock().UTC().Truncate(time.Second)
		stamp := publishedAt.Format("20060102T150405Z")
		releaseDir := filepath.Join(outputRoot, fmt.Sprintf("go-tour-release-%s-%s-%s", stamp, locale, shortHead))
		if _, err := os.Lstat(releaseDir); err == nil {
			return result, fmt.Errorf("batch publish output %q already exists", releaseDir)
		} else if !os.IsNotExist(err) {
			return result, fmt.Errorf("inspect batch publish output: %w", err)
		}
		item := publishBatchRelease{Locale: locale, PublishedAt: publishedAt.Format(time.RFC3339), ReleaseDir: releaseDir, Result: "PASS"}
		build := options.Builds[locale]
		if err := publishBatchBundle(root, catalog, publishOptions{
			Locale: locale, Output: releaseDir, PublishedAt: item.PublishedAt,
			InputBuild: build.Path, BuildIdentity: build.Identity,
		}); err != nil {
			item.Result = "FAILED"
			result.Releases = append(result.Releases, item)
			return result, fmt.Errorf("publish locale %s: %w", locale, err)
		}
		item.InputBuildSHA256 = build.Identity
		result.Releases = append(result.Releases, item)
	}
	if options.JSON {
		encoder := json.NewEncoder(output)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(result); err != nil {
			return result, err
		}
	} else {
		fmt.Fprintf(output, "repository_head: %s\n", result.RepositoryHead)
		fmt.Fprintln(output, "locale | published_at | release_dir | result")
		for _, item := range result.Releases {
			fmt.Fprintf(output, "%s | %s | %s | %s\n", item.Locale, item.PublishedAt, item.ReleaseDir, item.Result)
		}
	}
	return result, nil
}

func publishBatchCommand(root string, catalog *i18n.Catalog, args []string) error {
	options, err := parsePublishBatchOptions(args)
	if err != nil {
		return err
	}
	previous := publishOutput
	if options.JSON {
		publishOutput = os.Stderr
	}
	defer func() { publishOutput = previous }()
	_, err = executePublishBatch(root, catalog, options, os.Stdout)
	return err
}
