package outline

import (
	"bytes"
	"strings"
	"testing"
)

// A tree drawn again with only its cursor moved goes as the cursor alone, a
// text drawn again as the lines that changed, and any other as itself.
func TestStream(t *testing.T) {
	note := &Node{ID: "note", Kind: "outline", Kids: []*Node{
		{ID: "note:1", Cur: true}, {ID: "note:2"}}}
	program := &Node{ID: "program"}
	text := func(line string) *Node {
		return &Node{ID: "text", Kind: "text", Kids: []*Node{
			{Text: "view"}, {Text: line}, {Text: "ask"}}}
	}
	var w bytes.Buffer
	ui := Stream(strings.NewReader(""), &w)
	for _, c := range []struct {
		do   func()
		want string
	}{
		{func() { ui.Draw(note, "a note", nil) },
			`{"draw":{"tree":{"id":"note","kind":"outline",` +
				`"kids":[{"id":"note:1","cur":true},` +
				`{"id":"note:2"}]},"status":"a note"}}`},
		{func() {
			note.Kids[0].Cur, note.Kids[1].Cur = false, true
			ui.Draw(note, "a note", nil)
		}, `{"draw":{"status":"a note","cur":[1]}}`},
		{func() { ui.Draw(program, "a program", nil) },
			`{"draw":{"tree":{"id":"program"},` +
				`"status":"a program"}}`},
		{func() { ui.Draw(program, "saved", []string{"[2]"}) },
			`{"draw":{"status":"saved","state":["[2]"]}}`},
		{func() { ui.Draw(text("draw"), "", nil) },
			`{"draw":{"tree":{"id":"text","kind":"text",` +
				`"kids":[{"text":"view"},{"text":"draw"},` +
				`{"text":"ask"}]},"status":""}}`},
		{func() { ui.Draw(text("key"), "", nil) },
			`{"draw":{"tree":{"id":"text","kind":"text",` +
				`"kids":[{"text":"key"}]},` +
				`"head":1,"tail":1,"status":""}}`},
	} {
		w.Reset()
		c.do()
		if got := strings.TrimSpace(w.String()); got != c.want {
			t.Errorf("got %s, want %s", got, c.want)
		}
	}
}
