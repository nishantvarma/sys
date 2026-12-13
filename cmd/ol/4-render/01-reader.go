// reader reads one kind of thing into its parts
// (`doc/design/lens.md:/The reader, by kind/`): files whose names end in
// suffix, or notes for "". thing and by make the lens's word, as in "Go, by
// its declarations". On an error read returns what it read before it stopped.
// A program reader runs apart, too slow to run for every file of a folder
// (listed).
type reader struct {
	suffix, thing, by string
	read              func(r io.Reader, id string) ([]*outline.Node, error)
	program           bool
}
