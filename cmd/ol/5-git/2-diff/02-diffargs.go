// diffArgs is how the diff asks git for a diff it reads, and git apply takes
// again (patch), the same whatever the person's settings say: no colour, no
// external diff and no textconv, so each line is the file's; three lines of
// context, git's own, for git apply refuses a hunk with none, as
// diff.context=0 makes it; a submodule as a hunk naming the commit it is at,
// where diff.submodule=log lists its commits, no patch at all; no renames, so
// that each file is one path; and the prefixes git apply takes, a/ and b/.
var diffArgs = []string{"diff", "--no-color", "--no-ext-diff",
	"--no-textconv", "-U3", "--submodule=short", "--no-renames",
	"--src-prefix=a/", "--dst-prefix=b/"}
