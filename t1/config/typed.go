package config

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"time"
)

// FieldType declares how a field's string value validates and
// which typed getter serves it. The zero value is TypeString.
type FieldType string

// Supported field types (Factor III item 6).
const (
	TypeString   FieldType = "string"
	TypeInt      FieldType = "int"
	TypeBool     FieldType = "bool"
	TypeDuration FieldType = "duration"
	TypeURL      FieldType = "url"
	TypePort     FieldType = "port"
	TypeEnum     FieldType = "enum"
)

// validateType enforces the per-field type rules: known type,
// enum members present iff TypeEnum, bounds only on
// int/port/duration with Min <= Max, Format only on
// string/url and compiling as a regexp.
func (f *Field) validateType() []string {
	var errs []string
	fail := func(format string, args ...any) {
		errs = append(errs, fmt.Sprintf("field %q: "+format, append([]any{f.Name}, args...)...))
	}
	t := f.Type
	if t == "" {
		t = TypeString
	}
	switch t {
	case TypeString, TypeInt, TypeBool, TypeDuration, TypeURL, TypePort, TypeEnum:
	default:
		fail("unknown type %q (want string|int|bool|duration|url|port|enum)", f.Type)
		return errs
	}
	if t == TypeEnum && len(f.Enum) == 0 {
		fail("enum type requires Enum members")
	}
	if t != TypeEnum && len(f.Enum) != 0 {
		fail("Enum members require type enum")
	}
	if f.HasBounds {
		if t != TypeInt && t != TypePort && t != TypeDuration {
			fail("bounds apply only to int/port/duration")
		}
		if f.Min > f.Max {
			fail("bounds Min %d exceeds Max %d", f.Min, f.Max)
		}
	}
	if f.Format != "" {
		if t != TypeString && t != TypeURL {
			fail("Format (regexp) applies only to string/url")
		} else if _, err := regexp.Compile(f.Format); err != nil {
			fail("Format: invalid regexp: %v", err)
		}
	}
	return errs
}

// checkValue parses and constrains one stored value. Empty values
// skip type checks (empty == absent; Required already failed at
// load when it matters).
//
// R-01: validation runs BEFORE the Secret split (load and
// Reload), so every value-bearing diagnostic here must branch on
// f.Secret: a Secret field's error never contains the supplied
// value (raw or parsed) — only the field name and the failure
// class. Ordinary fields keep value-bearing diagnostics.
func (f *Field) checkValue(value string) error {
	if value == "" {
		return nil
	}
	t := f.Type
	if t == "" {
		t = TypeString
	}
	fail := func(format string, args ...any) error {
		return fmt.Errorf("field %q: "+format, append([]any{f.Name}, args...)...)
	}
	switch t {
	case TypeString:
		return f.checkFormat(value, fail)
	case TypeBool:
		if _, err := strconv.ParseBool(value); err != nil {
			if f.Secret {
				return fail("not a bool (secret value withheld)")
			}
			return fail("not a bool: %q", value)
		}
		return nil
	case TypeInt:
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			if f.Secret {
				return fail("not an int (secret value withheld)")
			}
			return fail("not an int: %q", value)
		}
		return f.checkBounds(n, fail)
	case TypePort:
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			if f.Secret {
				return fail("not a port (secret value withheld)")
			}
			return fail("not a port: %q", value)
		}
		if n < 1 || n > 65535 {
			if f.Secret {
				return fail("port out of range 1..65535 (secret value withheld)")
			}
			return fail("port %d out of range 1..65535", n)
		}
		return f.checkBounds(n, fail)
	case TypeDuration:
		d, err := time.ParseDuration(value)
		if err != nil {
			if f.Secret {
				return fail("not a duration (secret value withheld)")
			}
			return fail("not a duration: %q", value)
		}
		return f.checkBounds(d.Nanoseconds(), fail)
	case TypeURL:
		u, err := url.Parse(value)
		if err != nil {
			if f.Secret {
				return fail("not a URL (secret value withheld)")
			}
			return fail("not a URL: %q", value)
		}
		if u.Scheme == "" || u.Host == "" {
			if f.Secret {
				return fail("URL must be absolute with host (secret value withheld)")
			}
			return fail("URL must be absolute with host: %q", value)
		}
		return f.checkFormat(value, fail)
	case TypeEnum:
		for _, m := range f.Enum {
			if value == m {
				return nil
			}
		}
		if f.Secret {
			return fail("value not in enum %q (secret value withheld)", f.Enum)
		}
		return fail("value %q not in enum %q", value, f.Enum)
	default:
		return fail("unknown type %q", f.Type)
	}
}

