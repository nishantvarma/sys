// csi is a CSI sequence read, st's CSIEscape: what came after ESC [, a
// ? first for DEC's private ones, its numbers, and its final byte, the
// mode, with the byte after it, for the two-byte ones.
type csi struct {
	buf  []byte
	priv bool
	arg  [escargsiz]int
	narg int
	mode [2]byte
}
