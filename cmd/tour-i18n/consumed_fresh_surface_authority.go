package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func parseConsumedFreshSurfaceAuthority(args []string) (i18n.ConsumedFreshSurfaceAuthorityOptions, error) {
	var o i18n.ConsumedFreshSurfaceAuthorityOptions
	flags := flag.NewFlagSet("generation-bundle reattest-consumed-fresh-surface", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&o.Locale, "locale", "", "required locale")
	flags.StringVar(&o.ContentPackage, "content-package", "", "required complete registered package")
	flags.StringVar(&o.BatchID, "batch-id", "", "required consumed batch ID")
	flags.StringVar(&o.InitialBundleSHA256, "initial-bundle-sha256", "", "required original Bundle SHA256")
	flags.StringVar(&o.DependencySHA256, "dependency-sha256", "", "dependency SHA from plan (record only)")
	flags.StringVar(&o.PriorSHA256, "prior-sha256", "", "absent (record only)")
	flags.BoolVar(&o.Record, "record", false, "publish one immutable receipt")
	if err := flags.Parse(args); err != nil {
		return o, err
	}
	if flags.NArg() != 0 || o.Locale == "" || o.ContentPackage == "" || o.BatchID == "" || o.InitialBundleSHA256 == "" {
		return o, fmt.Errorf("explicit locale, content-package, batch-id and initial-bundle-sha256 required; no positional arguments")
	}
	seen := map[string]bool{}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		name, _, hasValue := strings.Cut(arg, "=")
		if seen[name] || name == "--" || !strings.HasPrefix(name, "--") {
			return o, fmt.Errorf("exact, non-repeated long flags required: %s", name)
		}
		seen[name] = true
		if name == "--record" {
			if hasValue {
				return o, fmt.Errorf("record requires a bare --record")
			}
		} else if !hasValue {
			i++
		}
	}
	if o.Record {
		if o.PriorSHA256 != "absent" || o.DependencySHA256 == "" {
			return o, fmt.Errorf("record requires --prior-sha256 absent and --dependency-sha256")
		}
	} else if seen["--prior-sha256"] || seen["--dependency-sha256"] {
		return o, fmt.Errorf("prior and dependency SHA flags are record-only")
	}
	return o, nil
}

func consumedFreshSurfaceAuthorityCommand(root string, c *i18n.Catalog, args []string, out io.Writer, process func(string, *i18n.Catalog, i18n.ConsumedFreshSurfaceAuthorityOptions) (*i18n.ConsumedFreshSurfaceAuthorityPlan, error)) error {
	o, err := parseConsumedFreshSurfaceAuthority(args)
	if err != nil {
		return err
	}
	plan, err := process(root, c, o)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(plan)
}
