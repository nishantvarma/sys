package main

import "testing"

// A rune the face lacks is drawn by a font that holds it, and by the
// face, as its box, when none does.
func TestFont(t *testing.T) {
	v, err := newWindow(&studio{}, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		// in arch.txt's words, or as a shell might print there
		r    rune
		want string
	}{
		{'→', "the face"},
		{'😀', "another font"}, // DejaVu Sans holds it, not its Mono
		{'͸', "the face"},     // no rune of Unicode's
	} {
		for bold, face := range v.text.faces {
			got := "another font"
			if v.text.font(c.r, bold) == face {
				got = "the face"
			}
			if got != c.want {
				t.Errorf("%c, bold %d: %s, want %s", c.r, bold,
					got, c.want)
			}
		}
	}
}
