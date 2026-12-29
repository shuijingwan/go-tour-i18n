package i18n

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// The Coordinator supplies PageIDs independently of the discovery report or
// failed English review. The two predecessor modes are mutually exclusive.
type CourseSourceRevisionOptions struct {
	CourseSourceDescriptionAssemblyOptions
	PriorSHA256, CatalogSourceSHA256, DescriptionsSHA256 string
	ReviewID, Reviewer, EvidenceSHA256                   string
	PageIDs                                              []string
	RegisteredReviewSHA256, CorpusSHA256                 string
}

// QualityInputs selects from a current registered predecessor, in Catalog order.
// The resulting handoff is never accepted back as a trusted generation plan.
func (u *CourseSourceUpdate) QualityInputs(ids []string) (*CourseSourceUpdate, error) {
	if u == nil || u.base == nil || u.catalog == nil || len(u.Pages) != 0 || !validSHA256(u.CorpusSHA256) || len(ids) == 0 {
		return nil, fmt.Errorf("quality revision requires current registered Page sources and explicit Page IDs")
	}
	selected := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id == "" || selected[id] {
			return nil, fmt.Errorf("empty or duplicate quality Page ID %q", id)
		}
		selected[id] = true
	}
	plan := *u
	plan.base, plan.catalog = nil, nil
	plan.Pages = nil
	for i, p := range u.catalog.Pages {
		if selected[p.ID] {
			plan.Pages = append(plan.Pages, CourseSourceInput{PageID: p.ID, Route: p.Route, SourceSHA256: p.SourceSHA256, Source: string(p.Source), Description: u.base.Pages[i].Description})
		}
	}
	if len(plan.Pages) != len(ids) {
		return nil, fmt.Errorf("unknown quality Page ID")
	}
	return &plan, nil
}

// Revise binds either a current registered asset or a failed pending
// candidate. In both cases the registered predecessor remains immutable.
func (u *CourseSourceUpdate) Revise(root string, o CourseSourceRevisionOptions) ([]byte, error) {
	if u == nil || u.base == nil || u.catalog == nil || u.catalog.pageSEO != nil {
		return nil, fmt.Errorf("verified native course predecessor required")
	}
	if o.CatalogSourceSHA256 != u.CatalogSourceSHA256 {
		return nil, fmt.Errorf("course revision Catalog mismatch")
	}
	registered := o.RegisteredReviewSHA256 != ""
	if registered {
		if o.PriorSHA256 != u.PriorSHA256 || o.RegisteredReviewSHA256 != u.ReviewSHA256 ||
			!validSHA256(o.CorpusSHA256) || o.CorpusSHA256 != u.CorpusSHA256 ||
			o.ReviewID != "" || o.Reviewer != "" || o.EvidenceSHA256 != "" {
			return nil, fmt.Errorf("registered quality revision requires the exact reviewed predecessor and corpus only")
		}
	} else if o.PriorSHA256 == u.PriorSHA256 || o.CorpusSHA256 != "" {
		return nil, fmt.Errorf("expected a pending course source for the selected Catalog")
	}
	if err := requireFormalGenerationIdentity(o.Provider, o.Model, ""); err != nil {
		return nil, err
	}
	if hashBytes(o.Descriptions) != o.DescriptionsSHA256 {
		return nil, fmt.Errorf("revision descriptions SHA mismatch")
	}
	replacements, err := parseCourseDescriptions(o.Descriptions)
	if err != nil {
		return nil, err
	}
	if len(o.PageIDs) == 0 || len(o.PageIDs) != len(replacements) {
		return nil, fmt.Errorf("revision requires the exact nonempty authorized Page set")
	}
	authorized := make(map[string]bool, len(o.PageIDs))
	for _, id := range o.PageIDs {
		if _, ok := replacements[id]; !ok || authorized[id] || id == "" {
			return nil, fmt.Errorf("duplicate or mismatched revision Page %q", id)
		}
		authorized[id] = true
	}
	data, err := readCompatibilityFile(root, courseSourceDescriptionsRelativePath)
	if err != nil {
		return nil, fmt.Errorf("read installed course source: %w", err)
	}
	if hashBytes(data) != o.PriorSHA256 {
		return nil, fmt.Errorf("installed course source SHA mismatch")
	}
	pending, err := validateCourseSourceDescriptions(data, u.catalog)
	if err != nil {
		return nil, err
	}
	if err := checkCourseSourceGeneration(u.base, pending); err != nil {
		return nil, err
	}
	if err := checkCourseSourceCarry(u.base, pending); err != nil {
		return nil, err
	}
	if !registered {
		inputs, err := courseReviewInputs(data, u.catalog)
		if err != nil {
			return nil, err
		}
		if err := o.checkFailedReview(root, u.catalog, inputs); err != nil {
			return nil, err
		}
	}
	next := *pending
	next.Pages = append([]CourseSourceDescriptionPage(nil), pending.Pages...)
	at, err := time.Parse(time.RFC3339, o.GeneratedAt)
	if err != nil || at.Location() != time.UTC {
		return nil, fmt.Errorf("revision generated_at must be RFC 3339 UTC")
	}
	for i, page := range pending.Pages {
		before, _ := time.Parse(time.RFC3339, page.Generation.GeneratedAt)
		if !at.After(before) {
			return nil, fmt.Errorf("revision must follow the installed artifact's generation")
		}
		if page.Generation != u.base.Pages[i].Generation {
			if err := requireFormalGenerationIdentity(page.Generation.Provider, page.Generation.Model, ""); err != nil {
				return nil, err
			}
		}
		if !authorized[page.PageID] {
			continue
		}
		delete(authorized, page.PageID)
		text := replacements[page.PageID]
		if text == page.Description {
			return nil, fmt.Errorf("%s: revision cannot relabel unchanged text", page.PageID)
		}
		next.Pages[i].Description = text
		next.Pages[i].Generation = CourseMetadataGeneration{Provider: o.Provider, Model: o.Model, PromptVersion: CourseSourceDescriptionsPromptVersion, GeneratedAt: o.GeneratedAt}
	}
	if len(authorized) != 0 {
		return nil, fmt.Errorf("revision contains unknown Page IDs")
	}
	if err := checkCourseSourceCarry(u.base, &next); err != nil {
		return nil, err
	}
	return encodeCourseSourceDescriptions(u.catalog, &next, pending)
}

func (o CourseSourceRevisionOptions) checkFailedReview(root string, catalog *Catalog, inputs CourseSourceDescriptionReviewInputs) error {
	gate, err := CourseSourceDescriptionReviewGatePath(root, o.ReviewID)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(gate); !os.IsNotExist(err) || strings.TrimSpace(o.Reviewer) == "" {
		return fmt.Errorf("failed review requires a reviewer and an absent gate")
	}
	evidence, err := readCompatibilityFile(root, courseReviewFile(catalog, o.ReviewID+".md"))
	if err != nil {
		return fmt.Errorf("read failed review evidence: %w", err)
	}
	if hashBytes(evidence) != o.EvidenceSHA256 {
		return fmt.Errorf("failed review evidence SHA mismatch")
	}
	block, err := parseCourseSourceDescriptionReviewEvidence(evidence)
	if err != nil {
		return err
	}
	if err := checkCourseReviewBlock(block, o.ReviewID, o.Reviewer, "failed", inputs, len(catalog.Pages)); err != nil {
		return err
	}
	identity, err := findCourseSourceReview(root, catalog, inputs)
	if err != nil {
		return err
	}
	if identity != "" {
		return fmt.Errorf("failed review conflicts with a current passed gate")
	}
	return nil
}
