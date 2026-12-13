// Stand is how many lines of was, a text as drawn last, stand in now, the text
// drawn again: head at its start and tail at its end, with what changed
// between them. It is none where either is no text.
func Stand(was, now *Node) (head, tail int) {
	if was == nil || now == nil || was.Kind != "text" ||
		now.Kind != "text" {
		return 0, 0
	}
	a, b := was.Kids, now.Kids
	same := func(i, j int) bool {
		return a[i] == b[j] || reflect.DeepEqual(a[i], b[j])
	}
	n := min(len(a), len(b))
	for head < n && same(head, head) {
		head++
	}
	for tail < n-head && same(len(a)-1-tail, len(b)-1-tail) {
		tail++
	}
	return head, tail
}
