// changed is a section's files as git's diff of them says, a node each: its
// letter, A added, D deleted, else M, and its path from the top; under it what
// its header says that no letter does, a mode changed, a binary, as meta; and
// its hunks, each its head (within), and under it its lines, each by what it
// does, added, removed or kept, or meta, a note on the line above, \ No
// newline. A file and its lines added and kept are named by their places, so
// that a move says them to cur and enter opens them (reach), but a file held
// elsewhere (held), whose lines here are not its lines as it is: a staged
// file's, while it holds more unstaged. The rest are named by the section and
// the file they are in: a hunk by the line it starts at, @2, and any other row
// by its place among the rows of the part it is in, .4, so
// unstaged#/sys/note@2.4 is the fourth line of note's hunk at line 2.
func changed(top, section, diff string,
	held func(path string) bool) []*outline.Node {
	var files []*outline.Node
	var f, h *outline.Node
	path, name := "", ""    // the file's, and its rows' name
	placed, now := false, 0 // if they name places; the line it is at now
	next := func(part string, rows []*outline.Node) string {
		return part + "." + strconv.Itoa(len(rows)+1)
	}
	for _, l := range strings.Split(strings.TrimSuffix(diff, "\n"), "\n") {
		text := strings.ReplaceAll(l, "\t", "        ")
		switch {
		case strings.HasPrefix(l, "diff --git "):
			rel := named(l)
			path = filepath.Join(top, rel)
			name = section + "#" + path
			placed = held == nil || !held(path)
			f = &outline.Node{ID: name, Kind: "file",
				Text: "M " + rel}
			if placed {
				f.ID = path
			}
			files, h = append(files, f), nil
		case strings.HasPrefix(l, "diff --cc "),
			strings.HasPrefix(l, "* Unmerged path "):
			f, h = nil, nil // unmerged, named apart (names)
		case f == nil:
		case strings.HasPrefix(l, "@@"):
			now = hunk(l)
			h = &outline.Node{ID: name + "@" + strconv.Itoa(now),
				Kind: "hunk", Text: within(l, now)}
			f.Kids = append(f.Kids, h)
		case h != nil:
			n := &outline.Node{ID: next(h.ID, h.Kids),
				Kind: "meta", Text: text}
			switch {
			case strings.HasPrefix(l, `\`):
			case strings.HasPrefix(l, "-"):
				n.Kind = "del"
			default:
				n.Kind = "same"
				if strings.HasPrefix(l, "+") {
					n.Kind = "add"
				}
				if placed {
					n.ID = outline.At(path, now)
				}
				now++
			}
			h.Kids = append(h.Kids, n)
		case strings.HasPrefix(l, "new file"):
			f.Text = "A" + f.Text[1:]
		case strings.HasPrefix(l, "deleted file"):
			f.Text = "D" + f.Text[1:]
		case !strings.HasPrefix(l, "index ") &&
			!strings.HasPrefix(l, "--- ") &&
			!strings.HasPrefix(l, "+++ "):
			m := &outline.Node{ID: next(name, f.Kids),
				Kind: "meta", Text: text}
			f.Kids = append(f.Kids, m)
		}
	}
	return files
}
