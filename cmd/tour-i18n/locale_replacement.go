package main

import (
	"bytes"
	"flag"
	"fmt"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
)

func stageLocaleReplacement(root string, r *lifecycleStageResult, fs *flag.FlagSet, apply *bool) func() error {
	var asset, review, finding, surface string
	var keys repeatedStrings
	if r.Stage != "glossary-land" {
		fs.StringVar(&asset, "asset", "", "tour-ui or article-metadata")
		fs.StringVar(&review, "review-id", "", "accepted successor Stage A")
		fs.StringVar(&finding, "finding", "", "repository-relative Surface finding")
		fs.StringVar(&surface, "surface-sha256", "", "exact reviewed Stage A Reviewer ZIP for a finding")
		fs.Var(&keys, "key", "approved finding key (repeatable)")
	}
	prepare := func() (*sitecontent.NativeReplacement, []byte, error) {
		return sitecontent.PrepareNativeReplacement(root, r.Locale, asset, review, finding, surface, keys)
	}
	if r.Stage == "native-prepare" {
		output := fs.String("output", "", "new Generation ZIP")
		return func() error {
			if *apply {
				return fmt.Errorf("preparation does not authorize publication")
			}
			if err := stageNewOutput(*output); err != nil {
				return err
			}
			r.begin("native_context", false)
			p, b, err := prepare()
			if err != nil {
				return err
			}
			r.Facts["scope"] = p
			r.Facts["prior_sha256"] = p.Prior
			r.done("native_context", false)
			if !p.HasWork() {
				r.Result, r.Stop = "NO_WORK", "native_source_unchanged"
				return nil
			}
			if err := r.publish("native_bundle", *output, b); err != nil {
				return err
			}
			r.Result, r.Stop = "PASS", "language_generation"
			return nil
		}
	}
	bundle := fs.String("bundle", "", "original Generation ZIP")
	bsha := fs.String("bundle-sha256", "", "exact ZIP SHA")
	prior := fs.String("prior-sha256", "", "exact installed SHA")
	input := fs.String("input", "", "complete replacement")
	sha := fs.String("input-sha256", "", "exact replacement SHA")
	return func() error {
		if err := requireStageApply(*apply); err != nil {
			return err
		}
		r.begin("replacement_current", false)
		var target string
		b, err := stageInput(*bundle, *bsha)
		if err != nil {
			return err
		}
		next, err := stageInput(*input, *sha)
		if err != nil {
			return err
		}
		validate := func() error {
			if r.Stage == "glossary-land" {
				target = "locales/" + r.Locale + "/glossary.yaml"
				if err := i18n.CheckPromotionTransactionState(root, r.Locale); err != nil {
					return err
				}
				if err := i18n.CheckCourseRefreshTransactionState(root, r.Locale); err != nil {
					return err
				}
				if err := sitecontent.CheckUnifiedCorpus(root); err != nil {
					return err
				}
				return i18n.CheckGlossaryReplacement(root, r.Locale, *prior, b, next)
			}
			p, want, err := prepare()
			if err != nil {
				return err
			}
			if !p.HasWork() || p.Prior != *prior || !bytes.Equal(b, want) {
				return fmt.Errorf("stale native bundle, scope or prior")
			}
			target = p.Target
			changed, err := p.Validate(root, next)
			if err != nil {
				return err
			}
			if !changed && *sha != *prior {
				return fmt.Errorf("native formatting-only replacement forbidden")
			}
			r.Facts["scope"] = p
			return nil
		}
		if err := validate(); err != nil {
			return err
		}
		r.Facts["prior_sha256"] = *prior
		r.Facts["bundle_sha256"] = *bsha
		r.Facts["input_sha256"] = *sha
		r.begin("locale_replacement", false)
		recheck := func() error {
			if err := validate(); err != nil {
				return err
			}
			// The source observation can be expensive. Check both local files
			// after it, immediately before the final target compare-and-swap.
			if _, err := stageInput(*bundle, *bsha); err != nil {
				return err
			}
			_, err := stageInput(*input, *sha)
			return err
		}
		mutation, err := i18n.ReplaceLocaleAsset(root, r.Locale, target, *prior, next, recheck)
		r.Mutation = mutation
		if err != nil {
			return err
		}
		r.done("locale_replacement", mutation == "known")
		r.Artifacts = append(r.Artifacts, stageArtifact{target, *sha, len(next)})
		r.Result = "PASS"
		if mutation == "none" {
			r.Result = "NO_WORK"
		}
		r.Stop = "native_ready_for_inventory"
		if r.Stage == "glossary-land" {
			r.Stop = "glossary_review_required"
		}
		return nil
	}
}
