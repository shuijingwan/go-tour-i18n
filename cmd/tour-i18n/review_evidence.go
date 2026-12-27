package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// Do not silently select the last of several drafts, destinations, or identities.
func singleReviewValue(fs *flag.FlagSet, name, usage string) *string {
	var value string
	fs.Func(name, usage, func(s string) error {
		if value != "" || strings.TrimSpace(s) == "" {
			return fmt.Errorf("--%s requires one nonempty value", name)
		}
		value = s
		return nil
	})
	return &value
}

func reviewEvidenceCommand(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: review-evidence <check --file <path>|save --input <draft.md> --output <formal.md>>")
	}
	switch args[0] {
	case "check":
		fs := flag.NewFlagSet("review-evidence check", flag.ContinueOnError)
		path := singleReviewValue(fs, "file", "Reviewer Markdown evidence file")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if strings.TrimSpace(*path) == "" || fs.NArg() != 0 {
			return fmt.Errorf("usage: review-evidence check --file <path>")
		}
		if err := checkReviewEvidenceFile(*path); err != nil {
			return err
		}
		fmt.Printf("Reviewer Markdown evidence format: PASS (file=%s)\n", *path)
		return nil
	case "save":
		fs := flag.NewFlagSet("review-evidence save", flag.ContinueOnError)
		input := singleReviewValue(fs, "input", "Reviewer Markdown draft")
		output := singleReviewValue(fs, "output", "new formal Reviewer Markdown evidence")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if strings.TrimSpace(*input) == "" || strings.TrimSpace(*output) == "" || fs.NArg() != 0 {
			return fmt.Errorf("usage: review-evidence save --input <draft.md> --output <formal.md>")
		}
		path, err := saveReviewEvidence(*input, *output)
		if err != nil {
			return err
		}
		fmt.Printf("Reviewer Markdown evidence saved: %s\n", path)
		return nil
	default:
		return fmt.Errorf("usage: review-evidence <check --file <path>|save --input <draft.md> --output <formal.md>>")
	}
}

func checkReviewEvidenceFile(path string) error {
	data, err := readRegularBundleFile(path)
	if err != nil {
		return fmt.Errorf("read Reviewer Markdown evidence %q: %w", path, err)
	}
	return i18n.ValidateReviewerMarkdown(path, data)
}

func saveReviewEvidence(input, output string) (path string, err error) {
	data, err := readRegularBundleFile(input)
	if err != nil {
		return "", fmt.Errorf("read Reviewer Markdown draft %q: %w", input, err)
	}
	if err := i18n.ValidateReviewerMarkdown(input, data); err != nil {
		return "", err
	}
	path, err = i18n.LocalTransportPath(output)
	if err != nil {
		return "", fmt.Errorf("resolve Reviewer Markdown evidence output: %w", err)
	}
	if _, err := os.Lstat(path); err == nil {
		return "", fmt.Errorf("Reviewer Markdown evidence already exists: %s", path)
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("inspect Reviewer Markdown evidence output: %w", err)
	}
	parent := filepath.Dir(path)
	temporary, err := os.CreateTemp(parent, "."+filepath.Base(path)+".review-evidence-")
	if err != nil {
		return "", fmt.Errorf("create Reviewer Markdown evidence staging file: %w", err)
	}
	temporaryPath := temporary.Name()
	defer func() {
		_ = temporary.Close()
		_ = os.Remove(temporaryPath)
	}()
	if err = temporary.Chmod(0644); err != nil {
		return "", fmt.Errorf("set Reviewer Markdown evidence staging mode: %w", err)
	}
	if _, err = temporary.Write(data); err != nil {
		return "", fmt.Errorf("write Reviewer Markdown evidence staging file: %w", err)
	}
	if err = temporary.Sync(); err != nil {
		return "", fmt.Errorf("sync Reviewer Markdown evidence staging file: %w", err)
	}
	if err = temporary.Close(); err != nil {
		return "", fmt.Errorf("close Reviewer Markdown evidence staging file: %w", err)
	}
	if err = os.Link(temporaryPath, path); err != nil {
		if os.IsExist(err) {
			return "", fmt.Errorf("Reviewer Markdown evidence already exists: %s", path)
		}
		return "", fmt.Errorf("install Reviewer Markdown evidence: %w", err)
	}
	return path, nil
}
