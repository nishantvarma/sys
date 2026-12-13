func body(d *ast.FuncDecl) token.Pos {
	if d.Body != nil {
		return d.Body.Lbrace
	}
	return d.End()
}
