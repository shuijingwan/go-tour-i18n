package i18n

import (
	"bytes"
	"fmt"
	"reflect"
)

const derivedTransportConstructionV2 = "go-learning/derived-transport-construction/v2"
const transportRecoverySchemaV2 = "go-learning/installed-derived-transport-recovery/v2"

type roleConstructionBinding struct {
	Role         TransportRole `json:"role_id"`
	CodeIdentity string        `json:"role_code_identity"`
}
type roleConstructionProducer struct {
	Family    string                    `json:"family"`
	Version   int                       `json:"contract_version"`
	Semantics string                    `json:"role_semantics"`
	Roles     []roleConstructionBinding `json:"construction_roles"`
	Identity  string                    `json:"construction_producer_identity"`
}
type DerivedTransportConstructionV2 struct {
	Schema          string                          `json:"schema"`
	Producer        roleConstructionProducer        `json:"producer"`
	SemanticContext DerivedTransportSemanticContext `json:"semantic_context"`
	Decoders        []DerivedDecoderConstruction    `json:"decoder_constructions"`
	Dependencies    []RecoveryDependency            `json:"construction_dependencies"`
	Identity        string                          `json:"construction_identity"`
}

func roleConstructionProducerIdentity(p roleConstructionProducer) string {
	return sum(mustJSON(struct {
		Family    string                    `json:"family"`
		Semantics string                    `json:"role_semantics"`
		Roles     []roleConstructionBinding `json:"construction_roles"`
	}{p.Family, p.Semantics, p.Roles}))
}
func derivedConstructionIdentityV2(c DerivedTransportConstructionV2) string {
	c.Identity = ""
	return sum(mustJSON(c))
}

func constructionFromRoleProjection(p *roleProjection, semantic DerivedTransportSemanticContext, decoders []DerivedDecoderConstruction, proofs []*roleUnitDependencyProof) (*DerivedTransportConstructionV2, error) {
	if p == nil || p.Identity != roleProjectionIdentity(*p) || (p.Producer.Version != 1 && p.Producer.Version != 2 && p.Producer.Version != 3) || p.Subject.SemanticContext != sum(mustJSON(semantic)) || len(proofs) == 0 || len(proofs) > MaxRetranslationExportLimit || len(proofs) != len(semantic.OrderedScope) || len(decoders) != len(proofs) {
		return nil, roleIRError("complete producer3 construction context required")
	}
	producer := roleConstructionProducer{Family: ApprovedIntervalTransportSchema, Version: 3, Semantics: RoleSemanticsV1, Roles: []roleConstructionBinding{}}
	for _, r := range []TransportRole{RoleConstructionContext, RoleConstructionCodec} {
		found := false
		for _, v := range p.Views {
			if v.Role == r {
				if err := validateRoleCode(&v.Code); err != nil {
					return nil, err
				}
				producer.Roles = append(producer.Roles, roleConstructionBinding{r, v.Code.Identity})
				found = true
			}
		}
		if !found {
			return nil, roleIRError("missing C role")
		}
	}
	producer.Identity = roleConstructionProducerIdentity(producer)
	c := &DerivedTransportConstructionV2{Schema: derivedTransportConstructionV2, Producer: producer, SemanticContext: semantic, Decoders: decoders, Dependencies: []RecoveryDependency{}}
	deps := map[string]RecoveryFileReference{}
	for i, proof := range proofs {
		if proof == nil || proof.Identity != roleUnitProofIdentity(*proof) || proof.Projection.Identity != p.Identity || proof.Unit.ID != semantic.OrderedScope[i].UnitID || proof.Unit.ID != decoders[i].UnitID || proof.Variant != decoders[i].Variant {
			return nil, roleIRError("construction Unit proof scope/order mismatch")
		}
		if proof.Producer.OriginVersion != p.Producer.Version || proof.Producer.ComparisonVersion != 3 || (p.Producer.Version < 3 && proof.Side != "old") {
			return nil, roleIRError("common construction producer bridge domain")
		}
		if len(proof.Roots) != 2 || proof.Roots[0].Kind != "context" || proof.Roots[1].Kind != "decoder" || proof.Roots[0].Value != sum(mustJSON(semantic)) || proof.Roots[1].Value != sum(mustJSON(decoders[i])) {
			return nil, roleIRError("complete typed output values do not match Unit roots")
		}
		for j, root := range proof.Roots {
			var code *RoleCodeCore
			for k := range p.Views {
				if p.Views[k].Role == root.Role {
					code = &p.Views[k].Code
				}
			}
			if code == nil {
				return nil, roleIRError("Unit output role absent")
			}
			var value any = semantic
			if j == 1 {
				value = decoders[i]
			}
			if err := roleValueMatchesType(*code, root.Type, value); err != nil {
				return nil, err
			}
		}
		for _, slot := range proof.Slots {
			used := false
			for _, local := range proof.Closure.Slots {
				if bytes.Equal(mustJSON(local.Slot), mustJSON(slot.Slot)) && local.Value == slot.Value {
					used = true
				}
			}
			if !used {
				continue
			}
			for _, r := range slot.Facts {
				if !validRecoveryFileReference(r) {
					return nil, roleIRError("construction fact ref")
				}
				for _, source := range p.Sources {
					if r.Path == source.Path || (source.Raw.File != nil && r.Path == source.Raw.File.Path) {
						return nil, roleIRError("physical implementation ref cannot enter construction semantic dependencies")
					}
				}
				if prior, ok := deps[r.Path]; ok && prior != r {
					return nil, roleIRError("conflicting construction fact")
				}
				deps[r.Path] = r
			}
		}
	}
	for _, r := range deps {
		c.Dependencies = append(c.Dependencies, RecoveryDependency{"construction-semantic-fact", r})
	}
	var err error
	c.Dependencies, err = sortedRecoveryDependencies(c.Dependencies)
	if err != nil {
		return nil, err
	}
	c.Identity = derivedConstructionIdentityV2(*c)
	return c, nil
}

