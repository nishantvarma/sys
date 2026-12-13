// sel runs from anchor to head, and the head is the cursor. A sel with
// anchor == head is the caret.
type sel struct{ anchor, head pos }
