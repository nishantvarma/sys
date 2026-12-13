// act is what one of the view's keys does to the tree drawn last, given the
// line it asked: it says the row the cursor goes to, or moved false where it
// stays.
type act func(v *Term, line string) (to string, moved bool)
