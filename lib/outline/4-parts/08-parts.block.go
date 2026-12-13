// parts reads a block of lines, all at one indent or past it, each
// paragraph's text as written; spans sets their runs after.
func parts(ls []line, id string) []*Node {
	var out []*Node
	gap := true  // a blank line before this one, or the block's start
	run := false // out ends with a paragraph, which a line can run on
	for i := 0; i < len(ls); {
		l := ls[i]
		if l.text == "" {
			gap, i = true, i+1
			continue
		}
		end := i + 1
		switch {
		case fence(l.text) != "":
			end = shut(ls, i)
			out = append(out, code(ls[i+1:end], l.in, At(id, l.n)))
			gap, run, i = false, false, end+1
			continue
		case tabled(ls[i:]):
			for end < len(ls) &&
				strings.HasPrefix(ls[end].text, "|") {
				end++
			}
			out = append(out, table(ls[i:end], id))
			gap, run, i = false, false, end
			continue
		case head(l.text) > 0: // to a head as high, past any code
			for end < len(ls) && !(ls[end].in <= l.in &&
				head(ls[end].text) > 0 &&
				head(ls[end].text) <= head(l.text)) {
				if fence(ls[end].text) != "" {
					end = shut(ls, end)
				}
				end++
			}
			end = min(end, len(ls))
			n := &Node{ID: At(id, l.n), Kind: "section",
				Text: strings.TrimLeft(l.text, "# "),
				Kids: parts(ls[i+1:end], id)}
			out = append(out, n)
			gap, run, i = true, false, end
			continue
		}
		for end < len(ls) &&
			(ls[end].text == "" || ls[end].in > l.in) {
			end++
		}
		under := ls[i+1 : end]
		for len(under) > 0 && under[len(under)-1].text == "" {
			under = under[:len(under)-1]
		}
		parted := i+1+len(under) < end // a blank line after the block
		apart := len(under) > 0 && under[0].text == "" &&
			!marked.MatchString(l.text) // an item holds its block
		plain := !marked.MatchString(l.text) && !isRow(l)
		if !gap && run && plain {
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
			out = append(out, parts(under, id)...)
			parted, run = true, false
		}
		gap, i = parted, end
	}
	return out
}
