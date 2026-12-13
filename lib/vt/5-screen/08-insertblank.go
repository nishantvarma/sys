// insertblank inserts n blank cells at the cursor, those after them
// moving right and off the line's end, st's tinsertblank.
func (t *Term) insertblank(n int) {
	n = limit(n, 0, t.cols-t.c.x)
	line := t.lines[t.c.y]
	copy(line[t.c.x+n:], line[t.c.x:t.cols-n])
	t.clearregion(t.c.x, t.c.y, t.c.x+n-1, t.c.y)
}
