package outline

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"
)

// Measure is how many columns of a line prose takes, as a page is set: the
// render fills a paragraph to it (sys/view), and Reflow fills one so, from
// a note's left edge or a comment's text.
const Measure = 72

// Wide is how wide a whole line of a file may be, as the check holds it
// (`rule/layout/vertical`): a comment nested deep in code fills to it.
const Wide = 79

// Reflow refills the prose of the file named that its lines from to to
// touch, counted from 0, as Parts reads it. It moves only the line breaks
// the reader ignores, a paragraph's later lines and the lines hung under
// an item's or a row's text, and leaves every other line as written, a
// head, a row's name, a code, a blank line, and a paragraph whose breaks
// its reader reads by (kept); so the file reads the same, but for the
// lines its parts start on. A note is read whole (Noted). In a program
// only a comment is prose: the lines with the mark of the one from is on,
// which is taken off and put back (leader), are a note, and its reader
// sees the rest as blank lines. Each paragraph is filled first fit, as the
// render fills one (fill), to Measure past the comment's mark, and never
// past Wide. The answer is lines lo to hi, hi not among them, and out, the
// lines that take their place, none when the prose is filled already; the
// error is lines that hold none.
func Reflow(name string, lines []string, from, to int) (lo, hi int,
	out []string, err error) {
	none := errors.New("nothing here to refill")
	if len(lines) == 0 {
		return 0, 0, nil, none
	}
	mark := ""
	if !Noted(name, []byte(lines[0])) {
		if mark = leader(lines[from]); mark == "" {
			return from, from, nil, none
		}
	}
	note := make([]string, len(lines)) // the lines its reader reads
	for i, l := range lines {
		if strings.HasPrefix(l, mark) {
			note[i] = strings.TrimPrefix(l, mark)
		}
	}
	ps, _ := Parts(strings.NewReader(strings.Join(note, "\n")), "")
	right := min(Measure, Wide-width(mark)) // where the note's lines end
	var next []string                       // the lines, refilled
	at, touched := 1, false
	for _, s := range stretches(note, ps) {
		if s.first > to+1 || s.end <= from+1 || kept(note, s, mark) {
			continue
		}
		touched = true
		if ls := refill(note, s, right); ls != nil {
			next = append(next, lines[at-1:s.first-1]...)
			for _, l := range ls {
				next = append(next, mark+l)
			}
			at = s.end
		}
	}
	if !touched {
		return from, from, nil, none
	}
	next = append(next, lines[at-1:]...)
	p, q := 0, 0 // the lines the same, at the top and at the bottom
	for p < len(lines) && p < len(next) && lines[p] == next[p] {
		p++
	}
	for q < len(lines)-p && q < len(next)-p &&
		lines[len(lines)-1-q] == next[len(next)-1-q] {
		q++
	}
	return p, len(lines) - q, next[p : len(next)-q], nil
}

// stretch is a run of a note's lines that its reader reads as one text, a
// part of kind's: from its first line to end, end not among them, each
// counted from 1.
type stretch struct {
	kind       string
	first, end int
}

// stretches are the runs of a note's lines that its parts ps read each as
// one text, which Reflow may refill: a paragraph's, an item's or a step's,
// and a row's past its name, from the line it starts on to the next a part
// starts on, its blank lines at the end left out.
func stretches(lines []string, ps []*Node) []stretch {
	var starts []int
	var out []stretch
	var walk func(ns []*Node, up *Node)
	walk = func(ns []*Node, up *Node) {
		for _, p := range ns {
			_, l := Address(p.ID)
			starts = append(starts, l)
			if prose(p, up) {
				out = append(out, stretch{p.Kind, l, 0})
			}
			walk(p.Kids, p)
		}
	}
	walk(ps, nil)
	slices.Sort(starts)
	for i, s := range out {
		end := len(lines) + 1
		j, _ := slices.BinarySearch(starts, s.first+1)
		if j < len(starts) {
			end = starts[j]
		}
		for end > s.first+1 && strings.TrimSpace(lines[end-2]) == "" {
			end--
		}
		out[i].end = end
	}
	return out
}

// kept is whether a paragraph keeps its breaks, for its reader reads more
// than its text by them: indented in a comment, whose mark is mark, it is
// code, as go doc reads one; and its last line has a block indented under
// it, no blank line between, which its reader places by that line, and
// which the line moved, as a refill moves it, would take or let go.
func kept(lines []string, s stretch, mark string) bool {
	if s.kind != "para" && s.kind != "title" {
		return false
	}
	if mark != "" && lineOf(0, lines[s.first-1]).in > 0 {
		return true
	}
	if s.end > len(lines) {
		return false
	}
	next, last := lineOf(0, lines[s.end-1]), lineOf(0, lines[s.end-2])
	return next.text != "" && next.in > last.in
}

