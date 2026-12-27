package main

import (
	"flag"
	"fmt"

	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
)

func siteSourceCommand(root string, args []string) error {
	f := flag.NewFlagSet("site-content "+args[0], flag.ContinueOnError)
	website := f.String("website-root", "", "read-only Git object source at the exact frozen commit")
	apply := f.Bool("apply", false, "install only missing adopted source; preserve all existing bytes")
	if err := f.Parse(args[1:]); err != nil {
		return err
	}
	var invalidFlag bool
	f.Visit(func(flag *flag.Flag) {
		invalidFlag = invalidFlag || (args[0] != "source-migrate" && !(args[0] == "source-storage-compatibility" && flag.Name == "apply"))
	})
	if f.NArg() != 0 || invalidFlag {
		return fmt.Errorf("unexpected source authority arguments")
	}
	switch args[0] {
	case "source-storage-compatibility":
		p, path, err := sitecontent.CreateSourceStorageCompatibility(root, *apply)
		if err != nil {
			return err
		}
		return printJSON(struct {
			Path       string `json:"path"`
			Identity   string `json:"identity"`
			References int    `json:"covered_corpus_references"`
			Entries    int    `json:"covered_source_entries"`
		}{path, p.Identity, len(p.Corpora), len(p.Entries)})
	case "source-migrate":
		if *website == "" {
			return fmt.Errorf("--website-root is required")
		}
		r, err := sitecontent.MigrateFrozenSources(root, *website, *apply)
		if err != nil {
			return err
		}
		return printJSON(r)
	case "source-check":
		m, err := sitecontent.CheckFrozenSources(root)
		if err != nil {
			return err
		}
		g, err := sitecontent.LoadCurrent(root)
		if err != nil {
			return err
		}
		if m.Adoption != nil {
			return printJSON(struct {
				ManifestIdentity string `json:"manifest_identity"`
				GlobalIdentity   string `json:"current_global_identity"`
				UpstreamCommit   string `json:"upstream_commit"`
			}{m.Identity, g.Identity, m.Commit})
		}
		return printJSON(struct {
			ManifestIdentity string `json:"manifest_identity"`
			GlobalIdentity   string `json:"unchanged_global_identity"`
		}{m.Identity, g.Identity})
	case "source-retirement-check":
		r, err := sitecontent.CheckSourceZIPRetirement(root)
		if err != nil {
			return err
		}
		if err := printJSON(r); err != nil {
			return err
		}
		if r.Status != "READY" {
			return fmt.Errorf("ZIP_RETIREMENT_BLOCKED: exact storage compatibility missing")
		}
		return nil
	}
	return fmt.Errorf("unknown source authority command")
}

func sourceSuccessorCommand(root string, args []string) error {
	var o sitecontent.SourceSuccessorOptions
	var paths repeatedStrings
	f := flag.NewFlagSet("site-content source-successor", flag.ContinueOnError)
	f.StringVar(&o.WebsiteRoot, "website-root", "", "absolute local Git object source")
	f.StringVar(&o.Target, "target", "", "exact official target commit, or committed project HEAD with --project-base")
	f.StringVar(&o.Prior, "prior-sha256", "", "exact current manifest file SHA256")
	f.StringVar(&o.Expected, "expect-manifest", "", "reviewed successor manifest identity (required with --apply)")
	f.StringVar(&o.ProjectBase, "project-base", "", "exact predecessor project commit for project source maintenance")
	f.BoolVar(&o.CorpusOnly, "corpus-only", false, "register English corpus sources only, preserving the adopted manifest (requires --project-base)")
	f.StringVar(&o.PriorCorpus, "prior-corpus-sha256", "", "exact predecessor corpus file SHA256 for project source maintenance")
	f.StringVar(&o.ExpectedCorpus, "expect-corpus", "", "reviewed result corpus file SHA256 for project source apply")
	f.Var(&paths, "path", "one approved repository-relative source path (repeatable)")
	f.BoolVar(&o.Apply, "apply", false, "publish reviewed source projection")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 {
		return fmt.Errorf("unexpected source-successor arguments")
	}
	seen := map[string]bool{}
	f.Visit(func(f *flag.Flag) { seen[f.Name] = true })
	if seen["project-base"] {
		if o.ProjectBase == "" || seen["website-root"] {
			return fmt.Errorf("project source successor requires exact --project-base and no website root flag")
		}
	} else if seen["corpus-only"] || seen["prior-corpus-sha256"] || seen["expect-corpus"] {
		return fmt.Errorf("project corpus options require --project-base")
	}
	if !o.Apply && (seen["expect-manifest"] || seen["expect-corpus"]) {
		return fmt.Errorf("readonly source successor must omit expected result flags")
	}
	o.Paths = paths
	result, err := sitecontent.SourceSuccessor(root, o)
	if err != nil {
		return err
	}
	return printJSON(result)
}
