// lone is whether the frame is one slot, however many tabs it shows: it has no
// tab line and no eye to give.
func (s *studio) lone() bool {
	return len(leaves(s.frame)) < 2
}
