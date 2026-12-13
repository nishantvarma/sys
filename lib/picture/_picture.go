// Package picture is a note drawn as its parts and the messages between
// them: each item is a box, and an item that starts with → is a message.
// It lays them out in cells, as a terminal shows text, so that one layout
// draws as SVG on a page and as runes in a terminal, as the lens's render
// draws it (`doc/design/lens`). Each part keeps its item's address, so a
// click on one names it (At).
package picture

import (
	"errors"
	"fmt"
	"html"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"sys/lib/outline"
)

<<others>>
