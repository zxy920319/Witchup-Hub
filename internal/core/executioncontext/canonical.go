package executioncontext

import (
	"bytes"
	"encoding/json"
	"reflect"
	"unicode/utf8"

	"github.com/zxy920319/WuMode-Hub/internal/core/canonical"
)

// Canonical context JSON sorts object keys by code point, preserves array order,
// and uses the legacy safe-integer and string-escaping rules.
func canonicalJSON(content Content) ([]byte, error) {
	if !validContextStrings(reflect.ValueOf(content)) {
		return nil, ErrInvalid
	}
	raw, err := json.Marshal(content)
	if err != nil {
		return nil, ErrInvalid
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, ErrInvalid
	}
	data, err := canonical.Encode(value)
	if err != nil {
		return nil, ErrInvalid
	}
	return data, nil
}

// encoding/json substitutes invalid UTF-8. Check the original strings before
// marshaling the closed set of snapshot value types, including nested fields.
func validContextStrings(value reflect.Value) bool {
	switch value.Kind() {
	case reflect.String:
		return utf8.ValidString(value.String())
	case reflect.Pointer:
		return value.IsNil() || validContextStrings(value.Elem())
	case reflect.Struct:
		for i := 0; i < value.NumField(); i++ {
			if !validContextStrings(value.Field(i)) {
				return false
			}
		}
	case reflect.Slice:
		for i := 0; i < value.Len(); i++ {
			if !validContextStrings(value.Index(i)) {
				return false
			}
		}
	}
	return true
}
