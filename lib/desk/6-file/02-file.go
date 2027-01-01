// File reads the text of a desk from a file, or with "" what every desk begins
// as, and the names that all desks share.
func File(at string) (*Desk, error) {
	begins := filepath.Join(Tree, "cmd/fr/desk")
	text, err := os.ReadFile(cmp.Or(at, begins))
	if err != nil {
		return nil, err
	}
	shared, err := os.ReadFile(filepath.Join(Tree, "cmd/fr/names"))
	if err != nil {
		return nil, err
	}
	return Read(string(text), string(shared))
}
