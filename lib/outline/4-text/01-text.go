// Text reads text as an outline, by its indent, as Python reads code: a
// line's kids are the lines indented under it. A line that hangs under the
// line above it, past its mark (Mark), with no blank line between and no
// mark of its own, joins that line instead, as a wrapped item does. A
// blank line joins nothing, and the line after it says so (Gap). Tabs count
// to the next multiple of 8. Each node is of kind line, and its id is id:n,
// where n is the line it starts on. Nothing is guessed past the indent: text
// with no structure is a list of lines. Text is the fallback for a text whose
// format no reader knows (`lib/format`).
func Text(r io.Reader, id string) []*Node {
	type level struct {
		in int
		n  *Node
	}
	var top []*Node
	var up []level
	hang := -1 // the column a wrapped line goes on at, or -1 for none
	gap := false
	s := bufio.NewScanner(r)
	s.Buffer(nil, Big+1) // a line may be all of a text (File)
	for ln := 1; s.Scan(); ln++ {
		line := Untab(s.Text())
		body := strings.TrimLeft(line, " ")
		if body == "" {
			hang, gap = -1, true
			continue
		}
		in := len(line) - len(body)
		mk := Mark(body)
		body = strings.TrimRight(body, " ")
		if in == hang && mk == 0 {
			n := up[len(up)-1].n
			n.Text += " " + body
			continue
		}
		at := At(id, ln)
		n := &Node{ID: at, Kind: "line", Text: body, Gap: gap}
		gap = false
		for len(up) > 0 && up[len(up)-1].in >= in {
			up = up[:len(up)-1]
		}
		if len(up) == 0 {
			top = append(top, n)
		} else {
			p := up[len(up)-1].n
			p.Kids = append(p.Kids, n)
		}
		up = append(up, level{in, n})
		hang = -1
		if mk > 0 {
			hang = in + utf8.RuneCountInString(body[:mk])
		}
	}
	return top
}
