// init gives the info lens its keys: pick turns to a lens by name, so it
// reads lenses, which as a var could not hold it (lensKeys is a func for the
// same cycle).
func init() {
	for i := range lenses {
		if lenses[i].name == "info" {
			lenses[i].keys = infoKeys
		}
	}
}
