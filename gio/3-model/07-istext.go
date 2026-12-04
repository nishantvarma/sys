func (a *app) isText() bool { return a.tree != nil && a.tree.Kind == "text" }
