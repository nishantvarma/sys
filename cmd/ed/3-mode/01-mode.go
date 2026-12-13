type mode interface {
	key(e *editor, k tty.Key)
	name() string
	// pastEnd reports whether the cursor may rest past the last rune, at
	// the insertion point.
	pastEnd() bool
}
