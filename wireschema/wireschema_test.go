package wireschema

import (
	"encoding/json"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

// v0210Schema is copied from the public json/v1 reader shape in
// v0.2.10. Keep this fixture reader stable for producer compatibility.
type v0210Schema struct {
	Version string    `json:"version"`
	Root    v0210Node `json:"root"`
}

type v0210Node struct {
	Kind       string      `json:"kind"`
	Nullable   bool        `json:"nullable,omitempty"`
	StringNums bool        `json:"stringNums,omitempty"`
	Len        int         `json:"len,omitempty"`
	Fields     []v0210Node `json:"fields,omitempty"`
	Elem       *v0210Node  `json:"elem,omitempty"`
	Opaque     string      `json:"opaque,omitempty"`
	Name       string      `json:"name,omitempty"`
}

// TestDeriveEquivMarshal: derived wire names MUST equal the
// keys encoding/json actually emits (the derivation shadows
// the stdlib field rules exactly — drift here is silent
// mis-shaping downstream).
func TestDeriveEquivMarshal(t *testing.T) {
	type Inner struct {
		A string `json:"a"`
		B int    `json:"b,omitempty"`
	}
	type Embedded struct {
		E string `json:"e"`
	}
	type hidden struct {
		H string `json:"h"`
	}
	type Torture struct {
		Tagged    string         `json:"tagged"`
		Skipped   string         `json:"-"`
		Untagged  int            // wire name "Untagged"
		Ptr       *string        `json:"ptr"`
		StrNum    int            `json:"strnum,string"`
		Nested    Inner          `json:"nested"`
		NestedPtr *Inner         `json:"nested_ptr"`
		Anything  any            `json:"anything"`
		Map       map[string]int `json:"map"`
		Slice     []string       `json:"slice"`
		Arr       [2]int         `json:"arr"`
		When      time.Time      `json:"when"`
		Embedded                 // promotes "e"
		hidden                   // promotes "h" (unexported embedded struct)
		// NOTE: no duplicate-tag field here — vet rejects dup
		// tags in source. The annihilation case lives in
		// TestDeriveDupTagAnnihilation (StructOf-built type).
	}
	s, err := Of(reflect.TypeOf(Torture{}))
	if err != nil {
		t.Fatal(err)
	}
	p := "x"
	v := Torture{Tagged: "t", Untagged: 1, Ptr: &p, StrNum: 2,
		Nested: Inner{A: "a"}, NestedPtr: &Inner{}, Anything: 1,
		Map: map[string]int{"k": 1}, Slice: []string{"s"}, When: time.Now(),
		Embedded: Embedded{E: "e"}}
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	// hidden.H does not marshal (unexported embedded STRUCT
	// promotes only if... — see below; compare exactly).
	var derived []string
	fields := map[string]Node{}
	for _, f := range s.Root.Fields {
		derived = append(derived, f.Name)
		fields[f.Name] = f
	}
	sort.Strings(derived)
	var emitted []string
	for k := range got {
		emitted = append(emitted, k)
	}
	sort.Strings(emitted)
	if strings.Join(derived, ",") != strings.Join(emitted, ",") {
		t.Fatalf("derived=%v emitted=%v", derived, emitted)
	}
	// Spot-check node attributes.
	if f := fields["ptr"]; !f.Nullable || f.Kind != KindString {
		t.Fatalf("ptr=%+v", f)
	}
	if f := fields["strnum"]; !f.StringNums || f.Kind != KindNumber {
		t.Fatalf("strnum=%+v", f)
	}
	if f := fields["when"]; f.Kind != KindOpaque {
		t.Fatalf("when=%+v (time.Time must be opaque)", f)
	}
	if f := fields["arr"]; f.Kind != KindArray || f.Len != 2 {
		t.Fatalf("arr=%+v", f)
	}
	if f := fields["nested"]; len(f.Fields) != 2 {
		t.Fatalf("nested fields=%+v", f.Fields)
	}
	if f := fields["anything"]; f.Kind != KindAny {
		t.Fatalf("anything=%+v", f)
	}
}

func TestNodeUnkeyedLiteralRemainsSourceCompatible(t *testing.T) {
	// This is the v0.2.10 exported Node field contract. Keep the
	// unkeyed literal compiling for downstream users.
	n := Node{KindString, false, false, 0, nil, nil, "", ""}
	if n.Kind != KindString {
		t.Fatalf("node=%+v", n)
	}
}

func TestDefaultSchemaRemainsReadableByV0210(t *testing.T) {
	// v0.2.10 published this exact json/v1 reader shape. The real
	// published module is exercised by scripts/release/compat-v0210.sh;
	// this unit check pins the envelope and field layout it accepts.
	type request struct {
		ID string `json:"id"`
	}
	s, err := Of(reflect.TypeOf(request{}))
	if err != nil {
		t.Fatal(err)
	}
	if s.Version != "json/v1" {
		t.Fatalf("default schema version=%q, want json/v1", s.Version)
	}
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := Parse(string(raw))
	if err != nil || parsed.Version != SerializationVersion {
		t.Fatalf("new json/v1 reader rejected v0.2.10 output: parsed=%+v err=%v", parsed, err)
	}

	// This reader has exactly the json/v1 Node fields shipped in
	// v0.2.10. A real old consumer can still decode new default output.
	var old v0210Schema
	if err := json.Unmarshal(raw, &old); err != nil {
		t.Fatalf("v0.2.10 reader rejected default schema: %v", err)
	}
	if old.Version != "json/v1" || old.Root.Kind != KindObject || len(old.Root.Fields) != 1 || old.Root.Fields[0].Name != "id" {
		t.Fatalf("decoded v0.2.10 schema=%+v", old)
	}
}

func TestParseRetainsV0210VersionSemantics(t *testing.T) {
	// v0.2.10 Parse accepted any non-empty version with a root kind.
	// Retain that reader behavior for legacy json/v1 records.
	raw := `{"version":"legacy/v0","root":{"kind":"string"}}`
	parsed, err := Parse(raw)
	if err != nil || parsed.Version != "legacy/v0" || parsed.Root.Kind != KindString {
		t.Fatalf("Parse did not retain v0.2.10 version semantics: parsed=%+v err=%v", parsed, err)
	}
	// The in-memory SchemaV2 marker has no legacy version key, so the v1
	// reader rejects it if accidentally marshaled.
	inMemoryV2 := `{"format":"json/v2","root":{"kind":"string"}}`
	if _, err := Parse(inMemoryV2); err == nil {
		t.Fatal("Parse accepted the versionless in-memory v2 marker")
	}
}

func TestZeroArrayMarkerIsOptInAndDoesNotChangeV0210Wire(t *testing.T) {
	fixedWire, err := Of(reflect.TypeOf([0]string{}))
	if err != nil {
		t.Fatal(err)
	}
	sliceWire, err := Of(reflect.TypeOf([]string{}))
	if err != nil {
		t.Fatal(err)
	}
	if fixedWire.Version != "json/v1" || sliceWire.Version != "json/v1" {
		t.Fatalf("default versions fixed=%q slice=%q", fixedWire.Version, sliceWire.Version)
	}
	fixedRaw, err := json.Marshal(fixedWire)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(fixedRaw), `"fixed"`) {
		t.Fatalf("opt-in fixed marker leaked into v0.2.10 default wire: %s", fixedRaw)
	}
	var old v0210Schema
	if err := json.Unmarshal(fixedRaw, &old); err != nil {
		t.Fatalf("v0.2.10 reader rejected default fixed-array schema: %v", err)
	}

	fixedTool, err := OfV2(reflect.TypeOf([0]string{}))
	if err != nil {
		t.Fatal(err)
	}
	sliceTool, err := OfV2(reflect.TypeOf([]string{}))
	if err != nil {
		t.Fatal(err)
	}
	if fixedTool.Format != SerializationVersionV2 || !fixedTool.Root.Fixed || sliceTool.Root.Fixed {
		t.Fatalf("in-memory tool schemas did not preserve fixed-array identity: fixed=%+v slice=%+v", fixedTool.Root, sliceTool.Root)
	}
	if err := ValidateV2(fixedTool); err != nil {
		t.Fatalf("fixed tool schema invalid: %v", err)
	}
	if err := ValidateV2(sliceTool); err != nil {
		t.Fatalf("slice tool schema invalid: %v", err)
	}
	malformedFixed := SchemaV2{Format: SerializationVersionV2, Root: NodeV2{
		Kind: KindArray, Len: 2, Elem: &NodeV2{Kind: KindString},
	}}
	if err := ValidateV2(malformedFixed); err == nil {
		t.Fatal("validator accepted a fixed length without the fixed marker")
	}
	v2Raw, err := json.Marshal(fixedTool)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(string(v2Raw)); err == nil {
		t.Fatal("json/v1 reader accepted the in-memory v2 marker")
	}
}

