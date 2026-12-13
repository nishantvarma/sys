func blank(w int) line {
	return line{ink: (&ink{}).pad(w, "")}
}
