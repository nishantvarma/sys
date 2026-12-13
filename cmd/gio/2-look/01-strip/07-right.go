// right puts r at the right end of a line w wide, when it fits whole.
func (k *strip) right(r *strip, w int) *strip {
	if k.w+r.w < w {
		k.pad(w-r.w-1, "")
		k.runs, k.w = append(k.runs, r.runs...), k.w+r.w
	}
	return k
}
