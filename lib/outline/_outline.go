// Package outline is the tree a view draws. A program says what to show as
// nodes; a view, on the terminal or in a window, says how, and
// hands back what was pressed. All of it is plain data, so a view can be
// at the other end of a pipe or a socket (`doc/design/view.md`). It reads any
// text by its indent (Text), and no format, which is `lib/format`'s.
package outline

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	. "sys/lib/char"
	"sys/lib/tty"
)

<<others>>
