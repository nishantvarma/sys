// verbs are fr's verbs by name; any other first word is a frame. Those
// that reach a frame run only in one (framed).
var verbs = map[string]func(args []string) error{
	"-w":    windowVerb,
	"close": framed(closeVerb),
	"hand":  framed(handVerb),
	"label": framed(labelVerb),
	"panel": framed(panelVerb),
	"read":  framed(readVerb),
	"slots": slotsVerb,
	"tab":   framed(tabVerb),
	"type":  framed(typeVerb),
}
