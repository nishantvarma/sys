func (g *golang) at(pos token.Pos) string {
	return tree.At(g.id, g.fs.Position(pos).Line-g.off)
}
