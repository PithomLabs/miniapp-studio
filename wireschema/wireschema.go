// Package wireschema derives canonical JSON wire schemas from Go
// types (P7-REM-F04, v3 §14.2/§14.3/§20.7). The runtime captures
// shapes at bind/record time and workers compare deployed vs
// recorded before executing (hold on incompatible); admission
// compares statically derived prints across deploys.
//
// Derivation follows encoding/json field rules exactly
// (tags, omissions, and embedding/promotion); agent-tool metadata
// uses a separate versioned representation. Custom marshalers and
// unknowable shapes become OPAQUE nodes keyed by type identity (fail
// closed on change, stable when identical). Comparison implements
// consumer compatibility for old-bytes-into-new-type: removed fields
// allow (ignored), added POINTER fields allow (nil is loud or
// handled, never silently wrong), added VALUE fields HOLD
// (silent zero-value hazard), kind/type/attrition changes
// HOLD, identical opaques allow.
package wireschema

import (
	"crypto/sha256"
	"encoding"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"
)

// SerializationVersion pins the wire scheme every schema
// describes (a scheme change fails every comparison loudly —
// never silently reinterprets across schemes).
const SerializationVersion = "json/v1"

// SerializationVersionV2 is the explicit format marker for the separate
// json/v2 schema envelope. The envelope deliberately uses "format", not
// "version": the published v0.2.10 reader accepts any non-empty version and
// would otherwise decode json/v2 nodes while ignoring fixed-array metadata.
const SerializationVersionV2 = "json/v2"

// Kinds in canonical schemas.
const (
	KindString = "string"
	KindBool   = "bool"
	KindNumber = "number" // all int/uint/float kinds on the wire
	KindObject = "object"
	KindArray  = "array"  // slices + arrays (Len set iff fixed)
	KindMap    = "map"    // JSON objects with open keys
	KindAny    = "any"    // interface{} — accepts everything
	KindOpaque = "opaque" // custom marshaler / unknowable — type-ID keyed
)

// Node is one canonical schema node.
type Node struct {
	Kind       string `json:"kind"`
	Nullable   bool   `json:"nullable,omitempty"`   // pointer (absent→nil, never silently wrong)
	StringNums bool   `json:"stringNums,omitempty"` // `,string` modifier (distinct wire form)
	Len        int    `json:"len,omitempty"`        // fixed array length (arrays only; -1 omitted→slice)
	Fields     []Node `json:"fields,omitempty"`     // object (sorted by Name)
	Elem       *Node  `json:"elem,omitempty"`       // array/map element
	Opaque     string `json:"opaque,omitempty"`     // opaque type identity (pkgpath.Name)
	Name       string `json:"name,omitempty"`       // wire name (object fields only)
}

// Schema is a versioned root node.
type Schema struct {
	Version string `json:"version"`
	Root    Node   `json:"root"`
}

// SchemaV2 explicitly opts into fixed-array identity in persisted wire
// schemas. It is a separate public type and uses a distinct "format" envelope
// with no "version" key, so the actual v0.2.10 reader fails its missing-version
// check instead of silently dropping v2-only metadata. The v0.2.10 reader does
// accept any non-empty "version" value, so a "version":"json/v2" document would
// not be safe.
type SchemaV2 struct {
	Format string `json:"format"`
	Root   NodeV2 `json:"root"`
}

// NodeV2 is the json/v2 node representation. Fixed distinguishes [0]T
// from []T, a distinction the stable json/v1 Node cannot encode.
type NodeV2 struct {
	Kind       string   `json:"kind"`
	Nullable   bool     `json:"nullable,omitempty"`
	Omittable  bool     `json:"-"` // runtime metadata for strict tool schemas; not part of wire identity
	StringNums bool     `json:"stringNums,omitempty"`
	Len        int      `json:"len,omitempty"`
	Fixed      bool     `json:"fixed,omitempty"`
	Fields     []NodeV2 `json:"fields,omitempty"`
	Elem       *NodeV2  `json:"elem,omitempty"`
	Opaque     string   `json:"opaque,omitempty"`
	Name       string   `json:"name,omitempty"`
}

