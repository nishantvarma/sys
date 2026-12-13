// parts reads a block of lines, all at one indent or past it, each
// paragraph's text as written; spans sets their runs after.
func parts(ls []line, id string) []*outline.Node {
	var out []*outline.Node
	run := false // out ends with a paragraph the next line can run on
	for i := 0; i < len(ls); {
		l := ls[i]
		if l.text == "" {
			run, i = false, i+1
			continue
		}
		if n, end := bounded(ls, i, id); n != nil {
			out, run, i = append(out, n), false, end
			continue
		}
		end := i + 1
		for end < len(ls) &&
			(ls[end].text == "" || ls[end].in > l.in) {
			end++
		}
		under := ls[i+1 : end]
		for len(under) > 0 && under[len(under)-1].text == "" {
			under = under[:len(under)-1]
		}
		parted := i+1+len(under) < end // a blank line after the block
		item := outline.Marked.MatchString(l.text)
		// an item holds its block past a blank line
		apart := len(under) > 0 && under[0].text == "" && !item
		if run && outline.Mark(l.text) == 0 {
			out[len(out)-1].Text += " " + l.text
		} else {
			own := under
			if apart {
				own = nil
			} else {
				under = nil
			}
			n := part(l, own, id)
			out, run = append(out, n), n.Kind == "para"
		}
		// what is under the line, not its own, goes on at its level
		if len(under) > 0 {
			out, run = append(out, parts(under, id)...), false
		}
		run, i = run && !parted, end
	}
	return out
}
