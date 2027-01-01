// Package lang is what sys knows of a file's language: how a note is read
// (Parts), Go (Go) and Python (Python), each as the outline of its parts, and
// how its prose is set (Reflow). No file needs it: one that no reader here
// knows is still a text, read by its indent (tree.Text).
package lang

import (
	"bufio"
	"bytes"
	"cmp"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"io"
	"math"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	. "sys/lib/char"
	"sys/lib/pic"
	"sys/lib/tree"
)

<<others>>