// Fingerprint returns the canonical-content digest for a json/v2 schema.
func (s SchemaV2) Fingerprint() string {
	raw, _ := json.Marshal(s)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// Fingerprint is the canonical-content digest (compare across
// deploys; same bytes ⟺ same wire contract).
func (s Schema) Fingerprint() string {
	raw, _ := json.Marshal(s)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// HasOpenNode reports whether the schema contains a node that can carry
// undeclared data past a typed projection: `any`, an open map, or an opaque
// custom marshaler. A closed projection (object/array/scalar of closed nodes)
// returns false.
func HasOpenNode(s Schema) bool { return nodeOpen(s.Root) }

func nodeOpen(n Node) bool {
	switch n.Kind {
	case KindAny, KindMap, KindOpaque:
		return true
	case KindObject:
		for _, f := range n.Fields {
			if nodeOpen(f) {
				return true
			}
		}
	case KindArray:
		if n.Elem != nil && nodeOpen(*n.Elem) {
			return true
		}
	}
	return false
}

// Marshal renders the canonical JSON (persisted in intake /
// marker / evidence records — the recorded side of worker
// comparisons).
func (s Schema) Marshal() string {
	raw, _ := json.Marshal(s)
	return string(raw)
}

// Marshal renders an explicitly versioned json/v2 schema.
func (s SchemaV2) Marshal() string {
	raw, _ := json.Marshal(s)
	return string(raw)
}

// Parse decodes a persisted json/v1 schema (fail-closed on garbage).
// It retains v0.2.10's reader semantics: any non-empty version and root
// kind are accepted. The opt-in json/v2 envelope deliberately has no
// "version" field, so this reader rejects it as malformed instead of
// ignoring its fixed-array metadata.
func Parse(raw string) (Schema, error) {
	var s Schema
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return Schema{}, err
	}
	if s.Version == "" || s.Root.Kind == "" {
		return Schema{}, fmt.Errorf("wireschema: malformed schema")
	}
	return s, nil
}

// ParseV2 decodes only an explicitly versioned json/v2 schema.
func ParseV2(raw string) (SchemaV2, error) {
	var s SchemaV2
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return SchemaV2{}, err
	}
	if s.Format != SerializationVersionV2 {
		return SchemaV2{}, fmt.Errorf("wireschema: malformed or unsupported json/v2 schema")
	}
	if err := ValidateV2(s); err != nil {
		return SchemaV2{}, fmt.Errorf("wireschema: malformed json/v2 schema: %w", err)
	}
	return s, nil
}

// ValidateV2 checks a json/v2 schema for malformed or impossible node
// metadata. Callers must not persist an invalid schema.
func ValidateV2(s SchemaV2) error {
	if s.Format != SerializationVersionV2 {
		return fmt.Errorf("format %q is not %q", s.Format, SerializationVersionV2)
	}
	if s.Root.Kind == "" {
		return fmt.Errorf("root kind missing")
	}
	return validateV2Node(s.Root)
}

