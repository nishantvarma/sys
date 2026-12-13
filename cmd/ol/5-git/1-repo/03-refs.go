// refs are the folders where a change to the repository's history shows
// (watch): own, git's own folder or a worktree's, where a stage, a commit and
// an amend write the index, and each remote's, in the folder shared, where a
// push writes the ref of the branch it pushed.
func refs(own, shared string) []string {
	out, remotes := []string{own}, filepath.Join(shared, "refs", "remotes")
	es, _ := os.ReadDir(remotes)
	for _, e := range es {
		if e.IsDir() {
			out = append(out, filepath.Join(remotes, e.Name()))
		}
	}
	return out
}