func decodeDerivedConstructionV2(catalog *Catalog, b []byte) (*DerivedTransportConstructionV2, error) {
	var c DerivedTransportConstructionV2
	if err := decodeRoleSuccessorWire(b, &c); err != nil {
		return nil, err
	}
	if c.Schema != derivedTransportConstructionV2 || c.Producer.Family != ApprovedIntervalTransportSchema || c.Producer.Version != 3 || c.Producer.Semantics != RoleSemanticsV1 || len(c.Producer.Roles) != 2 || c.Producer.Roles[0].Role != RoleConstructionContext || c.Producer.Roles[1].Role != RoleConstructionCodec || c.Producer.Identity != roleConstructionProducerIdentity(c.Producer) {
		return nil, roleIRError("construction-v2 producer/version/identity")
	}
	for _, r := range c.Producer.Roles {
		if !validSHA256(r.CodeIdentity) {
			return nil, roleIRError("construction-v2 role identity")
		}
	}
	// Reuse the exact source-owned, versioned decoder readers. Only the envelope
	// is adapted, and no v1 identity is compared to the v2 construction identity.
	legacy := DerivedTransportConstruction{Schema: DerivedTransportConstructionSchema, Producer: DerivedTransportProducer{ID: ApprovedIntervalTransportSchema, Version: 2, Implementation: []RecoveryDependency{}, Identity: sum(mustJSON([]RecoveryDependency{}))}, SemanticContext: c.SemanticContext, Decoders: c.Decoders, Dependencies: []RecoveryDependency{}}
	if catalog == nil {
		return nil, roleIRError("source-owned decoder catalog required")
	}
	for i := range legacy.Decoders {
		d := &legacy.Decoders[i]
		if d.Approved != nil {
			if catalog.DerivedTransportCodecReader == nil {
				return nil, roleIRError("source-owned codec contract absent")
			}
			u, err := catalog.Unit(d.UnitID)
			if err != nil {
				return nil, err
			}
			codec, children, _, err := catalog.DerivedTransportCodecReader(u.Adapter, mustJSON(d.Approved.Codec), mustJSON(d.Approved.Children))
			if err != nil {
				return nil, err
			}
			for _, value := range []any{codec, children} {
				t := reflect.TypeOf(value)
				if t == nil || t.Kind() == reflect.Map {
					return nil, roleIRError("untyped inverse value")
				}
			}
			d.Approved.Codec, d.Approved.Children = codec, children
		}
	}
	legacy.Identity = derivedConstructionIdentity(legacy)
	typed, err := decodeDerivedTransportConstruction(catalog, mustJSON(legacy))
	if err != nil {
		return nil, err
	}
	c.Decoders = typed.Decoders
	if c.Identity != derivedConstructionIdentityV2(c) {
		return nil, roleIRError("typed construction-v2 identity mismatch")
	}
	sorted, err := sortedRecoveryDependencies(c.Dependencies)
	if err != nil || !bytes.Equal(mustJSON(sorted), mustJSON(c.Dependencies)) {
		return nil, fmt.Errorf("construction dependencies not canonical")
	}
	for _, d := range c.Dependencies {
		if d.Role != "construction-semantic-fact" {
			return nil, roleIRError("implementation/evidence is not a C semantic dependency")
		}
	}
	return &c, nil
}
