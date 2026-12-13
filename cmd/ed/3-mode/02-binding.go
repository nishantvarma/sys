// binding maps a key to an action. An empty desc hides it from help, as
// for the arrows, whose h j k l twins document them.
type binding struct {
	key  string
	desc string
	act  func(*editor)
}
