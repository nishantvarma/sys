package outline

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestParts: one note carried through, each rule in it once.
func TestParts(t *testing.T) {
	in := "view: a program and its view\n" +
		"\n" +
		"A view draws the [nodes](design/view), as\n" +
		"`view/term.go` does, or https://gioui.org.\n" +
		"\n" +
		"\tprogram  the data, the cursor and\n" +
		"\t         the selection\n" +
		"\tview     how it shows\n" +
		"\n" +
		"Messages, not calls\n" +
		"  A program and its view pass plain data,\n" +
		"  a JSON line each.\n" +
		"    to the view      draw: the tree;\n" +
		"                     ask: a prompt\n" +
		"  A message joins when a view needs one.\n" +
		"\n" +
		"- [ ] a page next, nodes\n" +
		"      not cells\n" +
		"  - a pill or a chip\n" +
		"- [x] gio's window\n" +
		"1. draw, the tree, to\n" +
		"   the view\n" +
		"2) **key**, to the program\n" +
		"\n" +
		"```\n" +
		"type View interface {\n" +
		"\tKey() (Key, bool)\n" +
		"}\n" +
		"```\n" +
		"\n" +
		"# Kinds, never looks\n" +
		"A node says what it is.\n" +
		"## a run's kinds\n" +
		"addr, an address\n" +
		"# The structure is the tree\n" +
		"A note's marks carry it:\n" +
		"| a mark       | the reader reads   |\n" +
		"|--------------|:-------------------|\n" +
		"| an indent    | parts under a line |\n" +
		"| two spaces   | a row\n" +
		"| `\\|`         | a table's cells    |\n" +
		"| a blank line |                    |\n" +
		"A writer makes them anyway.\n" +
		"~~~\n" +
		"# Kinds, never looks\n" +
		"```\n" +
		"type View interface{}\n" +
		"```\n" +
		"~~~\n" +
		"- an item holds what is indented under it\n" +
		"\n" +
		"  across a blank line, as markdown's list does\n"
	want := "title view: a program and its view   :1\n" +
		"para A view draws the [nodes](design/view), as " +
		"`view/term.go` does, or `https://gioui.org`.   :3\n" +
		"row program   :6\n" +
		"  para the data, the cursor and the selection   :6\n" +
		"row view   :8\n" +
		"  para how it shows   :8\n" +
		"section Messages, not calls   :10\n" +
		"  para A program and its view pass plain data, a JSON line" +
		" each.   :11\n" +
		"  row to the view   :13\n" +
		"    para draw: the tree; ask: a prompt   :13\n" +
		"  para A message joins when a view needs one.   :15\n" +
		"step a page next, nodes not cells   :17\n" +
		"  item a pill or a chip   :19\n" +
		"step gio's window [done]   :20\n" +
		"item ‹1. ›draw, the tree, to the view   :21\n" +
		"item ‹2) ›**key**, to the program   :23\n" +
		"code type View interface {\n        Key() (Key, bool)\n" +
		"}   :25\n" +
		"section Kinds, never looks   :31\n" +
		"  para A node says what it is.   :32\n" +
		"  section a run's kinds   :33\n" +
		"    para addr, an address   :34\n" +
		"section The structure is the tree   :35\n" +
		"  para A note's marks carry it:   :36\n" +
		"  table    :37\n" +
		"    line    :37\n" +
		"      cell a mark   :37\n" +
		"      cell the reader reads   :37\n" +
		"    line    :39\n" +
		"      cell an indent   :39\n" +
		"      cell parts under a line   :39\n" +
		"    line    :40\n" +
		"      cell two spaces   :40\n" +
		"      cell a row   :40\n" +
		"    line    :41\n" +
		"      cell `|`   :41\n" +
		"      cell a table's cells   :41\n" +
		"    line    :42\n" +
		"      cell a blank line   :42\n" +
		"      cell    :42\n" +
		"  para A writer makes them anyway.   :43\n" +
		"  code # Kinds, never looks\n```\ntype View interface{}\n" +
		"```   :44\n" +
		"  item an item holds what is indented under it   :50\n" +
		"    para across a blank line, as markdown's list does   :52\n"
	ps, err := Parts(strings.NewReader(in), "note")
	if got := show(ps, 0); got != want || err != nil {
		t.Errorf("parts, %v:\n%s\nwant:\n%s", err, got, want)
	}
}

// TestMatter: front matter is a row a key, and the note's parts follow it.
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
	if got := show(ps, 0); got != want || err != nil {
		t.Errorf("parts, %v:\n%s\nwant:\n%s", err, got, want)
	}
}

// bullets is a README's bullets and a key table, as Parts and page/list
// read them.
const bullets = "# verbs\n" +
	"* c prints cur\n" +
	"  * given text, it makes that text cur\n" +
	"  + given none, cur is the folder you are in\n" +
	"* o opens cur by its kind\n" +
	"  - a folder in fm, a text file in ed\n" +
	"# keys\n" +
	"*        the selection, found\n" +
	"+        a new terminal\n" +
	"-        the folder above\n" +
	"* the wheel\n" +
	"  j  down\n" +
	"  k  up\n"

// TestBullets: - * and + mark items, but two spaces after one name a row.
func TestBullets(t *testing.T) {
	want := "section verbs   :1\n" +
		"  item c prints cur   :2\n" +
		"    item given text, it makes that text cur   :3\n" +
		"    item given none, cur is the folder you are in   :4\n" +
		"  item o opens cur by its kind   :5\n" +
		"    item a folder in fm, a text file in ed   :6\n" +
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
	if got := show(ps, 0); got != want || err != nil {
		t.Errorf("parts, %v:\n%s\nwant:\n%s", err, got, want)
	}
}

// list is what medium/page/list reads at p, the test skipped without
// python3.
func list(t *testing.T, p string) string {
	t.Helper()
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("no python3")
	}
	out, err := exec.Command("../medium/page/list", p).Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// TestPageList: page/list reads bullets and rows as Parts does; # is no head.
func TestPageList(t *testing.T) {
	d := folder(t, map[string]string{"note": bullets})
	want := `(node "note" "note" :name "note"
  (para "# verbs")
  (node "c-prints-cur" "c prints cur"
    (item "given text, it makes that text cur")
    (item "given none, cur is the folder you are in"))
  (node "o-opens-cur-by-its-kind" "o opens cur by its kind"
    (item "a folder in fm, a text file in ed"))
  (para "# keys")
  (row "*" "the selection, found")
  (row "+" "a new terminal")
  (row "-" "the folder above")
  (node "the-wheel" "the wheel"
    (row "j" "down")
    (row "k" "up")))
`
	if got := list(t, filepath.Join(d, "note")); got != want {
		t.Errorf("page/list:\n%s\nwant:\n%s", got, want)
	}
}

// TestPageListFolder: a folder's README leads it, and its title names it.
func TestPageListFolder(t *testing.T) {
	for _, c := range []struct{ readme, want string }{
		{"a program and its view\n", `(node "view" "view"
  (para "a program and its view")
  (node "messages" "messages" :name "01-messages"
    (para "messages, not calls")))
`},
		{"title: The view\n\na program and its view\n",
			`(node "the-view" "The view"
  (para "a program and its view")
  (node "messages" "messages" :name "01-messages"
    (para "messages, not calls")))
`},
	} {
		d := folder(t, map[string]string{
			"view/README":      c.readme,
			"view/01-messages": "messages, not calls\n",
		})
		if got := list(t, filepath.Join(d, "view")); got != c.want {
			t.Errorf("README %q:\n%s\nwant:\n%s", c.readme, got,
				c.want)
		}
	}
}
