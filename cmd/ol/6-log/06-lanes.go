// lanes draws the graph of cs, newest first, before each commit's text, as
// gitk and tig draw one: a lane is a line of history going down to the commit
// it waits for, a parent. A commit takes the lane waiting for it, else a free
// one, ●, and hands it to its first parent; the other lanes that waited for it
// end there, ─╯; and each other parent, a merge's, takes the lane waiting for
// it, ─┤, else a free one, ─╮, on the left ├ and ╭. │ is a lane going on, and
// ┼ one that a line across passes over.
func lanes(cs []commit) {
	var waits []string // the commit each lane waits for, "" for none
	for _, c := range cs {
		at := slices.Index(waits, c.hash)
		if at < 0 {
			at = slices.Index(waits, "")
		}
		if at < 0 {
			at, waits = len(waits), append(waits, "")
		}
		was, mark := slices.Clone(waits), map[int]rune{at: '●'}
		for i, w := range was {
			if i != at && w == c.hash {
				waits[i], mark[i] = "", '╯'
			}
		}
		waits[at] = ""
		for i, p := range c.parents {
			if i == 0 {
				waits[at] = p
				continue
			}
			k, g := slices.Index(waits, p), '┤'
			if k < 0 {
				k, g = len(waits), '╮'
				for j, w := range waits {
					_, taken := mark[j]
					if w == "" && !taken {
						k = j
						break
					}
				}
				if k == len(waits) {
					waits = append(waits, "")
				}
				waits[k] = p
			}
			if k < at {
				g = map[rune]rune{'┤': '├', '╮': '╭'}[g]
			}
			mark[k] = g
		}
		lo, hi := at, at
		for k := range mark {
			lo, hi = min(lo, k), max(hi, k)
		}
		var b strings.Builder
		for i := range max(len(was), len(waits)) {
			g, marked := mark[i]
			going := i < len(was) && was[i] != ""
			across := lo < i && i < hi
			switch {
			case marked:
			case going && across:
				g = '┼'
			case going:
				g = '│'
			case across:
				g = '─'
			default:
				g = ' '
			}
			b.WriteRune(g)
			if lo <= i && i < hi {
				b.WriteRune('─')
			} else {
				b.WriteRune(' ')
			}
		}
		c.n.Text = strings.TrimRight(b.String(), " ") + " " + c.n.Text
		for len(waits) > 0 && waits[len(waits)-1] == "" {
			waits = waits[:len(waits)-1]
		}
	}
}
