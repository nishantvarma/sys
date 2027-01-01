// Run is what runs for a name: the group by its path, and the name that it has
// there, which is "" for what the group is itself; the text; and the address
// of the group, whole, where that is one.
type Run struct{ Group, Name, Text, Of string }
