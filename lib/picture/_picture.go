// Package picture draws a flowchart, written as Mermaid writes one, in runes:
// text in, text out (Draw), so that a chart in a note is seen where a page
// would show it (`doc/design/lens.md`).
//
// A chart is laid out in ranks, as dot does: each box stands a rank past those
// it is reached from (rank); an arrow is a link from each rank to the next,
// through a bare box in the ranks it passes (thread); the boxes of a rank are
// put in the order that crosses fewest links (order), and as near as they can
// be to what they are linked with (settle); and where a link has to turn it
// gets a row of its own between the ranks (turns).
package picture

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	. "sys/lib/char"
)

<<others>>