func validateV2Node(n NodeV2) error {
	switch n.Kind {
	case KindString, KindBool, KindNumber, KindObject, KindArray, KindMap, KindAny, KindOpaque:
	default:
		return fmt.Errorf("unknown kind %q", n.Kind)
	}
	if n.Len < 0 {
		return fmt.Errorf("negative fixed array length %d", n.Len)
	}
	if n.Fixed && n.Kind != KindArray {
		return fmt.Errorf("fixed marker on non-array kind %q", n.Kind)
	}
	if n.Len > 0 && (!n.Fixed || n.Kind != KindArray) {
		return fmt.Errorf("fixed array length %d without array fixed marker", n.Len)
	}
	if n.Kind == KindArray && n.Elem == nil {
		return fmt.Errorf("array element shape missing")
	}
	if n.Kind == KindMap && n.Elem == nil {
		return fmt.Errorf("map element shape missing")
	}
	if len(n.Fields) > 0 && n.Kind != KindObject {
		return fmt.Errorf("fields on non-object kind %q", n.Kind)
	}
	if n.Kind == KindOpaque && n.Opaque == "" {
		return fmt.Errorf("opaque type identity missing")
	}
	if n.Kind != KindOpaque && n.Opaque != "" {
		return fmt.Errorf("opaque type identity on non-opaque kind %q", n.Kind)
	}
	if n.Kind != KindArray && n.Kind != KindMap && n.Elem != nil {
		return fmt.Errorf("element shape on non-container kind %q", n.Kind)
	}
	seenFields := make(map[string]bool, len(n.Fields))
	for _, field := range n.Fields {
		if field.Name == "" {
			return fmt.Errorf("object field name missing")
		}
		if seenFields[field.Name] {
			return fmt.Errorf("duplicate object field %q", field.Name)
		}
		seenFields[field.Name] = true
		if err := validateV2Node(field); err != nil {
			return fmt.Errorf("field %q: %w", field.Name, err)
		}
	}
	if n.Elem != nil {
		if err := validateV2Node(*n.Elem); err != nil {
			return fmt.Errorf("element: %w", err)
		}
	}
	return nil
}

var (
	marshalerType   = reflect.TypeOf((*json.Marshaler)(nil)).Elem()
	unmarshalerType = reflect.TypeOf((*json.Unmarshaler)(nil)).Elem()
)

// Of derives the canonical schema for t (a value or pointer
// type; nil ⟹ error — callers record NULL, never an empty).
func Of(t reflect.Type) (Schema, error) {
	if t == nil {
		return Schema{}, fmt.Errorf("wireschema: nil type")
	}
	n, err := nodeOf(t, map[reflect.Type]bool{})
	if err != nil {
		return Schema{}, err
	}
	return Schema{Version: SerializationVersion, Root: n.wireNode()}, nil
}

// OfV2 derives an explicitly opted-in json/v2 schema. Consumers that
// persist this result must negotiate json/v2 support. The separate format
// envelope has no "version" key, so v0.2.10 readers fail their missing-version
// check instead of misreading [0]T as []T.
func OfV2(t reflect.Type) (SchemaV2, error) {
	s, err := ofV2(t)
	if err != nil {
		return SchemaV2{}, err
	}
	if err := ValidateV2(s); err != nil {
		return SchemaV2{}, fmt.Errorf("wireschema: derived invalid json/v2 schema: %w", err)
	}
	return s, nil
}

func ofV2(t reflect.Type) (SchemaV2, error) {
	if t == nil {
		return SchemaV2{}, fmt.Errorf("wireschema: nil type")
	}
	n, err := nodeOf(t, map[reflect.Type]bool{})
	if err != nil {
		return SchemaV2{}, err
	}
	return SchemaV2{Format: SerializationVersionV2, Root: n.wireNodeV2()}, nil
}

// OfValue derives from a value (nil ⟹ error).
func OfValue(v any) (Schema, error) {
	if v == nil {
		return Schema{}, fmt.Errorf("wireschema: nil value")
	}
	return Of(reflect.TypeOf(v))
}

// MustOf panics on derivation failure (bind-time capture of
// static types — a failure is a programming bug, loud at
// wire-up, never deferred to workers).
func MustOf(t reflect.Type) Schema {
	s, err := Of(t)
	if err != nil {
		panic(fmt.Sprintf("wireschema: %v", err))
	}
	return s
}

// derivedNode carries both stable v1 wire information and richer agent-tool
// metadata without changing the public Node field contract.
type derivedNode struct {
	Kind       string
	Nullable   bool
	Omittable  bool
	StringNums bool
	Len        int
	Fixed      bool
	Fields     []derivedNode
	Elem       *derivedNode
	Opaque     string
	Name       string
}

