// Token is the map key a binding table looks up: the name, else the rune
// as a string.
func (k Key) Token() string {
	if k.Name != "" {
		return k.Name
	}
	return string(k.Rune)
}
