// From is the run that a program is of, as it was told: by $FR, view/read, its
// group and its name parted at the last /; and by $card, where that is a name,
// %1, the tab that shows under the tag that it was pressed on.
func From(fr, card string) Run {
	r := Run{Group: fr}
	if i := strings.LastIndex(fr, "/"); i >= 0 {
		r.Group, r.Name = fr[:i], fr[i+1:]
	}
	if name, ok := strings.CutPrefix(card, "%"); ok {
		r.Name = strings.TrimPrefix(name, r.Group+"/")
	}
	return r
}
