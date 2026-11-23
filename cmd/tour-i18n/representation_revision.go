package main

import (
	"flag"
	"fmt"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func parseRepresentationRevisionOptions(args []string) (i18n.RepresentationRevisionOptions, error) {
	return parseRepresentationGenerationOptions(args, false)
}
func parseRepresentationFreshGenerationOptions(args []string) (i18n.RepresentationRevisionOptions, error) {
	return parseRepresentationGenerationOptions(args, true)
}
func parseRepresentationGenerationOptions(args []string, fresh bool) (i18n.RepresentationRevisionOptions, error) {
	name := "quality-check representation-revision"
	if fresh {
		name = "quality-check representation-fresh-generation"
	}
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	var o i18n.RepresentationRevisionOptions
	o.FreshGeneration = fresh
	addRepresentationReconciliationFlags(fs, &o.Reconciliation)
	idHelp := "exact unbindable current Unit"
	if fresh {
		idHelp = "exact current Page requiring fresh Generation"
	}
	fs.StringVar(&o.UnitID, "id", "", idHelp)
	fs.StringVar(&o.ReopenID, "reopen-id", "", "existing shared replacement authority ID")
	fs.BoolVar(&o.Record, "record", false, "explicitly record immutable machine finding; default inspection only")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if fresh {
		seen := map[string]bool{}
		for _, arg := range args {
			name, _, _ := strings.Cut(arg, "=")
			if name != "--id" && name != "--reopen-id" {
				continue
			}
			if seen[name] {
				return o, fmt.Errorf("fresh Generation requires one explicit %s", name)
			}
			seen[name] = true
		}
	}
	if err := validateRepresentationOptions(fs, o.Reconciliation); err != nil {
		return o, err
	}
	if o.UnitID == "" || o.ReopenID == "" {
		return o, fmt.Errorf("exact id and reopen-id required")
	}
	return o, nil
}
func representationRevisionCommand(root string, c *i18n.Catalog, args []string) error {
	o, err := parseRepresentationRevisionOptions(args)
	return representationGenerationCommand(root, c, o, err)
}
func representationFreshGenerationCommand(root string, c *i18n.Catalog, args []string) error {
	o, err := parseRepresentationFreshGenerationOptions(args)
	return representationGenerationCommand(root, c, o, err)
}
func representationGenerationCommand(root string, c *i18n.Catalog, o i18n.RepresentationRevisionOptions, err error) error {
	if err != nil {
		return err
	}
	r, path, err := i18n.PrepareRepresentationRevision(root, c, o)
	if err != nil {
		return err
	}
	mutation := "none"
	if o.Record {
		mutation = "known"
	}
	return printJSON(map[string]any{"authority": r, "receipt_path": path, "recorded": o.Record, "mutation": mutation})
}
