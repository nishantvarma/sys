package outline

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// parted is parts as text again: a part a line, two spaces a level, its
// kind, its text, done for a step done, and its line. A part's text is
// said from its runs when it has them, an address between backticks
// again, what is stressed between pairs of stars, as written, and a name
// it declares between stars.
func parted(b *strings.Builder, ns []*Node, depth int) {
	for _, n := range ns {
		text := n.Text
		if len(n.Runs) > 0 {
			text = ""
			for _, r := range n.Runs {
				switch r.Kind {
				case "addr":
					text += "`" + r.Text + "`"
				case "strong":
					text += "**" + r.Text + "**"
				case "name":
					text += "*" + r.Text + "*"
				default:
					text += r.Text
				}
			}
		}
		pad := strings.Repeat("  ", depth)
		b.WriteString(pad + n.Kind + " " + text)
		if len(n.Tags) > 0 {
			b.WriteString(" [" + strings.Join(n.Tags, " ") + "]")
		}
		line := n.ID[strings.LastIndex(n.ID, ":"):]
		b.WriteString("   " + line + "\n")
		parted(b, n.Kids, depth+1)
	}
}

// TestParts: one note carried through, each rule in it once: its head; a
// paragraph run on, an address in it; a table under it after a blank
// line, its rows' text hung; a section, a paragraph in it whose later line
// holds a row, which goes on at the paragraph's level; steps, one wrapped
// and holding an item, one done; items numbered, one wrapped past its
// number, one by a paren, a word in it stressed; a fence; and markdown's
// heads.
func TestParts(t *testing.T) {
	in := "view: a program and its view\n" +
		"\n" +
		"A program says what to show as nodes; a view draws\n" +
		"them, as `view/term.go` does.\n" +
		"\n" +
		"\tsource     the text as written, the one tab\n" +
		"\t           typed in\n" +
		"\toutline    its parts\n" +
		"\n" +
		"Messages, not calls\n" +
		"  A program and its view pass plain data,\n" +
		"  a JSON line each.\n" +
		"    to the view      draw: the tree;\n" +
		"                     ask: a prompt\n" +
		"  A message joins when a view needs one.\n" +
		"\n" +
		"- [ ] a step that\n" +
		"      wraps\n" +
		"  - a kid of the step\n" +
		"- [x] a step done\n" +
		"1. draw, the tree, to\n" +
		"   the view\n" +
		"2) **key**, to the program\n" +
		"\n" +
		"```\n" +
		"func f() {\n" +
		"\treturn\n" +
		"}\n" +
		"```\n" +
		"\n" +
		"# a markdown head\n" +
		"a line under it\n" +
		"## a lower head\n" +
		"under that\n" +
		"# another head\n"
	want := "title view: a program and its view   :1\n" +
		"para A program says what to show as nodes; a view draws" +
		" them, as `view/term.go` does.   :3\n" +
		"row source   :6\n" +
		"  para the text as written, the one tab typed in   :6\n" +
		"row outline   :8\n" +
		"  para its parts   :8\n" +
		"section Messages, not calls   :10\n" +
		"  para A program and its view pass plain data, a JSON line" +
		" each.   :11\n" +
		"  row to the view   :13\n" +
		"    para draw: the tree; ask: a prompt   :13\n" +
		"  para A message joins when a view needs one.   :15\n" +
		"step a step that wraps   :17\n" +
		"  item a kid of the step   :19\n" +
		"step a step done [done]   :20\n" +
		"item 1. draw, the tree, to the view   :21\n" +
		"item 2) **key**, to the program   :23\n" +
		"code func f() {\n        return\n}   :25\n" +
		"section a markdown head   :31\n" +
		"  para a line under it   :32\n" +
		"  section a lower head   :33\n" +
		"    para under that   :34\n" +
		"section another head   :35\n"
	ps, err := Parts(strings.NewReader(in), "note")
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	parted(&b, ps, 0)
	if b.String() != want {
		t.Errorf("parts:\n%s\nwant:\n%s", b.String(), want)
	}
	want = "A program says what to show as nodes; a view draws them," +
		" as view/term.go does."
	if p := ps[1]; p.Text != want || len(p.Runs) != 3 || p.Kids != nil {
		t.Errorf("a paragraph is its runs, its backticks gone, and no"+
			" parts: %q, %d runs, %d parts", p.Text, len(p.Runs),
			len(p.Kids))
	}
	draw, key := ps[7], ps[8]
	if r := draw.Runs[0]; r.Kind != "mark" || r.Text != "1. " {
		t.Errorf("a number is no mark: %+v", *r)
	}
	if r := key.Runs[1]; r.Kind != "strong" || key.Text != "2) key, to"+
		" the program" {
		t.Errorf("a stressed word %+v, in %q", *r, key.Text)
	}
}

