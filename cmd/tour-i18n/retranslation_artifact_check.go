package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func retranslationArtifactCheckCommand(root string, c *i18n.Catalog, packageID string, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("retranslation artifact-check", flag.ContinueOnError)
	var locale, batch string
	single := func(name string, target *string) {
		fs.Func(name, "required identifier", func(v string) error {
			if *target != "" || v == "" {
				return fmt.Errorf("empty or duplicate --%s", name)
			}
			*target = v
			return nil
		})
	}
	single("locale", &locale)
	single("batch-id", &batch)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || locale == "" || batch == "" || packageID == "" {
		return fmt.Errorf("artifact-check requires explicit --content-package, --locale, --batch-id and no positional arguments")
	}
	r, err := i18n.CheckStagedRetranslationArtifacts(root, c, locale, batch, packageID)
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(r)
}
