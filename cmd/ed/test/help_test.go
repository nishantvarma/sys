package test

import (
	"reflect"
	"slices"
	"testing"

	"sys/lib/outline"
)

// Off the terminal, ? shows ed's keys as rows, and esc closes them.
func TestWindowedHelp(t *testing.T) {
	_, press := ed(t, ragged[:1])
	// one row: the rest are the key table's,
	// `cmd/ed/3-mode/03-normalkeys.go`
	row, foot := "s        save", "ed — keys: esc closes  help"
	s := press(outline.Key{Name: "?"})
	if s.kind != "help" || !slices.Contains(s.lines, row) || s.sel != "" ||
		s.foot != foot {
		t.Fatalf("?: %q, want help, a row %q, %q", s, row, foot)
	}
	got := press(outline.Key{Name: "ESC"})
	want := shown{"text", ragged[:1], "", "normal", ragged[:1],
		outline.Clip{}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("esc: %q, want %q", got, want)
	}
}
