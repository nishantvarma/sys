// crumb is the head's path and the column each part starts at, the last's
// last: parts soft with a quiet / after each, : after the file when the last
// is an item's label.
func crumb(parts []string, last string, item bool) (*ink, []int) {
	k := (&ink{}).add(" ", "", "", false)
	var xs []int
	for i, p := range parts {
		sep := " / "
		if item && i == len(parts)-1 {
			sep = " : "
		}
		xs = append(xs, k.w)
		k.add(printable(p), palette.Soft, "", false)
		k.add(sep, palette.Quiet, "", false)
	}
	xs = append(xs, k.w)
	return k.add(printable(last), palette.Fore, "", true), xs
}
