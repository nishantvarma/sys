package palette

import (
	"os"
	"reflect"
	"regexp"
	"testing"
)

// The dark palette is the page's tokens in their dark form.
func TestPalette(t *testing.T) {
	b, err := os.ReadFile("../medium/page.html")
	if err != nil {
		t.Fatal(err)
	}
	tok := regexp.MustCompile(
		`--([a-z]+): light-dark\(#[0-9a-f]{6}, (#[0-9a-f]{6})\)`)
	page := map[string]string{}
	for _, m := range tok.FindAllStringSubmatch(string(b), -1) {
		page[m[1]] = m[2]
	}
	for _, c := range []struct{ token, ours string }{
		{"panel", dark.Panel},
		{"fg", dark.Fore},
		{"dim", dark.Soft},
		{"line", dark.Rule},
		{"accent", dark.Accent},
		{"plus", dark.Plus},
		{"minus", dark.Minus},
	} {
		if page[c.token] != c.ours {
			t.Errorf("--%s: the page's %q, ours %q", c.token,
				page[c.token], c.ours)
		}
	}
}

// Every palette gives every role, and each of the 16, a colour, #rrggbb:
// one left out would draw as nothing.
func TestPalettes(t *testing.T) {
	rgb := regexp.MustCompile(`^#[0-9a-f]{6}$`)
	for name, p := range palettes {
		v := reflect.ValueOf(p)
		for i := range v.NumField() {
			f := v.Field(i)
			colours := []string{}
			if f.Kind() == reflect.Array {
				for j := range f.Len() {
					colours = append(colours,
						f.Index(j).String())
				}
			} else {
				colours = append(colours, f.String())
			}
			for _, c := range colours {
				if !rgb.MatchString(c) {
					t.Errorf("%s: %s: %q", name,
						v.Type().Field(i).Name, c)
				}
			}
		}
	}
}
