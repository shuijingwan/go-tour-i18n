package main

import (
	"encoding/hex"
	"flag"
	"fmt"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
)

func parseSameUnitBridgeOptions(args []string) (i18n.SameUnitBridgeOptions, error) {
	fs := flag.NewFlagSet("quality-check representation-bridge", flag.ContinueOnError)
	var o i18n.SameUnitBridgeOptions
	var packages, ids, teaching repeatedStrings
	fs.Var(&packages, "content-package", "required complete registered package")
	fs.Var(&ids, "unit-id", "exact QC B/C/D Page identity (repeatable)")
	fs.Var(&teaching, "qc-teaching-region", "exact UnitID:regionSHA256 (repeatable; explicit bounded projection)")
	fs.StringVar(&o.Locale, "locale", "", "target locale")
	fs.StringVar(&o.BridgeID, "bridge-id", "", "immutable shared representation authority ID")
	fs.StringVar(&o.PreviousSnapshotID, "previous-snapshot-id", "", "reviewed B/C/D predecessor Snapshot")
	fs.StringVar(&o.SnapshotSHA256, "previous-snapshot-sha256", "", "exact predecessor SHA256")
	fs.StringVar(&o.ReviewerEvidence.Path, "reviewer-evidence", "", "formal independent Reviewer evidence")
	fs.StringVar(&o.ReviewerEvidence.SHA256, "reviewer-evidence-sha256", "", "exact evidence SHA256")
	fs.BoolVar(&o.Record, "record", false, "write immutable receipt only after full fresh proof; default readonly")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if len(packages) != 1 || packages[0] == "" || fs.NArg() != 0 || len(ids) == 0 || o.Locale == "" || o.BridgeID == "" || o.PreviousSnapshotID == "" || o.SnapshotSHA256 == "" || o.ReviewerEvidence.Path == "" || o.ReviewerEvidence.SHA256 == "" {
		return o, fmt.Errorf("one explicit content-package, locale/bridge/Snapshot/evidence path-SHA and exact unit-id set required")
	}
	o.ContentPackage, o.UnitIDs = packages[0], ids
	if len(teaching) > 0 {
		o.TeachingRegions = map[string][]string{}
		for _, entry := range teaching {
			id, region, ok := strings.Cut(entry, ":")
			if _, err := hex.DecodeString(region); !ok || id == "" || len(region) != 64 || strings.ToLower(region) != region || err != nil {
				return o, fmt.Errorf("invalid QC teaching region selector")
			}
			found := false
			for _, u := range ids {
				found = found || u == id
			}
			if !found {
				return o, fmt.Errorf("QC teaching region outside exact Unit set")
			}
			for _, old := range o.TeachingRegions[id] {
				if old == region {
					return o, fmt.Errorf("duplicate QC teaching region")
				}
			}
			o.TeachingRegions[id] = append(o.TeachingRegions[id], region)
		}
	}
	return o, nil
}
func sameUnitBridgeCommand(root string, c *i18n.Catalog, args []string) error {
	o, err := parseSameUnitBridgeOptions(args)
	if err != nil {
		return err
	}
	plan, err := i18n.PrepareSameUnitRepresentationBridge(root, sitecontent.BridgeRepresentationCatalog(root, c), o)
	if err != nil {
		return err
	}
	return printJSON(plan)
}
