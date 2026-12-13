// uncommitted undoes the commit id, C's way back: what it changed is staged
// again, and no file is touched. git is read again first, for a commit made
// since would go with it unseen; and a merge has two ways back, the first
// commit none, so neither is undone here.
func uncommitted(top, id string) error {
	ahead, err := unpushed(top)
	switch {
	case err != nil:
		return err
	case len(ahead) == 0 || ahead[0].n.ID != id:
		return errors.New("changed since it was read")
	case len(ahead[0].parents) != 1:
		return errors.New("a merge, or the first:" +
			" undo it in a terminal")
	}
	_, err = git(top, "", "reset", "--soft", ahead[0].parents[0])
	return err
}
