// listing is a folder as listed reads it. th carries the note ed holds unsaved
// in it (file). left is what remains of the megabyte, why says where the read
// stopped, next is the entries named and not read yet, in order (read), and
// ignored the paths git ignores there (ignored).
type listing struct {
	th      thing
	left    int64
	why     error
	next    []unread
	ignored map[string]bool
}
