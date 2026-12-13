// live takes terminal t's view to its screen, from the rows gone off its top.
func live(t *vt.Term) { t.Scroll(-t.Back()) }
