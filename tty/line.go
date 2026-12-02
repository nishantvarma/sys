package tty

import (
	"slices"
	"strings"
	"unicode"
)

// ReadLine edits a line at the status bar: msg as the prompt, def as
// the initial text, Tab through complete when given. ok is false when
// cancelled. A resize paints it again on the new bottom line. The line
// takes a plain editor's keys (Edit), ctrl-v pasting the clipboard.
func ReadLine(
	t *Term,
	msg string,
	complete func(string) string,
	def string,
) (string, bool) {
	buf := []rune(def)
	pos := len(buf)
	_, h := t.Size()
	defer t.Forget() // the bottom line was the prompt's
	show := func() {
		t.Write(Status(h, msg+string(buf), true))
		t.Write(strings.Repeat(MoveL, len(buf)-pos))
		t.Flush()
	}
	show()
	for {
		k, ok := t.ReadKey()
		if !ok {
			return "", false
		}
		switch {
		case k.Name == KEsc || k.Name == KInt:
			t.Write(Civis)
			t.Flush()
			return "", false
		case k.Name == KEnter:
			t.Write(Civis)
			t.Flush()
			return string(buf), true
		case k.Name == KResize:
			_, h = t.Size()
		case k.Name == KTab && complete != nil:
			buf = []rune(complete(string(buf)))
			pos = len(buf)
		default:
			if k.Name == "C-v" {
				k = Key{Name: KPaste, Text: Get(Clipboard)}
			}
			line, at, edits := Edit(buf, pos, k)
			if !edits {
				continue
			}
			buf, pos = line, at
		}
		show()
	}
}

// Edit is what k does to a line being typed, its text and the caret at
// pos in it: a plain editor's keys, along one line (`design/keys`). A rune
// or a paste goes in at the caret, a paste's lines joined by a space;
// backspace and delete take the rune before the caret and after it, and
// with ctrl the word (Word); the arrows move it a rune, home and end to
// the line's ends, and ctrl and an arrow a word. false: k edits no line,
// as shift, which grows a selection a line has none of, does not.
func Edit(line []rune, pos int, k Key) ([]rune, int, bool) {
	switch k.Name {
	case KLeft:
		pos = max(0, pos-1)
	case KRight:
		pos = min(len(line), pos+1)
	case KHome:
		pos = 0
	case KEnd:
		pos = len(line)
	case "C-" + KLeft:
		pos = Word(line, pos, true)
	case "C-" + KRight:
		pos = Word(line, pos, false)
	case KBack:
		if pos > 0 {
			line, pos = slices.Delete(line, pos-1, pos), pos-1
		}
	case "C-" + KBack:
		w := Word(line, pos, true)
		line, pos = slices.Delete(line, w, pos), w
	case KDel:
		if pos < len(line) {
			line = slices.Delete(line, pos, pos+1)
		}
	case "C-" + KDel:
		line = slices.Delete(line, pos, Word(line, pos, false))
	case KPaste:
		in := []rune(strings.ReplaceAll(k.Text, "\n", " "))
		line, pos = slices.Insert(line, pos, in...), pos+len(in)
	case "":
		if !unicode.IsPrint(k.Rune) {
			return line, pos, false
		}
		line, pos = slices.Insert(line, pos, k.Rune), pos+1
	default:
		return line, pos, false
	}
	return line, pos, true
}

// Word is where a word step takes a caret at pos in line, as a plain
// editor's ctrl and an arrow do: back to the start of the word it is in,
// or of the one before, or on past the word it is in and the blanks after
// it, to the next one's start; never past the line's ends.
func Word(line []rune, pos int, back bool) int {
	if back {
		for pos > 0 && Class(line[pos-1]) == Blank {
			pos--
		}
		if pos > 0 {
			c := Class(line[pos-1])
			for pos > 0 && Class(line[pos-1]) == c {
				pos--
			}
		}
		return pos
	}
	if pos < len(line) {
		c := Class(line[pos])
		for pos < len(line) && Class(line[pos]) == c {
			pos++
		}
	}
	for pos < len(line) && Class(line[pos]) == Blank {
		pos++
	}
	return pos
}

// A rune's class, to a word: a word is a run of one class, Letter or Mark,
// and blanks lie between words.
const (
	Blank  = iota // a space, a tab or a line's break
	Letter        // a letter, a digit or _
	Mark          // any other rune
)

// Class is what r is to a word: a Blank, a Letter or a Mark, so that
// x.y is three words and x_y one. Every text in sys steps words by it, ed's
// w and b among them.
func Class(r rune) int {
	switch {
	case unicode.IsSpace(r):
		return Blank
	case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_':
		return Letter
	}
	return Mark
}
