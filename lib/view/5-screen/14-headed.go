// headed is the head line: path from home in its parts, the last bold, or,
// given a label, the label bold after the file. It is cut from the left when
// long, for its end names the place. The last part names id and each before it
// names its folder, so a click goes up there; … names the folder above the
// first shown.
func (v *Term) headed(path, id, label string, w int) line {
	parts, last := v.crumbs(path), label
	if label == "" {
		parts, last = parts[:len(parts)-1], parts[len(parts)-1]
		path = filepath.Dir(path)
	}
	k, xs := crumb(parts, last, label != "")
	for cut := 1; k.w > w-1 && cut <= len(parts); cut++ {
		k, xs = crumb(append([]string{"…"}, parts[cut:]...), last,
			label != "")
	}
	spots := make([]spot, len(xs))
	spots[len(xs)-1] = spot{x: xs[len(xs)-1], id: id}
	for i := len(xs) - 2; i >= 0; i-- {
		spots[i] = spot{x: xs[i], id: path}
		path = filepath.Dir(path)
	}
	spots[0].x = 0 // the margin is the first part's
	return line{ink: k.clip(w).pad(w, ""), spots: spots}
}