// TestMatter: front matter, between a first line of --- and the next, is
// a row a key, a line indented under one more of its value, and the
// note's parts follow it.
func TestMatter(t *testing.T) {
	in := "---\n" +
		"name: view\n" +
		"description: a program and\n" +
		"  its view\n" +
		"---\n" +
		"# view\n"
	want := "row name   :2\n" +
		"  para view   :2\n" +
		"row description   :3\n" +
		"  para a program and its view   :3\n" +
		"section view   :6\n"
	ps, err := Parts(strings.NewReader(in), "note")
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	parted(&b, ps, 0)
	if b.String() != want {
		t.Errorf("parts:\n%s\nwant:\n%s", b.String(), want)
	}
}

// bullets is a README's bullets and a key table, which TestBullets and
// TestPageList read.
const bullets = "# tl;dr\n" +
	"* outliner: filesystem\n" +
	"  * a folder can group ideas\n" +
	"  + a link, a reference\n" +
	"* editor: neatvi\n" +
	"  - a vi clone\n" +
	"# keys\n" +
	"*        the selection, found\n" +
	"+        a new terminal\n" +
	"-        the folder above\n" +
	"* the wheel\n" +
	"  j  down\n" +
	"  k  up\n"

// TestBullets: markdown's bullets, - * and +, each mark an item, its kids
// the bullets indented under it, as a README writes them; a bullet two
// spaces or more before its text is a row's name, as a key table's * is;
// and a row at an item's text's column is a part of the item's, not more
// of its text.
func TestBullets(t *testing.T) {
	want := "section tl;dr   :1\n" +
		"  item outliner: filesystem   :2\n" +
		"    item a folder can group ideas   :3\n" +
		"    item a link, a reference   :4\n" +
		"  item editor: neatvi   :5\n" +
		"    item a vi clone   :6\n" +
		"section keys   :7\n" +
		"  row *   :8\n" +
		"    para the selection, found   :8\n" +
		"  row +   :9\n" +
		"    para a new terminal   :9\n" +
		"  row -   :10\n" +
		"    para the folder above   :10\n" +
		"  item the wheel   :11\n" +
		"    row j   :12\n" +
		"      para down   :12\n" +
		"    row k   :13\n" +
		"      para up   :13\n"
	ps, err := Parts(strings.NewReader(bullets), "note")
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	parted(&b, ps, 0)
	if b.String() != want {
		t.Errorf("parts:\n%s\nwant:\n%s", b.String(), want)
	}
}

// TestPageList: page/list, which reads a note for the page, reads its
// bullets and rows as Parts does (`medium/page/list:/def item/`): a
// bullet two spaces before its text a row's name, - too, and an item's
// rows its parts, not more of its text. A # line is no head to it, but a
// paragraph. page/list is Python, and the test skips without it.
func TestPageList(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("no python3")
	}
	note := filepath.Join(t.TempDir(), "note")
	if err := os.WriteFile(note, []byte(bullets), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("../medium/page/list", note).Output()
	if err != nil {
		t.Fatal(err)
	}
	want := `(node "note" "note" :name "note"
  (para "# tl;dr")
  (node "outliner-filesystem" "outliner: filesystem"
    (item "a folder can group ideas")
    (item "a link, a reference"))
  (node "editor-neatvi" "editor: neatvi"
    (item "a vi clone"))
  (para "# keys")
  (row "*" "the selection, found")
  (row "+" "a new terminal")
  (row "-" "the folder above")
  (node "the-wheel" "the wheel"
    (row "j" "down")
    (row "k" "up")))
`
	if string(out) != want {
		t.Errorf("page/list:\n%s\nwant:\n%s", out, want)
	}
}

// TestPageListFolder: page/list reads a folder as the lens does: its
// README its own text, which leads, and its entries after it, their NN-
// off. A README with no title: of its own leaves the folder its name; one
// with a title: gives the folder that title.
func TestPageListFolder(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("no python3")
	}
	gate := filepath.Join(t.TempDir(), "gate")
	for name, text := range map[string]string{
		"README":     "release gates\n",
		"01-skipped": "a skipped check is no pass\n",
	} {
		os.MkdirAll(gate, 0o755)
		os.WriteFile(filepath.Join(gate, name), []byte(text), 0o644)
	}
	list := func() string {
		t.Helper()
		out, err := exec.Command("../medium/page/list", gate).Output()
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	want := `(node "gate" "gate"
  (para "release gates")
  (node "skipped" "skipped" :name "01-skipped"
    (para "a skipped check is no pass")))
`
	if got := list(); got != want {
		t.Errorf("page/list:\n%s\nwant:\n%s", got, want)
	}
	os.WriteFile(filepath.Join(gate, "README"),
		[]byte("title: Gates\n\nrelease gates\n"), 0o644)
	if got := list(); !strings.HasPrefix(got, `(node "gates" "Gates"`) {
		t.Errorf("a README with a title:\n%s", got)
	}
}
