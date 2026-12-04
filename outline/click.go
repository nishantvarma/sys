package outline

import (
	"os"
	"path/filepath"
	"strings"
)

// Clicked is what a right or a middle click on line i of a text names,
// at rune at counted from 1 (`design/mouse`): the selection, when the
// click falls in it, as acme's buttons take it; else the file that what
// stands between the backticks around it names, or the target of the
// markdown link it falls on (target), or the word there (Named); else the
// word. A text is a tree of lines as ed draws one, its
// id the file's path, each line's runs marking the selection and the
// cursor, and a line holds runs only where one of them is. ed's terminal
// view and gio's window ask it alike.
func Clicked(text *Node, i, at int) string {
	if i < 0 || i >= len(text.Kids) {
		return ""
	}
	ln := text.Kids[i]
	r := 0
	for _, run := range ln.Runs {
		n := len([]rune(run.Text))
		if at-1 >= r && at-1 < r+n {
			if run.Sel {
				return Selected(text)
			}
			break
		}
		r += n
	}
	line := []rune(ln.Text)
	word := Word(line, at-1)
	for _, s := range []string{quoted(line, at-1), target(line, at-1),
		word} {
		if p := Named(text.ID, s); p != "" {
			return p
		}
	}
	return word
}

// quoted is what stands between the backticks around rune i of line, as
// a note writes a reference; empty where none stand around it.
func quoted(line []rune, i int) string {
	if i < 0 || i >= len(line) {
		return ""
	}
	before, after := string(line[:i]), string(line[i:])
	a, z := strings.LastIndex(before, "`"), strings.Index(after, "`")
	if strings.Count(before, "`")%2 == 0 || z < 0 {
		return ""
	}
	return before[a+1:] + after[:z]
}

// target is the target of the markdown link rune i of line falls on, its
// text or its target alike, as a note writes a reference to a file:
// [fm](../src/sys), no space between; empty where none stands there.
func target(line []rune, i int) string {
	if i < 0 || i >= len(line) {
		return ""
	}
	s, at := string(line), len(string(line[:i]))
	for _, m := range link.FindAllStringSubmatchIndex(s, -1) {
		if m[4] >= 0 && m[0] <= at && at < m[1] {
			return s[m[4]:m[5]]
		}
	}
	return ""
}

// Named is the file s names in the text of the file at path: its full
// path, and after it the line s carries, as At says one; empty when it
// names none. s as it stands comes first, for what is a file already is
// no text to strip, as c has it (`sh/c:/what is already a file/`); then
// s as c reads a word off the screen (`sh/c:/strip/`), the punctuation
// around it stripped and what follows its colon a line only where it
// starts with a number.
func Named(path, s string) string {
	if p := found(path, s); p != "" {
		return p
	}
	punct := func(but string) func(rune) bool {
		return func(r rune) bool {
			return !strings.ContainsRune(but, r) && !alnum(r)
		}
	}
	s = strings.TrimLeftFunc(s, punct("/~._"))
	s = strings.TrimRightFunc(s, punct("/~_"))
	name, rest, _ := strings.Cut(s, ":")
	line := rest[:len(rest)-len(strings.TrimLeft(rest, "0123456789"))]
	p := found(path, name)
	if p != "" && line != "" {
		p += ":" + line
	}
	return p
}

// found is the file name names from the file at path, its full path:
// looked up in the file's folder and then, a path alone, in each folder
// above it, the nearest winning, so that a path from the root of a tree
// opens from any file in it; a bare name is looked up beside the file
// only, for above it most words name some folder. Empty when it names
// none there, or is a path from the root, which needs no looking up.
func found(path, name string) string {
	if name == "" || filepath.IsAbs(name) {
		return ""
	}
	for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
		if dir == filepath.Dir(dir) || !strings.Contains(name, "/") {
			return ""
		}
	}
}

// alnum is whether r is one of ASCII's letters or digits, what c keeps
// at either end of a word.
func alnum(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' ||
		r >= '0' && r <= '9'
}

// Selected is the text under the selection in the lines text holds: the
// runs selected, a selected line break a newline.
func Selected(text *Node) string {
	var b []rune
	for _, ln := range text.Kids {
		for _, r := range ln.Runs {
			if r.Sel {
				b = append(b, []rune(r.Text)...)
			}
		}
	}
	return string(b)
}

// Word is the word around rune i of line, a run of runes between
// blanks, as tmux takes the word under a click
// (`tmux/conf:/word-separators/`); empty on a blank.
func Word(line []rune, i int) string {
	space := func(j int) bool { return line[j] == ' ' || line[j] == '\t' }
	if i < 0 || i >= len(line) || space(i) {
		return ""
	}
	a, z := i, i
	for a > 0 && !space(a-1) {
		a--
	}
	for z+1 < len(line) && !space(z+1) {
		z++
	}
	return string(line[a : z+1])
}