func (d derivedNode) wireNode() Node {
	n := Node{Kind: d.Kind, Nullable: d.Nullable, StringNums: d.StringNums, Len: d.Len, Opaque: d.Opaque, Name: d.Name}
	if len(d.Fields) > 0 {
		n.Fields = make([]Node, len(d.Fields))
		for i := range d.Fields {
			n.Fields[i] = d.Fields[i].wireNode()
		}
	}
	if d.Elem != nil {
		elem := d.Elem.wireNode()
		n.Elem = &elem
	}
	return n
}

func (d derivedNode) wireNodeV2() NodeV2 {
	n := NodeV2{
		Kind: d.Kind, Nullable: d.Nullable, Omittable: d.Omittable, StringNums: d.StringNums,
		Len: d.Len, Fixed: d.Fixed, Opaque: d.Opaque, Name: d.Name,
	}
	if len(d.Fields) > 0 {
		n.Fields = make([]NodeV2, len(d.Fields))
		for i := range d.Fields {
			n.Fields[i] = d.Fields[i].wireNodeV2()
		}
	}
	if d.Elem != nil {
		elem := d.Elem.wireNodeV2()
		n.Elem = &elem
	}
	return n
}

// nodeOf derives one node. seen guards recursive types (a
// cycle back-edges to opaque — finite, fail-closed on change).
func nodeOf(t reflect.Type, seen map[reflect.Type]bool) (derivedNode, error) {
	nullable := false
	for t.Kind() == reflect.Pointer {
		nullable = true
		t = t.Elem()
	}
	// Custom marshalers own their wire form (unknowable
	// statically — time.Time et al.): opaque by type ID.
	if reflect.PointerTo(t).Implements(marshalerType) ||
		reflect.PointerTo(t).Implements(unmarshalerType) ||
		t.Implements(marshalerType) || t.Implements(unmarshalerType) {
		n := derivedNode{Kind: KindOpaque, Nullable: nullable, Opaque: typeID(t)}
		return n, nil
	}
	switch t.Kind() {
	case reflect.String:
		return derivedNode{Kind: KindString, Nullable: nullable}, nil
	case reflect.Bool:
		return derivedNode{Kind: KindBool, Nullable: nullable}, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return derivedNode{Kind: KindNumber, Nullable: nullable}, nil
	case reflect.Interface:
		if t.NumMethod() == 0 {
			return derivedNode{Kind: KindAny, Nullable: nullable}, nil
		}
		return derivedNode{Kind: KindOpaque, Nullable: nullable, Opaque: typeID(t)}, nil
	case reflect.Slice:
		e, err := nodeOf(t.Elem(), seen)
		if err != nil {
			return derivedNode{}, err
		}
		return derivedNode{Kind: KindArray, Nullable: nullable, Elem: &e}, nil
	case reflect.Array:
		e, err := nodeOf(t.Elem(), seen)
		if err != nil {
			return derivedNode{}, err
		}
		return derivedNode{Kind: KindArray, Nullable: nullable, Len: t.Len(), Fixed: true, Elem: &e}, nil
	case reflect.Map:
		if t.Key().Kind() != reflect.String {
			return derivedNode{Kind: KindOpaque, Nullable: nullable, Opaque: typeID(t)}, nil
		}
		e, err := nodeOf(t.Elem(), seen)
		if err != nil {
			return derivedNode{}, err
		}
		return derivedNode{Kind: KindMap, Nullable: nullable, Elem: &e}, nil
	case reflect.Struct:
		if seen[t] {
			return derivedNode{Kind: KindOpaque, Nullable: nullable, Opaque: typeID(t)}, nil
		}
		// Takeover: an untagged anonymous field implementing
		// Marshaler/TextMarshaler makes the WHOLE struct
		// marshal as that field's form (siblings dropped —
		// verified empirically against encoding/json). The
		// wire form is custom ⇒ opaque by struct ID.
		if hasTakeover(t) {
			return derivedNode{Kind: KindOpaque, Nullable: nullable, Opaque: typeID(t)}, nil
		}
		seen[t] = true
		fields, err := structFields(t, seen)
		if err != nil {
			return derivedNode{}, err
		}
		delete(seen, t)
		return derivedNode{Kind: KindObject, Nullable: nullable, Fields: fields}, nil
	default:
		// Chan/func/unsafe.Pointer/invalid: unmarshalable —
		// opaque (fail closed downstream, never assumed).
		return derivedNode{Kind: KindOpaque, Nullable: nullable, Opaque: typeID(t)}, nil
	}
}

