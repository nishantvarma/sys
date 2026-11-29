// listing is a folder as listed reads it: the thing, for the note ed holds
// unsaved in it, which is read as ed holds it (see); what is left of the
// megabyte; and where the read stopped, once it has.
type listing struct {
	th   thing
	left int64
	why  error
}
