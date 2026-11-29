package outline

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// said is items as one paragraph: each one's text, then its kids'.
func said(items []*Node) string {
	var words []string
	for _, n := range items {
		words = append(words, n.Text)
		if len(n.Kids) > 0 {
			words = append(words, said(n.Kids))
		}
	}
	return strings.Join(words, " ")
}

// At is the address of a note's line, path:line: the id Text gives the
// item there, and the name every view and verb knows the line by.
func At(path string, line int) string {
	return path + ":" + strconv.Itoa(line)
}

// Address cuts an address back into its path and its line, as At made
// it: a/b:12 is line 12 of a/b, and :12 line 12 of a buffer with no file.
// What has no line above 0 after its last colon, a path alone, is line 0,
// none, and is all path.
func Address(id string) (string, int) {
	if i := strings.LastIndex(id, ":"); i >= 0 {
		if n, err := strconv.Atoi(id[i+1:]); err == nil && n > 0 {
			return id[:i], n
		}
	}
	return id, 0
}

// Placed is whether id is the address of a place, its path from the root:
// a file, a folder, or a line of one. What a program names by its place
// among its fellows, a diff's removed line or a lens's why, is none, and
// opens nothing.
func Placed(id string) bool {
	p, _ := Address(id)
	return filepath.IsAbs(p)
}

// Big is how big a note may be, a megabyte, for a note is read on every
// key (File); and a folder the lens reads whole is read to as much in all.
const Big = 1 << 20

// File is what the file at p holds, when it is text a person types and so
// a note: a regular file, of at most Big, with no zero byte in it. The
// error says why not, and stat comes first, so a fifo or a device is never
// opened, nor a file too big read.
func File(p string) ([]byte, error) {
	fi, err := os.Stat(p)
	if err != nil {
		return nil, err
	}
	switch {
	case !fi.Mode().IsRegular():
		return nil, fmt.Errorf("%s: not a regular file", p)
	case fi.Size() > Big:
		return nil, fmt.Errorf("%s: over a megabyte", p)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	if bytes.IndexByte(b, 0) >= 0 {
		return nil, fmt.Errorf("%s: binary, a zero byte in it", p)
	}
	return b, nil
}

// Noted is whether a file is a note, which a person writes and Parts reads
// by its marks: a name with no dot, but a script's, which starts #!, or a
// markdown file's. The rest is a program, whose prose is its comments. The
// check holds prose to the same (`sh/check:/a leaf, a name with no/`).
func Noted(name string, text []byte) bool {
	switch filepath.Ext(name) {
	case "":
		return !bytes.HasPrefix(text, []byte("#!"))
	case ".md":
		return true
	}
	return false
}

// Note is the note an address names, as ed -f edits it: a file, from its
// line; a folder's README, the folder's own note, from its top, which the
// lens, reading a folder whole, puts first. Nothing for the rest: a folder
// with no README, a file gone, or one that is no note a person types
// (File).
func Note(at string) (string, int, bool) {
	path, line := Address(at)
	fi, err := os.Stat(path)
	if err != nil {
		return "", 0, false
	}
	if fi.IsDir() {
		notes := []string{"README.md", "README", "readme.md"}
		for _, r := range notes {
			p := filepath.Join(path, r)
			if _, err := File(p); err == nil {
				return p, 0, true
			}
		}
		return "", 0, false
	}
	_, err = File(path)
	return path, line, err == nil
}

// Head is a note's head: its first item's text, the title, and the items
// under that as one paragraph, the lead.
func Head(items []*Node) (title, lead string) {
	if len(items) == 0 {
		return "", ""
	}
	return items[0].Text, said(items[0].Kids)
}
