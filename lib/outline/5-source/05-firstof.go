func firstOf(cs ...*ast.CommentGroup) *ast.CommentGroup {
	for _, c := range cs {
		if c != nil {
			return c
		}
	}
	return nil
}
