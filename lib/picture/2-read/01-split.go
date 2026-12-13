// split parts an item's text as a row is cut (outline.Cut): the label
// before its first run of two spaces or more, the note after with its
// spaces closed up. An item with no such run is a label alone.
func split(text string) (label, note string) {
	name, said := outline.Cut(text)
	if said == "" {
		return strings.TrimSpace(text), ""
	}
	return strings.TrimSpace(name), strings.Join(strings.Fields(said), " ")
}