// prose is whether part p, under up, is prose that Reflow refills: a
// paragraph, a note's title among them, but a row's text, which is the
// row's; an item, a step, a row. A title that heads lines under it keeps
// its line, as any paragraph over a block does (kept).
func prose(p, up *Node) bool {
	switch p.Kind {
	case "para", "title":
		return up == nil || up.Kind != "row" || up.ID != p.ID
	case "item", "step", "row":
		return true
	}
	return false
}

// refill is a stretch's lines filled to right (fill): what leads its first
// line kept as written, an indent and an item's mark or a row's name, and
// its other lines hung where the reader hangs them, at the text's column.
// nil for a row whose name a tab parts from its text, which is no row as
// written, though its reader reads one.
func refill(lines []string, s stretch, right int) []string {
	first := strings.TrimRight(lines[s.first-1], " ")
	body := strings.TrimLeft(first, " \t")
	indent, lead := first[:len(first)-len(body)], ""
	switch s.kind {
	case "item", "step":
		if m := marked.FindStringSubmatch(body); m != nil {
			lead = m[1]
		}
	case "row":
		_, said := Cut(body)
		if said == "" {
			return nil
		}
		lead = body[:len(body)-len(said)]
	}
	text := body[len(lead):]
	for _, l := range lines[s.first : s.end-1] {
		text += " " + strings.TrimSpace(l)
	}
	hang := indent + strings.Repeat(" ", utf8.RuneCountInString(lead))
	return fill(words(text), indent+lead, hang, right)
}

// fill sets words in lines, first fit, as nroff fills: the first after
// head, the rest after hang, each line ending before the word that would
// take it past right. But no line may start as a mark does (starts), for
// its reader would read it so: such a word goes down with the one before
// it, or, when that is its line's first, stays, past right.
func fill(ws []string, head, hang string, right int) []string {
	var out []string
	pre, from := head, 0 // the line under way: its lead and first word
	w := width(pre + ws[0])
	for i := 1; i < len(ws); i++ {
		if w += 1 + width(ws[i]); w <= right {
			continue
		}
		k := i // the word to start the next line with
		for k > from+1 && starts(ws[k:]) {
			k--
		}
		if starts(ws[k:]) {
			continue
		}
		out = append(out, pre+strings.Join(ws[from:k], " "))
		pre, from = hang, k
		w = width(pre + strings.Join(ws[k:i+1], " "))
	}
	return append(out, pre+strings.Join(ws[from:], " "))
}

// starts is whether a line that begins with the words ws reads as a mark,
// which no line refilled may: an item's bullet or a step's box, a head of
// #s, a fence.
func starts(ws []string) bool {
	line := strings.Join(ws[:min(2, len(ws))], " ")
	return marked.MatchString(line) || head(line) > 0 || fence(line) != ""
}

// words is a text's words, but an address, what is between a pair of
// backticks, one word, spaces and all: a reference stays on one line, as
// ref reads it (`rule/general/reference`). A backtick with no pair is a
// word's like any other letter, as Parts reads it (runs).
func words(text string) []string {
	var out []string
	open := -1 // the word an address opened in, while it is open
	for _, f := range strings.Fields(text) {
		if open >= 0 {
			out[len(out)-1] += " " + f
		} else {
			out = append(out, f)
		}
		if strings.Count(f, "`")%2 == 1 {
			if open < 0 {
				open = len(out) - 1
			} else {
				open = -1
			}
		}
	}
	if open >= 0 { // no pair: its words are words again
		out = append(out[:open], strings.Fields(out[open])...)
	}
	return out
}

// width is how many columns s takes, as the check counts them: a rune
// one, a tab to the next multiple of 8.
func width(s string) int { return utf8.RuneCountInString(untab(s)) }

// leader is the mark a line of a program's comment leads with: its
// indent, then // or #, and a space; "" for a line of no comment, code, a
// directive, //go:build, a #!, or a line of a code block, // and a tab, as
// gofmt writes one.
func leader(line string) string {
	body := strings.TrimLeft(line, " \t")
	for _, m := range []string{"// ", "# "} {
		if strings.HasPrefix(body, m) {
			return line[:len(line)-len(body)] + m
		}
	}
	return ""
}
