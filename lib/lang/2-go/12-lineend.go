func (g *golang) lineEnd(pos token.Pos) token.Pos {
	a := g.fs.Position(pos).Offset
	if i := bytes.IndexByte(g.src[a:], '\n'); i >= 0 {
		return pos + token.Pos(i)
	}
	return pos + token.Pos(len(g.src)-a)
}