// typeID keys opaque nodes (same ID ⟺ same marshal code —
// stable across deploys of the same type).
func typeID(t reflect.Type) string {
	if t.PkgPath() == "" {
		return t.String()
	}
	return t.PkgPath() + "." + t.Name()
}

var textMarshalerType = reflect.TypeOf((*encoding.TextMarshaler)(nil)).Elem()

// hasTakeover reports an untagged anonymous Marshaler/TextMarshaler.
func hasTakeover(t reflect.Type) bool {
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.Anonymous || f.Tag.Get("json") != "" {
			continue
		}
		ft := f.Type
		if ft.Implements(marshalerType) || ft.Implements(textMarshalerType) ||
			reflect.PointerTo(ft).Implements(marshalerType) ||
			reflect.PointerTo(ft).Implements(textMarshalerType) {
			return true
		}
	}
	return false
}

// structFields implements encoding/json field resolution:
// tags (name, "-" skip, ",string"), untagged Go names,
// anonymous promotion (breadth-first, shallower wins, exact
// matches beat tagged at equal depth), unexported skipped
// (except embedded structs, whose exported fields promote).
func structFields(t reflect.Type, seen map[reflect.Type]bool) ([]derivedNode, error) {
	type candidate struct {
		name       string
		ftype      reflect.Type
		stringNums bool
		omittable  bool
		tagged     bool
	}
	// Breadth-first collection by depth (anonymous nesting).
	type item struct {
		c     candidate
		depth int
	}
	grouped := map[string][]item{}
	var walk func(rt reflect.Type, depth int)
	walk = func(rt reflect.Type, depth int) {
		for i := 0; i < rt.NumField(); i++ {
			f := rt.Field(i)
			// Untagged embedded struct (or pointer to one):
			// promote (even unexported — encoding/json
			// promotes its exported fields).
			if f.Anonymous && f.Tag.Get("json") == "" &&
				(f.Type.Kind() == reflect.Struct ||
					(f.Type.Kind() == reflect.Pointer && f.Type.Elem().Kind() == reflect.Struct)) {
				et := f.Type
				if et.Kind() == reflect.Pointer {
					et = et.Elem()
				}
				walk(et, depth+1)
				continue
			}
			if f.PkgPath != "" && !f.Anonymous {
				continue // unexported, non-embedded: invisible
			}
			tag := f.Tag.Get("json")
			if tag == "-" {
				continue
			}
			name := f.Name
			tagged := false
			stringNums := false
			omittable := false
			if tag != "" {
				parts := strings.Split(tag, ",")
				if parts[0] != "" {
					name = parts[0]
					tagged = true
				}
				for _, o := range parts[1:] {
					if o == "string" {
						stringNums = true
					}
					if o == "omitempty" || o == "omitzero" {
						omittable = true
					}
				}
			}
			grouped[name] = append(grouped[name], item{candidate{name, f.Type, stringNums, omittable, tagged}, depth})
		}
	}
	walk(t, 0)
	names := make([]string, 0, len(grouped))
	for n := range grouped {
		names = append(names, n)
	}
	sort.Strings(names)
	var out []derivedNode
	for _, n := range names {
		items := grouped[n]
		// Shallowest wins; ties: exactly one tagged wins;
		// multiple untagged or multiple tagged at min depth
		// annihilate (encoding/json drops the field).
		min := items[0].depth
		for _, it := range items[1:] {
			if it.depth < min {
				min = it.depth
			}
		}
		var atMin []item
		for _, it := range items {
			if it.depth == min {
				atMin = append(atMin, it)
			}
		}
		if len(atMin) > 1 {
			tagged := 0
			for _, it := range atMin {
				if it.c.tagged {
					tagged++
				}
			}
			if tagged != 1 {
				continue // annihilated — invisible on the wire
			}
			for _, it := range atMin {
				if it.c.tagged {
					atMin = []item{it}
					break
				}
			}
		}
		winner := atMin[0].c
		fn, err := nodeOf(winner.ftype, seen)
		if err != nil {
			return nil, err
		}
		fn.Name = n
		fn.Omittable = winner.omittable
		// `,string` only affects strings/numbers/bools on the
		// wire (encoding/json errors otherwise — fail closed
		// here by recording it; comparison treats mismatch as
		// breaking).
		if winner.stringNums {
			fn.StringNums = true
		}
		out = append(out, fn)
	}
	return out, nil
}

