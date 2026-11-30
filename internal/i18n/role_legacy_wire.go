package i18n

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

// Successor envelopes copy complete v1 typed values, including their existing
// nullable empty inventories. Preserve those values exactly: do not normalize
// null into [] (or rewrite old bytes). Newly introduced role fields remain
// required and non-null; this exception is limited to the embedded v1 schemas.
func decodeRoleSuccessorWire(b []byte, out any) error {
	if len(b) > int(TranslationUnitGenerationBundleMaxBytes) {
		return roleIRError("successor wire logical bound")
	}
	// The generic legacy reader dereferences pointers before checking null;
	// successor schemas deliberately have nullable scalar build facts and the
	// historical declaration's optional size. Check lexical integrity first,
	// then use the concrete successor schema for unknown/required members.
	var raw json.RawMessage
	if err := contentidentity.StrictJSON(b, &raw); err != nil {
		return err
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(out); err != nil {
		return err
	}
	return requireRoleSuccessorMembers(b, reflect.ValueOf(out).Elem(), false)
}

func copiedRoleV1Type(t reflect.Type) bool {
	if t == reflect.TypeOf(HistoricalBytesDeclaration{}) {
		return true
	}
	switch t {
	case reflect.TypeOf(RecoveryPackage{}), reflect.TypeOf(RecoveryInvocation{}), reflect.TypeOf(RecoveryLanguageAuthority{}), reflect.TypeOf(RecoveryAssessment{}), reflect.TypeOf(RecoveryClosure{}), reflect.TypeOf(RecoveryDependency{}), reflect.TypeOf(RecoveryDependencyDelta{}), reflect.TypeOf(RecoverySourceUnit{}), reflect.TypeOf(RecoveryFinalUnit{}), reflect.TypeOf(RecoveryFileReference{}), reflect.TypeOf(RecoveryAllowedAction{}), reflect.TypeOf(RecoveryValidationAssessment{}), reflect.TypeOf(RetranslationBatchUnit{}), reflect.TypeOf(CurrentTranslationAuthorization{}), reflect.TypeOf(DerivedTransportSemanticContext{}), reflect.TypeOf(DerivedDecoderConstruction{}):
		return true
	}
	return false
}

func requireRoleSuccessorMembers(b []byte, v reflect.Value, legacy bool) error {
	if v.Type() == reflect.TypeOf(json.RawMessage{}) {
		return nil
	}
	if v.Kind() == reflect.Pointer {
		if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
			return nil
		}
		if v.IsNil() {
			return roleIRError("invalid successor pointer")
		}
		return requireRoleSuccessorMembers(b, v.Elem(), legacy)
	}
	legacy = legacy || copiedRoleV1Type(v.Type())
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		if legacy && (v.Kind() == reflect.Slice || v.Kind() == reflect.Interface) {
			return nil
		}
		return roleIRError("null new successor member")
	}
	if v.Kind() == reflect.Interface {
		if v.IsNil() {
			return roleIRError("null successor payload")
		}
		return requireRoleSuccessorMembers(b, v.Elem(), legacy)
	}
	switch v.Kind() {
	case reflect.Struct:
		var object map[string]json.RawMessage
		if err := json.Unmarshal(b, &object); err != nil {
			return err
		}
		for i := 0; i < v.NumField(); i++ {
			field := v.Type().Field(i)
			if field.PkgPath != "" {
				continue
			}
			name, options, _ := strings.Cut(field.Tag.Get("json"), ",")
			if name == "-" {
				continue
			}
			if name == "" {
				name = field.Name
			}
			raw, exists := object[name]
			if !exists {
				if options == "omitempty" {
					continue
				}
				return roleIRError("missing successor field %s", name)
			}
			if err := requireRoleSuccessorMembers(raw, v.Field(i), legacy); err != nil {
				return err
			}
		}
	case reflect.Slice:
		if v.Type().Elem().Kind() == reflect.Uint8 {
			return nil
		} // existing base64 byte values
		var array []json.RawMessage
		if err := json.Unmarshal(b, &array); err != nil {
			return err
		}
		if len(array) != v.Len() {
			return roleIRError("successor array length")
		}
		for i, raw := range array {
			if err := requireRoleSuccessorMembers(raw, v.Index(i), legacy); err != nil {
				return err
			}
		}
	}
	return nil
}