func TestValidateV2RejectsMalformedShapes(t *testing.T) {
	for name, root := range map[string]NodeV2{
		"array-no-elem":            {Kind: KindArray},
		"map-no-elem":              {Kind: KindMap},
		"fields-on-scalar":         {Kind: KindString, Fields: []NodeV2{{Name: "x", Kind: KindString}}},
		"opaque-no-id":             {Kind: KindOpaque},
		"negative-len":             {Kind: KindArray, Fixed: true, Len: -1, Elem: &NodeV2{Kind: KindString}},
		"fixed-len-without-marker": {Kind: KindArray, Len: 2, Elem: &NodeV2{Kind: KindString}},
		"fixed-marker-on-scalar":   {Kind: KindString, Fixed: true},
		"duplicate-fields": {Kind: KindObject, Fields: []NodeV2{
			{Name: "x", Kind: KindString}, {Name: "x", Kind: KindNumber},
		}},
	} {
		s := SchemaV2{Format: SerializationVersionV2, Root: root}
		if err := ValidateV2(s); err == nil {
			t.Errorf("%s: ValidateV2 accepted malformed schema", name)
		}
	}
}

func TestOmitzeroKeepsV1StableAndMarksV2Omittable(t *testing.T) {
	type withOmitzero struct {
		Required string `json:"required"`
		Optional string `json:"optional,omitzero"`
	}
	type plain struct {
		Required string `json:"required"`
		Optional string `json:"optional"`
	}
	v1, err := Of(reflect.TypeOf(withOmitzero{}))
	if err != nil {
		t.Fatal(err)
	}
	plainV1, err := Of(reflect.TypeOf(plain{}))
	if err != nil {
		t.Fatal(err)
	}
	if v1.Marshal() != plainV1.Marshal() {
		t.Fatalf("omitzero changed json/v1 output:\n got %s\nwant %s", v1.Marshal(), plainV1.Marshal())
	}
	v2, err := OfV2(reflect.TypeOf(withOmitzero{}))
	if err != nil {
		t.Fatal(err)
	}
	fields := map[string]NodeV2{}
	for _, field := range v2.Root.Fields {
		fields[field.Name] = field
	}
	if fields["required"].Omittable || !fields["optional"].Omittable {
		t.Fatalf("omitzero was not retained as runtime omission metadata: %+v", fields)
	}
}

