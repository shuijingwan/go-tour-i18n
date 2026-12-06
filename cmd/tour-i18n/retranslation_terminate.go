package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func retranslationTerminateCommand(root string, catalog *i18n.Catalog, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("retranslation terminate", flag.ContinueOnError)
	var locale, batch, snapshot string
	singleID := func(name, usage string, target *string) {
		fs.Func(name, usage, func(value string) error {
			if *target != "" || value == "" {
				return fmt.Errorf("empty or duplicate --%s", name)
			}
			*target = value
			return nil
		})
	}
	singleID("locale", "target locale", &locale)
	singleID("batch-id", "exact batch to terminate", &batch)
	singleID("snapshot-id", "A-only finalization covering the abandoned branch", &snapshot)
	record := fs.Bool("record", false, "record the whole-branch termination")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || locale == "" || batch == "" || snapshot == "" {
		return fmt.Errorf("retranslation terminate requires --locale, --batch-id and --snapshot-id with no positional arguments")
	}
	termination, recorded, err := i18n.TerminateRetranslationBranch(root, catalog, locale, batch, snapshot, *record)
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(struct {
		Termination *i18n.RetranslationTermination `json:"termination"`
		Recorded    bool                           `json:"recorded"`
	}{termination, recorded})
}
