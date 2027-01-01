// verbs are fr's verbs by name; any other first word is the file of a desk
// (openVerb). Those of a desk say what they take, and how many words that is
// at the least (says). The last two are what a pane tells fr of itself.
var verbs = map[string]func(args []string) error{
	"-w":    windowVerb,
	"add":   says(0, "add [%NAME] [TEXT]"),
	"away":  says(0, "away [NAME | PATTERN]"),
	"close": says(0, "close [NAME]"),
	"full":  says(0, "full [NAME]"),
	"go":    says(1, "go NAME | -"),
	"hand":  says(1, "hand TEXT"),
	"loose": says(0, "loose [NAME | PATTERN]"),
	"move":  says(2, "move TAB GROUP"),
	"names": says(0, "names"),
	"press": says(1, "press NAME"),
	"read":  says(0, "read [NAME]"),
	"show":  says(1, "show NAME | SHAPE | -"),
	"type":  says(2, "type [-y] NAME TEXT"),
	"what":  says(0, "what [NAME]"),

	"ended": toldVerb((*host).ended),
	"said":  toldVerb((*host).said),
}

// words are those of a desk by name, as says is told them.
var words []string