func (f *Field) checkBounds(n int64, fail func(string, ...any) error) error {
	if !f.HasBounds {
		return nil
	}
	if n < f.Min || n > f.Max {
		if f.Secret {
			return fail("value out of bounds %d..%d (secret value withheld)", f.Min, f.Max)
		}
		return fail("value %d out of bounds %d..%d", n, f.Min, f.Max)
	}
	return nil
}

func (f *Field) checkFormat(value string, fail func(string, ...any) error) error {
	if f.Format == "" {
		return nil
	}
	ok, err := regexp.MatchString(f.Format, value)
	if err != nil {
		return fail("Format: invalid regexp: %v", err)
	}
	if !ok {
		if f.Secret {
			return fail("value does not match %q (secret value withheld)", f.Format)
		}
		return fail("value %q does not match %q", value, f.Format)
	}
	return nil
}

// fieldByName resolves a declared field for the typed getters.
func (s Snapshot) fieldByName(name string) *Field {
	for i := range s.fields {
		if s.fields[i].Name == name {
			return &s.fields[i]
		}
	}
	return nil
}

// getterValue is the shared typed-getter preamble: the name must
// be declared, non-secret (secrets are handed off via Ref at the
// broker/grants boundary — Ref returns the raw loaded value and
// is NOT an opaque broker reference; see Snapshot.Ref), never
// through typed reads), non-empty, and declared with the
// getter's type.
func (s Snapshot) getterValue(name string, want FieldType) (string, *Field, error) {
	f := s.fieldByName(name)
	if f == nil {
		return "", nil, fmt.Errorf("config: unknown field %q", name)
	}
	if f.Secret {
		return "", nil, fmt.Errorf("config: field %q is Secret: resolve via Ref at the broker/grants boundary, not typed reads", name)
	}
	v := s.values[name]
	if v == "" {
		return "", nil, fmt.Errorf("config: field %q is unset", name)
	}
	t := f.Type
	if t == "" {
		t = TypeString
	}
	if t != want {
		return "", nil, fmt.Errorf("config: field %q is declared %s, not %s", name, t, want)
	}
	return v, f, nil
}

// GetInt reads a TypeInt field. Values were validated at load;
// the error covers unknown/secret/unset/mistyped names and
// defensive re-parse failures.
func (s Snapshot) GetInt(name string) (int, error) {
	v, _, err := s.getterValue(name, TypeInt)
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("config: field %q: %v", name, err)
	}
	return n, nil
}

// GetBool reads a TypeBool field.
func (s Snapshot) GetBool(name string) (bool, error) {
	v, _, err := s.getterValue(name, TypeBool)
	if err != nil {
		return false, err
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("config: field %q: %v", name, err)
	}
	return b, nil
}

// GetDuration reads a TypeDuration field.
func (s Snapshot) GetDuration(name string) (time.Duration, error) {
	v, _, err := s.getterValue(name, TypeDuration)
	if err != nil {
		return 0, err
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("config: field %q: %v", name, err)
	}
	return d, nil
}

// GetURL reads a TypeURL field (absolute URL with host).
func (s Snapshot) GetURL(name string) (*url.URL, error) {
	v, _, err := s.getterValue(name, TypeURL)
	if err != nil {
		return nil, err
	}
	u, err := url.Parse(v)
	if err != nil {
		return nil, fmt.Errorf("config: field %q: %v", name, err)
	}
	return u, nil
}

// GetPort reads a TypePort field (1..65535).
func (s Snapshot) GetPort(name string) (int, error) {
	v, _, err := s.getterValue(name, TypePort)
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("config: field %q: %v", name, err)
	}
	return n, nil
}
