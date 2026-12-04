// listing is a folder as listed reads it: the thing, for the note ed holds
// unsaved in it, which is read as ed holds it (see); what is left of the
// megabyte; where the read stopped, once it has; and the entries named
// and not read yet, in the order they were named (read).
type listing struct {
	th   thing
	left int64
	why  error
	next []unread
}
