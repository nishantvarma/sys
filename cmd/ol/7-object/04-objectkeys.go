// objectKeys are the object lens's own key: enter runs the verb of its row.
var objectKeys = []binding{
	{tty.KEnter, "run the verb the row names, by p; else open what it" +
		" names", pick},
}

// init gives the object lens its keys: pick turns to a lens by name, so it
// reads lenses, which as a var could not hold it (lensKeys is a func for the
// same cycle).
func init() {
	for i := range lenses {
		if lenses[i].name == "object" {
			lenses[i].keys = objectKeys
		}
	}
}
