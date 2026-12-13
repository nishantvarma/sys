// taken is the sel from a to c as a key takes it, be it one letter.
func taken(a, c pos) sel { return sel{a, c, a == c} }
