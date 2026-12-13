// sort puts a rank's boxes in the order of the mean place of what each is
// linked with in the rank before it, or after, or of its own place where that
// is nothing.
func (c *chart) sort(r []*box, before bool) {
	at, mean := c.places(), map[*box]float64{}
	for _, b := range r {
		mean[b] = float64(at[b])
		if near := b.linked(before); len(near) > 0 {
			sum := 0
			for _, o := range near {
				sum += at[o]
			}
			mean[b] = float64(sum) / float64(len(near))
		}
	}
	slices.SortStableFunc(r, func(a, b *box) int {
		return cmp.Compare(mean[a], mean[b])
	})
}