func TestVersionedSchemaV2KeepsOmissionAndZeroArrayShape(t *testing.T) {
	type request struct {
		Required string    `json:"required"`
		Optional string    `json:"optional,omitempty"`
		Zero     [0]string `json:"zero"`
		Slice    []string  `json:"slice"`
	}
	s, err := OfV2(reflect.TypeOf(request{}))
	if err != nil {
		t.Fatal(err)
	}
	if s.Format != SerializationVersionV2 {
		t.Fatalf("schema format=%q, want %q", s.Format, SerializationVersionV2)
	}
	if err := ValidateV2(s); err != nil {
		t.Fatalf("derived tool schema invalid: %v", err)
	}
	fields := map[string]NodeV2{}
	for _, field := range s.Root.Fields {
		fields[field.Name] = field
	}
	if fields["required"].Omittable || !fields["optional"].Omittable {
		t.Fatalf("omission metadata was not preserved: %+v", fields)
	}
	if !fields["zero"].Fixed || fields["zero"].Len != 0 || fields["slice"].Fixed {
		t.Fatalf("zero array/slice were conflated: %+v", fields)
	}
}

// TestDeriveDupTagAnnihilation pins duplicate-tag behavior:
// two fields with the same json tag at the same depth
// annihilate (encoding/json drops both). The type is built
// with reflect.StructOf because vet rejects dup tags in
// source — the runtime semantics are identical (tags resolve
// from the type, however constructed). Same harness as
// TestDeriveEquivMarshal: derived keys must equal emitted keys.
func TestDeriveDupTagAnnihilation(t *testing.T) {
	dup := reflect.StructOf([]reflect.StructField{
		{Name: "Tagged", Type: reflect.TypeOf(""), Tag: `json:"tagged"`},
		{Name: "Shadow", Type: reflect.TypeOf(""), Tag: `json:"tagged"`},
		{Name: "Kept", Type: reflect.TypeOf(""), Tag: `json:"kept"`},
	})
	s, err := Of(dup)
	if err != nil {
		t.Fatal(err)
	}
	v := reflect.New(dup).Elem()
	v.FieldByName("Tagged").SetString("t")
	v.FieldByName("Shadow").SetString("s")
	v.FieldByName("Kept").SetString("k")
	raw, err := json.Marshal(v.Interface())
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	var derived []string
	for _, f := range s.Root.Fields {
		derived = append(derived, f.Name)
	}
	sort.Strings(derived)
	var emitted []string
	for k := range got {
		emitted = append(emitted, k)
	}
	sort.Strings(emitted)
	if strings.Join(derived, ",") != strings.Join(emitted, ",") {
		t.Fatalf("derived=%v emitted=%v", derived, emitted)
	}
	if len(derived) != 1 || derived[0] != "kept" {
		t.Fatalf("derived=%v (want exactly [kept] — dup tags must annihilate)", derived)
	}
}

