func more(n, w int) line {
	k := (&ink{}).add(fmt.Sprintf(" +%d", n), palette.Quiet, "", false)
	return line{ink: k.clip(w).pad(w, "")}
}
