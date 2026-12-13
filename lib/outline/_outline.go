// Package outline is the tree a view draws. A program says what to show as
// nodes; a view, on the terminal, in a window or on a page, says how, and
// hands back what was pressed. All of it is plain data, so a view can be
// at the other end of a pipe or a socket (`doc/design/view`).
package outline

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"sys/lib/tty"
)

<<others>>
