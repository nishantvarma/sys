func more(n, w int) line {
	k := (&ink{}).add(fmt.Sprintf(" +%d", n), look.Quiet, "", false)
	return line{ink: k.clip(w).pad(w, "")}
}
