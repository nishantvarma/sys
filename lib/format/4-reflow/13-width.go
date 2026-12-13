// width is how many columns s takes, as the check counts them.
func width(s string) int { return utf8.RuneCountInString(outline.Untab(s)) }
