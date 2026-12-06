package main

import (
	"flag"
	"fmt"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func surfaceWithdrawalCommand(root string, c *i18n.Catalog, args []string) error {
	fs := flag.NewFlagSet("quality-check surface-withdrawal", flag.ContinueOnError)
	locale := fs.String("locale", "", "target locale")
	batch := fs.String("batch-id", "", "original unstarted Surface batch")
	manifestSHA := fs.String("manifest-sha256", "", "SHA-256 of the original batch manifest")
	successor := fs.String("successor-batch-id", "", "exact reserved successor batch")
	path := fs.String("evidence", "", "original Independent Reviewer JSON response")
	sha := fs.String("evidence-sha256", "", "SHA-256 of exact Reviewer response bytes")
	record := fs.Bool("record", false, "record the termination and exact successor Reopen")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || *locale == "" || *batch == "" || *manifestSHA == "" || *successor == "" || *path == "" || *sha == "" {
		return fmt.Errorf("surface-withdrawal requires --locale, --batch-id, --manifest-sha256, --successor-batch-id, --evidence and --evidence-sha256")
	}
	data, err := readRegularBundleFile(*path)
	if err != nil {
		return err
	}
	result, err := i18n.PrepareSurfaceRevisionWithdrawal(root, c, i18n.SurfaceRevisionWithdrawalOptions{
		Locale: *locale, BatchID: *batch, ManifestSHA256: *manifestSHA, SuccessorBatchID: *successor,
		EvidenceSHA256: *sha, Evidence: data, Record: *record,
	})
	if err != nil {
		return err
	}
	return printJSON(result)
}
