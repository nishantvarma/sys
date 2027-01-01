// reads are the keys every view reads alike
// (`doc/design/keys.md:/One set for reading/`): moves among the rows
// shown and a search of them.
var reads = []binding{
	{"g", "first row", "", move(-1<<30, 0)},
	{"G", "last row", "", move(1<<30, 0)},
	{"j", "down", "", move(1, 0)},
	{"k", "up", "", move(-1, 0)},
	{tty.KPgUp, "page up", "", move(0, -1)},
	{tty.KPgDn, "page down", "", move(0, 1)},
	{"/", "search", "/", search(1)},
	{"n", "next match", "", search(1)},
	{"N", "prev match", "", search(-1)},
}
