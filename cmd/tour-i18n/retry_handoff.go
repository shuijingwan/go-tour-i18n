package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func retryHandoffCommand(root string, c *i18n.Catalog, task string, args []string, contentPackage string) error {
	fs := flag.NewFlagSet("generation-bundle "+task, flag.ContinueOnError)
	var paths repeatedStrings
	fs.Var(&paths, "bundle", "canonical single-Unit retry ZIP; repeat for handoff export")
	output := fs.String("output", "", "new aggregate ZIP")
	directory := fs.String("output-dir", "", "new local directory for original single-Unit ZIPs")
	var targets repeatedStrings
	fs.Var(&targets, "target", "explicit retry mode:unit-id; repeat for generation and handoff")
	locale := fs.String("locale", "", "target locale for --target")
	batch := fs.String("batch-id", "", "existing processed batch for --target")
	attempt := 0
	attemptSpecified := false
	fs.Func("attempt", "common next retry attempt for --target", func(value string) error {
		if attemptSpecified {
			return fmt.Errorf("duplicate --attempt")
		}
		attemptSpecified = true
		var err error
		attempt, err = strconv.Atoi(value)
		return err
	})
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("retry handoff does not accept positional arguments")
	}
	if len(targets) != 0 {
		if task != "retry-handoff" || len(paths) != 0 || *directory != "" || *locale == "" || *batch == "" || !attemptSpecified || contentPackage == "" || *output == "" {
			return fmt.Errorf("--target requires retry-handoff with --content-package, --locale, --batch-id, --attempt and --output, without --bundle or --output-dir")
		}
		request, err := parseRetryHandoffTargets(targets)
		if err != nil {
			return err
		}
		if _, err := os.Lstat(*output); err == nil {
			return fmt.Errorf("output already exists: %s", *output)
		} else if !os.IsNotExist(err) {
			return err
		}
		b, h, err := i18n.ExportRetryHandoffForUnits(root, c, *locale, *batch, attempt, request)
		if err != nil {
			return err
		}
		p, err := writeNewTransportOutput(*output, b)
		if err != nil {
			return err
		}
		fmt.Printf("Retry handoff exported: %s locale=%s batch=%s members=%d\n", p, h.Locale, h.BatchID, len(h.Members))
		return nil
	}
	batchFlags := false
	fs.Visit(func(f *flag.Flag) {
		batchFlags = batchFlags || f.Name == "locale" || f.Name == "batch-id" || f.Name == "attempt"
	})
	if batchFlags || len(paths) == 0 {
		return fmt.Errorf("retry handoff requires --bundle")
	}
	if task == "retry-handoff" {
		if *output == "" || *directory != "" {
			return fmt.Errorf("retry-handoff requires --output and repeated --bundle")
		}
		bundles := [][]byte{}
		for _, p := range paths {
			b, err := readRegularBundleFile(p)
			if err != nil {
				return err
			}
			bundles = append(bundles, b)
		}
		b, h, err := i18n.ExportRetryHandoff(root, c, bundles)
		if err != nil {
			return err
		}
		p, err := writeNewTransportOutput(*output, b)
		if err != nil {
			return err
		}
		fmt.Printf("Retry handoff exported: %s locale=%s batch=%s members=%d\n", p, h.Locale, h.BatchID, len(h.Members))
		return nil
	}
	if len(paths) != 1 || *output != "" {
		return fmt.Errorf("retry handoff check/unpack requires one --bundle")
	}
	b, err := readRegularBundleFile(paths[0])
	if err != nil {
		return err
	}
	if task == "retry-handoff-check" {
		if *directory != "" {
			return fmt.Errorf("check is read-only")
		}
		h, err := i18n.VerifyCurrentRetryHandoff(root, c, b)
		if err != nil {
			return err
		}
		fmt.Printf("Retry handoff: CURRENT members=%d\n", len(h.Members))
		return nil
	}
	if *directory == "" {
		return fmt.Errorf("unpack requires --output-dir")
	}
	h, bundles, err := i18n.ReadRetryHandoff(b)
	if err != nil {
		return err
	}
	// Unpack checks integrity only. Import/check still uses each original ZIP.
	// Atomic directory installation avoids a partially materialized handoff.
	abs, err := filepath.Abs(*directory)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(abs); !os.IsNotExist(err) {
		return fmt.Errorf("output-dir already exists or cannot be inspected")
	}
	stage, err := os.MkdirTemp(filepath.Dir(abs), ".retry-handoff-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	for i, member := range h.Members {
		if _, err := writeNewTransportOutput(filepath.Join(stage, member.BundleSHA256+".zip"), bundles[i]); err != nil {
			return err
		}
	}
	// Linux no-replace directory installation is the existing importer contract.
	if err := i18n.InstallRetryHandoffDirectory(stage, abs); err != nil {
		return err
	}
	fmt.Printf("Retry handoff integrity PASS; original ZIPs: %s members=%d; currentness requires per-Unit current-check\n", abs, len(h.Members))
	return nil
}

func parseRetryHandoffTargets(targets []string) ([]i18n.RetryHandoffTarget, error) {
	var request []i18n.RetryHandoffTarget
	for _, target := range targets {
		mode, id, ok := strings.Cut(target, ":")
		if !ok || id == "" || strings.TrimSpace(id) != id {
			return nil, fmt.Errorf("--target must be mode:unit-id")
		}
		request = append(request, i18n.RetryHandoffTarget{Mode: mode, UnitID: id})
	}
	return request, nil
}
