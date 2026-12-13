// interrupt receives SIGINT. A spawned child shares fm's process group, so
// a Ctrl-C aimed at it reaches fm too. fm catches SIGINT rather than
// ignoring it, for an ignored signal survives exec, and every descendant
// of a spawn would inherit a Ctrl-C that does nothing; a caught one resets
// to default.
var interrupt = make(chan os.Signal, 1)
