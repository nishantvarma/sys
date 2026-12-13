// tangle stitches a tree of chunks into one Go file: its root, with each
// \<<name>> replaced by the chunk it names and each \<<others>> by the
// chunks under its folder that no ref names. The root _name.go makes
// name.go, or the file -o names.
package main

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

func main() {
	chunks := map[string]chunk{}
	<<collect>>
	<<readroot>>
	<<placed>>
	<<write>>
}

<<others>>
