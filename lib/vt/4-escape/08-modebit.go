// modebit is m with bit set, or not, st's MODBIT.
func modebit(m mode, set bool, bit mode) mode {
	if set {
		return m | bit
	}
	return m &^ bit
}
