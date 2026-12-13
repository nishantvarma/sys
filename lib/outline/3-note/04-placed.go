// Placed is whether id is the address of a place, an absolute path: a
// file, a folder, or a line of one. What a program names by its place
// among its fellows, a diff's removed line or a lens's why, is no place,
// and opens nothing.
func Placed(id string) bool {
	p, _ := Address(id)
	return filepath.IsAbs(p)
}