// Compatible reports whether old-bytes decode soundly into the
// new shape (consumer compatibility). ok=false names the first
// breaking delta (hold, never silently reinterpret).
func Compatible(old, new Schema) (ok bool, reason string) {
	if old.Version != new.Version {
		// The published v0.2.10 reader accepts any non-empty version.
		// Candidate json/v2 therefore uses a separate "format" envelope
		// with no "version", so old readers fail its missing-version check
		// instead of silently dropping fixed-array metadata. Keep the v1
		// and v2 comparison paths isolated.
		return false, fmt.Sprintf("serialization %q → %q (scheme change)", old.Version, new.Version)
	}
	return compatibleNode(old.Root, new.Root, "$")
}

// CompatibleV2 reports json/v2 consumer compatibility. It accepts only
// valid json/v2 inputs; callers must negotiate or explicitly convert schemas
// rather than mixing v1 and v2 records.
func CompatibleV2(old, new SchemaV2) (ok bool, reason string) {
	if err := ValidateV2(old); err != nil {
		return false, fmt.Sprintf("invalid old json/v2 schema: %v", err)
	}
	if err := ValidateV2(new); err != nil {
		return false, fmt.Sprintf("invalid new json/v2 schema: %v", err)
	}
	return compatibleNodeV2(old.Root, new.Root, "$")
}

func compatibleNodeV2(o, n NodeV2, path string) (bool, string) {
	if n.Kind == KindAny {
		return true, ""
	}
	if o.Kind == KindOpaque || n.Kind == KindOpaque {
		if o.Kind == KindOpaque && n.Kind == KindOpaque && o.Opaque == n.Opaque {
			return true, ""
		}
		return false, fmt.Sprintf("%s: opaque %q → %q (unverifiable change)", path, o.Opaque, n.Opaque)
	}
	if o.Kind == KindAny {
		return false, fmt.Sprintf("%s: untyped bytes into %q (unverifiable)", path, n.Kind)
	}
	if o.Kind != n.Kind {
		return false, fmt.Sprintf("%s: kind %q → %q", path, o.Kind, n.Kind)
	}
	if o.StringNums != n.StringNums {
		return false, fmt.Sprintf("%s: ,string %v → %v (distinct wire form)", path, o.StringNums, n.StringNums)
	}
	switch n.Kind {
	case KindObject:
		oldFields := make(map[string]NodeV2, len(o.Fields))
		for _, field := range o.Fields {
			oldFields[field.Name] = field
		}
		newFields := make(map[string]NodeV2, len(n.Fields))
		for _, field := range n.Fields {
			newFields[field.Name] = field
		}
		for name, oldField := range oldFields {
			newField, ok := newFields[name]
			if !ok {
				continue
			}
			if oldField.Nullable != newField.Nullable {
				return false, fmt.Sprintf("%s.%s: nullability %v → %v", path, name, oldField.Nullable, newField.Nullable)
			}
			if ok, reason := compatibleNodeV2(oldField, newField, path+"."+name); !ok {
				return false, reason
			}
		}
		for name, newField := range newFields {
			if _, ok := oldFields[name]; !ok && !newField.Nullable {
				return false, fmt.Sprintf("%s.%s: required field added (old payloads lack it)", path, name)
			}
		}
		return true, ""
	case KindArray:
		if (n.Fixed || n.Len > 0) && (!(o.Fixed || o.Len > 0) || o.Len != n.Len) {
			return false, fmt.Sprintf("%s: array shape fixed=%t len=%d → fixed=%t len=%d", path, o.Fixed, o.Len, n.Fixed, n.Len)
		}
		if o.Elem == nil || n.Elem == nil {
			return false, fmt.Sprintf("%s: array element missing", path)
		}
		return compatibleNodeV2(*o.Elem, *n.Elem, path+"[]")
	case KindMap:
		if o.Elem == nil || n.Elem == nil {
			return false, fmt.Sprintf("%s: map element missing", path)
		}
		return compatibleNodeV2(*o.Elem, *n.Elem, path+"{}")
	default:
		return true, ""
	}
}

