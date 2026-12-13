package palette

import (
	"reflect"
	"regexp"
	"testing"
)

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
