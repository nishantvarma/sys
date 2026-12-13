// lanes draws the graph of cs, newest first, before each commit's text, as
// gitk and tig draw one: a lane is a line of history going down to the commit
// it waits for, a parent. A commit takes the lane waiting for it, else a free
// one, ●, and hands it to its first parent; the other lanes that waited for it
// end there, ─╯; and each other parent, a merge's, takes the lane waiting for
// it, ─┤, else a free one, ─╮, on the left ├ and ╭. │ is a lane going on, and
// ┼ one that a line across passes over.
func lanes(cs []commit) {
	var ls []lane
	for _, c := range cs {
		at := waiting(&ls, c.hash)
		ls[at] = lane{mark: '●'}
		for i, l := range ls {
			if l.waits == c.hash {
				ls[i] = lane{mark: '╯'}
			}
		}
		for i, p := range c.parents {
			if i == 0 {
				ls[at].waits = p
				continue
			}
			k, mark := waiting(&ls, p), '╮'
			if ls[k].waits == p {
				mark = '┤'
			}
			if k < at {
				mark = map[rune]rune{'┤': '├', '╮': '╭'}[mark]
			}
			ls[k] = lane{p, mark}
		}
		c.n.Text = drawn(ls) + " " + c.n.Text
		for i := range ls {
			ls[i].mark = 0
		}
	}
}
