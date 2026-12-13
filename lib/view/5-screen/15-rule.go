func rule(w int) line {
	k := (&ink{}).add(strings.Repeat("─", max(0, w)), palette.Rule, "",
		false)
	return line{ink: k}
}
