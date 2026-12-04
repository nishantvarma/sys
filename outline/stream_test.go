package outline

import (
	"bytes"
	"strings"
	"testing"
)

// TestStream: a tree drawn again with only its cursor moved goes as the
// cursor alone, and any other as itself.
func TestStream(t *testing.T) {
	a := &Node{ID: "/n", Kind: "outline", Kids: []*Node{
		{ID: "/n:1", Cur: true}, {ID: "/n:2"}}}
	b := &Node{ID: "/m"}
	var w bytes.Buffer
	ui := Stream(strings.NewReader(""), &w)
	for _, c := range []struct {
		do   func()
		want string
	}{
		{func() { ui.Draw(a, "hi", nil) },
			`{"draw":{"tree":{"id":"/n","kind":"outline","kids":` +
				`[{"id":"/n:1","cur":true},{"id":"/n:2"}]},` +
				`"status":"hi"}}`},
		{func() {
			a.Kids[0].Cur, a.Kids[1].Cur = false, true
			ui.Draw(a, "hi", nil)
		}, `{"draw":{"status":"hi","cur":[1]}}`},
		{func() { ui.Draw(b, "hi", nil) },
			`{"draw":{"tree":{"id":"/m"},"status":"hi"}}`},
		{func() { ui.Draw(b, "ho", []string{"s"}) },
			`{"draw":{"status":"ho","state":["s"]}}`},
	} {
		w.Reset()
		c.do()
		if got := strings.TrimSpace(w.String()); got != c.want {
			t.Errorf("got %s, want %s", got, c.want)
		}
	}
}