// TestEmbeddedTimeBehavior pins what encoding/json does with
// an embedded time.Time: the marshaler TAKES OVER (the whole
// struct emits as the time string; siblings dropped — verified
// empirically). The derivation matches with struct-level opaque.
func TestEmbeddedTimeBehavior(t *testing.T) {
	type WithEmbedded struct {
		time.Time
		X string `json:"x"`
	}
	raw, err := json.Marshal(WithEmbedded{Time: time.Unix(0, 0).UTC(), X: "y"})
	if err != nil {
		t.Fatal(err)
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatalf("embedded time does not emit a bare string: %s", raw)
	}
	derived, err := Of(reflect.TypeOf(WithEmbedded{}))
	if err != nil {
		t.Fatal(err)
	}
	if derived.Root.Kind != KindOpaque {
		t.Fatalf("derived=%+v (want struct-level opaque)", derived.Root)
	}
	// Same struct twice: opaque-identical allows.
	again, _ := Of(reflect.TypeOf(WithEmbedded{}))
	if ok, _ := Compatible(derived, again); !ok {
		t.Fatal("identical takeover structs HELD")
	}
}

type upper string

func (u upper) MarshalJSON() ([]byte, error) { return json.Marshal(strings.ToUpper(string(u))) }
func (u *upper) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	*u = upper(strings.ToLower(s))
	return nil
}

func shapeOf[T any]() Schema {
	t := reflect.TypeOf((*T)(nil)).Elem()
	s, err := Of(t)
	if err != nil {
		panic(err)
	}
	return s
}