func compatibleNode(o, n Node, path string) (bool, string) {
	// Any-shape target accepts everything.
	if n.Kind == KindAny {
		return true, ""
	}
	// Opaque: identical implementations only.
	if o.Kind == KindOpaque || n.Kind == KindOpaque {
		if o.Kind == KindOpaque && n.Kind == KindOpaque && o.Opaque == n.Opaque {
			return true, ""
		}
		return false, fmt.Sprintf("%s: opaque %q → %q (unverifiable change)", path, o.Opaque, n.Opaque)
	}
	// Concrete target reading unknown-shape bytes: unsound.
	if o.Kind == KindAny {
		return false, fmt.Sprintf("%s: untyped bytes into %q (unverifiable)", path, n.Kind)
	}
	if o.Kind != n.Kind {
		return false, fmt.Sprintf("%s: kind %q → %q", path, o.Kind, n.Kind)
	}
	if o.StringNums != n.StringNums {
		return false, fmt.Sprintf("%s: ,string %v → %v (distinct wire form)", path, o.StringNums, n.StringNums)
	}
	switch n.Kind {
	case KindObject:
		om := map[string]Node{}
		for _, f := range o.Fields {
			om[f.Name] = f
		}
		nm := map[string]Node{}
		for _, f := range n.Fields {
			nm[f.Name] = f
		}
		for name, of := range om {
			nf, ok := nm[name]
			if !ok {
				continue // removed: new code ignores — no misread
			}
			if of.Nullable != nf.Nullable {
				return false, fmt.Sprintf("%s.%s: nullability %v → %v", path, name, of.Nullable, nf.Nullable)
			}
			if ok, reason := compatibleNode(of, nf, path+"."+name); !ok {
				return false, reason
			}
		}
		for name, nf := range nm {
			if _, ok := om[name]; !ok {
				// Added: pointer (nil-able) allows — worst
				// case a loud nil dereference, never a
				// silent wrong zero. Added values HOLD.
				if !nf.Nullable {
					return false, fmt.Sprintf("%s.%s: required field added (old payloads lack it)", path, name)
				}
			}
		}
		return true, ""
	case KindArray:
		// New slice accepts any old array/slice (decodes
		// fully). New fixed array: the old element count is
		// unknown statically — zero-pad or truncate would be
		// silent — so only identical lengths pass.
		if n.Len != 0 && o.Len != n.Len {
			return false, fmt.Sprintf("%s: array length %d → %d", path, o.Len, n.Len)
		}
		if o.Elem == nil || n.Elem == nil {
			return false, fmt.Sprintf("%s: array element missing", path)
		}
		return compatibleNode(*o.Elem, *n.Elem, path+"[]")
	case KindMap:
		if o.Elem == nil || n.Elem == nil {
			return false, fmt.Sprintf("%s: map element missing", path)
		}
		return compatibleNode(*o.Elem, *n.Elem, path+"{}")
	default:
		return true, ""
	}
}
