// unpushed are the commits HEAD has that the branch it pushes to has not, what
// P pushes; none where it pushes to none.
func unpushed(top string) ([]commit, error) {
	_, up, err := branches(top)
	if err != nil || up == "" {
		return nil, err
	}
	return commits(top, up+"..HEAD")
}
