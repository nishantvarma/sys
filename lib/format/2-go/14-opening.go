func opening(s *ast.TypeSpec) token.Pos {
	switch t := s.Type.(type) {
	case *ast.StructType:
		return t.Fields.Opening
	case *ast.InterfaceType:
		return t.Methods.Opening
	}
	return s.End()
}
