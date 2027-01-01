// thing is what the lens is on: the address at, its path, and the note there
// (tree.File) with its text. held is the texts that eds hold unsaved there
// (held): the note's own, or for a folder those of the files in it. why says
// why there is no note. For a commit, repo:hash, path is its repository, a
// folder, and commit its hash.
type thing struct {
	at, path string
	commit   string
	dir      bool
	note     string
	text     []byte
	held     map[string][]byte
	why      error
}