// TestCompatMatrix: every rule, both polarities.
func TestCompatMatrix(t *testing.T) {
	type Base struct {
		A string `json:"a"`
		B int    `json:"b"`
	}
	type AddedPtr struct {
		A string  `json:"a"`
		B int     `json:"b"`
		C *string `json:"c"`
	}
	type AddedVal struct {
		A string `json:"a"`
		B int    `json:"b"`
		C string `json:"c"`
	}
	type Removed struct {
		A string `json:"a"`
	}
	type Renamed struct {
		A string `json:"a"`
		Z int    `json:"b2"`
	}
	type Retagged struct {
		A string `json:"a"`
		B int    `json:"bee"`
	}
	type TypeChg struct {
		A string `json:"a"`
		B string `json:"b"`
	}
	type Widen struct {
		A string `json:"a"`
		B int64  `json:"b"`
	}
	type NullFlip struct {
		A string `json:"a"`
		B *int   `json:"b"`
	}
	type Inner1 struct {
		X string `json:"x"`
	}
	type Inner2 struct {
		X string `json:"x"`
		Y int    `json:"y"`
	}
	type Nest1 struct {
		N Inner1 `json:"n"`
	}
	type Nest2 struct {
		N Inner2 `json:"n"`
	}
	type StrNum struct {
		A string `json:"a"`
		B int    `json:"b,string"`
	}
	type SliceV struct {
		L []string `json:"l"`
	}
	type ArrV struct {
		L [2]string `json:"l"`
	}
	type MapV struct {
		M map[string]any `json:"m"`
	}
	type AnyV struct {
		M any `json:"m"`
	}
	type TimeV struct {
		T time.Time `json:"t"`
	}
	type StrV struct {
		T string `json:"t"`
	}
	type CustomV struct {
		U upper `json:"u"`
	}
	type CustomW struct {
		U upper `json:"u"`
		V int   `json:"v"`
	}
	cases := []struct {
		name     string
		old, new Schema
		wantOK   bool
	}{
		{"identical", shapeOf[Base](), shapeOf[Base](), true},
		{"added-pointer", shapeOf[Base](), shapeOf[AddedPtr](), true},
		{"added-value", shapeOf[Base](), shapeOf[AddedVal](), false},
		{"removed", shapeOf[Base](), shapeOf[Removed](), true},
		{"renamed", shapeOf[Base](), shapeOf[Renamed](), false},
		{"retagged", shapeOf[Base](), shapeOf[Retagged](), false},
		{"type-change", shapeOf[Base](), shapeOf[TypeChg](), false},
		{"widen-int64", shapeOf[Base](), shapeOf[Widen](), true},
		{"nullability-flip", shapeOf[Base](), shapeOf[NullFlip](), false},
		{"nested-added-value", shapeOf[Nest1](), shapeOf[Nest2](), false},
		{"string-modifier", shapeOf[Base](), shapeOf[StrNum](), false},
		{"slice-to-array", shapeOf[SliceV](), shapeOf[ArrV](), false},
		{"array-to-slice", shapeOf[ArrV](), shapeOf[SliceV](), true},
		{"map-elem-any", shapeOf[MapV](), shapeOf[MapV](), true},
		{"concrete-to-any", shapeOf[MapV](), shapeOf[AnyV](), true},
		{"any-to-concrete", shapeOf[AnyV](), shapeOf[MapV](), false},
		{"time-identical", shapeOf[TimeV](), shapeOf[TimeV](), true},
		{"time-to-string", shapeOf[TimeV](), shapeOf[StrV](), false},
		{"custom-identical", shapeOf[CustomV](), shapeOf[CustomV](), true},
		{"custom-added-value", shapeOf[CustomV](), shapeOf[CustomW](), false},
	}
	for _, c := range cases {
		ok, reason := Compatible(c.old, c.new)
		if ok != c.wantOK {
			t.Errorf("%s: ok=%v reason=%q (want %v)", c.name, ok, reason, c.wantOK)
		}
		if ok && reason != "" {
			t.Errorf("%s: ok with reason %q", c.name, reason)
		}
		if !ok && reason == "" {
			t.Errorf("%s: hold without reason", c.name)
		}
	}
	// Version mismatch always holds.
	a, b := shapeOf[Base](), shapeOf[Base]()
	b.Version = "json/v3"
	if ok, _ := Compatible(a, b); ok {
		t.Error("version mismatch ALLOWED")
	}
}

// TestCanonicalStable: same type ⟹ byte-identical schema;
// round-trip preserves; fingerprints discriminate.
func TestCanonicalStable(t *testing.T) {
	type S struct {
		B int    `json:"b"`
		A string `json:"a"`
	}
	a := shapeOf[S]()
	b := shapeOf[S]()
	if a.Marshal() != b.Marshal() {
		t.Fatal("non-deterministic marshal")
	}
	rt, err := Parse(a.Marshal())
	if err != nil {
		t.Fatal(err)
	}
	if rt.Marshal() != a.Marshal() {
		t.Fatal("round-trip changed bytes")
	}
	if a.Fingerprint() != b.Fingerprint() {
		t.Fatal("fingerprint unstable")
	}
	type T struct {
		A string `json:"a"`
	}
	if shapeOf[S]().Fingerprint() == shapeOf[T]().Fingerprint() {
		t.Fatal("distinct schemas COLLIDE")
	}
	if _, err := Parse("not json"); err == nil {
		t.Fatal("garbage PARSED")
	}
	if _, err := Parse(`{"version":"","root":{}}`); err == nil {
		t.Fatal("empty schema PARSED")
	}
}

type closedProjection struct {
	A string
	B []int
}

type openProjection struct {
	A any
}

func TestHasOpenNode(t *testing.T) {
	closed, err := OfValue(closedProjection{})
	if err != nil {
		t.Fatal(err)
	}
	if HasOpenNode(closed) {
		t.Fatal("closed struct reported open")
	}
	open, err := OfValue(openProjection{})
	if err != nil {
		t.Fatal(err)
	}
	if !HasOpenNode(open) {
		t.Fatal("any field not reported open")
	}
	m, err := OfValue(map[string]int{})
	if err != nil {
		t.Fatal(err)
	}
	if !HasOpenNode(m) {
		t.Fatal("open map reported closed")
	}
}
