package view

import (
	"slices"

	"sys/outline"
)

// rows are what the view lays out: the kids of the tree drawn last, a row
// each; and of an outline the rows each part shows under it
// (under). None before the first draw.
func (v *Term) rows() []*outline.Node {
	switch {
	case v.last == nil:
		return nil
	case !v.isOutline():
		return v.last.Kids
	}
	var out []*outline.Node
	var walk func(ns []*outline.Node)
	walk = func(ns []*outline.Node) {
		for _, n := range ns {
			out = append(out, n)
			walk(v.under(n))
		}
	}
	walk(v.under(v.last))
	return out
}

// curRow is the index of the cursor's row among rows (cursor), else the
// first's.
func (v *Term) curRow(rows []*outline.Node) int {
	return max(0, slices.Index(rows, v.cursor(rows)))
}
