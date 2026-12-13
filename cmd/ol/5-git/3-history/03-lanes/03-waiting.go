// waiting is the place in ls of the lane that waits for the commit hash, else
// of the first free one, which it adds where there is none.
func waiting(ls *[]lane, hash string) int {
	i := slices.IndexFunc(*ls, func(l lane) bool {
		return l.waits == hash
	})
	if i < 0 {
		i = slices.Index(*ls, lane{})
	}
	if i < 0 {
		i, *ls = len(*ls), append(*ls, lane{})
	}
	return i
}
