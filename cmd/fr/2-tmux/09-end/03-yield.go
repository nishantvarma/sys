// yield gives the place of tps[at], a tab that goes, to the live tabs in sight
// beside it, and the eye to the one before it (only), or with none beside it
// to the next live tab. One out of sight has no place to give.
func (w window) yield(tps []tabPane, at int) error {
	if !tps[at].Sight {
		return nil
	}
	var ps []tabPane // the nearest before it first
	for i, tp := range tps {
		switch {
		case i == at || !tp.Sight || tp.dead:
		case i < at:
			ps = append([]tabPane{tp}, ps...)
		default:
			ps = append(ps, tp)
		}
	}
	if len(ps) > 0 {
		return w.only(ps...)
	}
	if n, ok := next(tps, at); ok {
		return w.goTo(n)
	}
	return nil
}
