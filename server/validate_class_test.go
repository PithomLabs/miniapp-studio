package server

import (
	"reflect"
	"testing"
)

func TestManifestClasses(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		want    string
		classes []string
	}{
		{"single A", `{"workflows":[{"class":"A"}]}`, "A", []string{"A"}},
		{"single D", `{"workflows":[{"class":"D"}]}`, "D", []string{"D"}},
		{"mixed", `{"workflows":[{"class":"B"},{"class":"A"},{"class":"D"},{"class":"A"}]}`, "D", []string{"A", "B", "D"}},
		{"empty", `{"workflows":[]}`, "", nil},
		{"malformed", `not json`, "", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, classes := manifestClasses([]byte(tc.raw))
			if got != tc.want {
				t.Errorf("class %q, want %q", got, tc.want)
			}
			if !reflect.DeepEqual(classes, tc.classes) {
				t.Errorf("classes %v, want %v", classes, tc.classes)
			}
		})
	}
}
