// call gives a tab or a group a name that no other beside it has, and shows
// it. What ran by its name alone has that as its text then.
func (d *Desk) call(n *Spot, name string) (Run, error) {
	l, in := n.Line, n.In
	if strings.Contains(name, "/") || in.Free(name) != name {
		return n.Run, fmt.Errorf("%q is no new name", name)
	}
	l.Text = l.says()
	l.rename(l.Name, name)
	in.Line.rename(l.Name, name)
	l.Name = name
	return d.Do("go", "", Run{Group: in.Run.Path(), Name: name})
}
