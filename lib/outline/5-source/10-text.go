// text is the source from one place to another as one line: each run of
// space, line breaks too, becomes one space, and a brace that ends it is
// dropped. A declaration that does not parse may have no end, and then its
// line ends it.
func (g *golang) text(from, to token.Pos) string {
	a, b := g.fs.Position(from).Offset, g.fs.Position(to).Offset
	if !to.IsValid() || b < a {
		b = g.fs.Position(g.lineEnd(from)).Offset
	}
	s := strings.Join(strings.Fields(string(g.src[a:b])), " ")
	return strings.TrimSpace(strings.TrimSuffix(s, "{"))
}
