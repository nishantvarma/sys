// deletechar deletes n cells at the cursor, those after them moving
// left, st's tdeletechar.
func (t *Term) deletechar(n int) {
	n = limit(n, 0, t.cols-t.c.x)
	line := t.lines[t.c.y]
	copy(line[t.c.x:], line[t.c.x+n:])
	t.clearregion(t.cols-n, t.c.y, t.cols-1, t.c.y)
}
