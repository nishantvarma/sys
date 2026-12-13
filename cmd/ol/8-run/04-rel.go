// rel makes the path in id relative to dir where it starts id, a place in
// dir, note:5, or follows its #, a row named by one, a diff's removed line
// unstaged#note@2.4. dir further in is a path's own, as in a copy of dir kept
// within it, and stays; any other id stays as it is, such as diff#1.
func rel(dir, id string) string {
	return strings.Replace(strings.TrimPrefix(id, dir+"/"), "#"+dir+"/",
		"#", 1)
}
