// lay lays a desk out: its text in, and the same text out, each group with its
// place in a room of W by H letters, or - where it does not show.
//
//	lay [-t] [-e FILE] [-n FILE] [WxH] [SHAPE]
//
//	-e FILE  the names that the desk in this file runs, and that would end
//	         were it the text that comes in: a line each, and no more
//	-n FILE  the names that all desks share, the tree's cmd/fr/names
//	-t       what is seen instead: a line a group, its place and its tag,
//	         and under it a line a tab, where more than one shows; and at
//	         last the desk's own tag, the bottom row
//	WxH      the room, and with none no place is said
//	SHAPE    the groups are poured into this, and no place by hand is kept
//
// What is wrong with a text is said with its line, and then nothing comes out;
// and a text of no group has nothing to lay.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	. "sys/lib/char"
	"sys/lib/desk"
	"sys/lib/tty"
)

func main() {
	share := filepath.Join(desk.Tree, "cmd", "fr", "names")
	ends := flag.String("e", "", "say what of this desk would end")
	names := flag.String("n", share, "the names that all desks share")
	tags := flag.Bool("t", false, "say what is seen: places, and tags")
	flag.Parse()
	text, err := io.ReadAll(os.Stdin)
	check(err)
	shared, err := os.ReadFile(*names)
	check(err)
	d, err := desk.Read(string(text), string(shared))
	check(err)
	if len(d.List()) == 0 {
		check(fmt.Errorf("nothing to lay"))
	}
	if *ends != "" {
		text, err := os.ReadFile(*ends)
		check(err)
		was, err := desk.Read(string(text), string(shared))
		check(err)
		is := d.Heirs(was)
		for _, r := range was.Runs() {
			if _, on := is[r]; !on {
				fmt.Println("%" + was.Called(r))
			}
		}
		return
	}
	args, w, h := flag.Args(), 0, 0
	if len(args) > 0 {
		if n, _ := fmt.Sscanf(args[0], "%dx%d", &w, &h); n == 2 {
			args = args[1:]
		}
	}
	if shape := strings.Join(args, " "); shape != "" {
		d.Pour(shape)
	}
	if w == 0 { // it is asked all the same whether it can be laid
		_, err = d.Lay(999, 999)
		check(err)
		fmt.Print(d)
		return
	}
	s, err := d.Lay(w, h)
	check(err)
	if *tags {
		fmt.Print(seen(d, s, ""))
		fmt.Println(s.At.String() + "  " + row(d.Tag(s, "")))
		return
	}
	place(s)
	fmt.Print(d)
}

<<others>>
