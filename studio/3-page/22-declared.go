// declared is whether a run is the name its part declares.
func declared(r *outline.Node) bool { return r.Kind == "name" }
