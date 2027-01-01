// Of is the look of a kind (looks); a kind that looks does not name is in the
// foreground, and what is said of it faint.
func Of(kind string) look {
	l := looks[kind]
	if l.Color == "" {
		l.Color = Fore
	}
	if l.Said == "" {
		l.Said = Faint
	}
	return l
}
