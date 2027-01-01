package main

import (
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	. "sys/lib/char"
)

// printed is txt as face f prints it, a row of cells.
func printed(f *typeface, txt string, fg, bg color.NRGBA) *image.RGBA {
	on := image.NewRGBA(image.Rect(0, 0,
		utf8.RuneCountInString(txt)*f.cell, f.high))
	f.print(on, txt, fg, bg, false)
	return on
}

// A line or a block is drawn to the cell's edges, here six pixels by six: #
// is the text's colour, + partly so, and . the ground.
func TestTile(t *testing.T) {
	f := &typeface{cell: 6, high: 6, ascent: 4}
	for i := range f.cache {
		f.cache[i] = map[rune]*bitmap{}
	}
	look := func(words string) (rows []string) {
		for _, w := range strings.Split(words, NL) {
			img := printed(f, w, color.NRGBA{255, 255, 255, 255},
				color.NRGBA{0, 0, 0, 255})
			for y := range f.high {
				row := ""
				for x := range img.Rect.Dx() {
					switch img.RGBAAt(x, y).G {
					case 0:
						row += "."
					case 255:
						row += "#"
					default:
						row += "+"
					}
				}
				rows = append(rows, row)
			}
		}
		return rows
	}
	for _, c := range []struct {
		rule, words string
		want        []string
	}{
		{"a block inks its part, to the edges", "█▀▄", []string{
			"############......",
			"############......",
			"############......",
			"######......######",
			"######......######",
			"######......######"}},
		{"a quarter is half each way", "▖▚▟", []string{
			"......###......###",
			"......###......###",
			"......###......###",
			"###......#########",
			"###......#########",
			"###......#########"}},
		{"an eighth is a pixel at least", "▏▕▁", []string{
			"#..........#......",
			"#..........#......",
			"#..........#......",
			"#..........#......",
			"#..........#......",
			"#..........#######"}},
		{"a shade is the whole cell, in part", "░", strings.Fields(
			strings.Repeat("++++++ ", 6))},
		{"a line joins the next row's", lines("│", "│"),
			strings.Fields(strings.Repeat("..#... ", 12))},
		{"half a line ends at the middle, a heavy one is two wide",
			"╵╹╻╿", []string{
				"..#.....##..........##..",
				"..#.....##..........##..",
				"..#.....##..........##..",
				"..............##....#...",
				"..............##....#...",
				"..............##....#..."}},
		{"a corner is whole", lines("┌┐", "└┘"), []string{
			"............",
			"............",
			"..#######...",
			"..#.....#...",
			"..#.....#...",
			"..#.....#...",
			"..#.....#...",
			"..#.....#...",
			"..#######...",
			"............",
			"............",
			"............"}},
		{"each arm has its weight", "┼┿╂", []string{
			"..#.....#.....##..",
			"..#.....#.....##..",
			"##################",
			"..#...######..##..",
			"..#.....#.....##..",
			"..#.....#.....##.."}},
		{"a double line is open down its middle", "╠╬╣", []string{
			".#.#...#.#...#.#..",
			".#.#####.#####.#..",
			".#.............#..",
			".#.#####.#####.#..",
			".#.#...#.#...#.#..",
			".#.#...#.#...#.#.."}},
		{"a light line ends on it, crosses it or caps it", "╟╫╓",
			[]string{
				".#.#...#.#........",
				".#.#...#.#........",
				".#.#########.#####",
				".#.#...#.#...#.#..",
				".#.#...#.#...#.#..",
				".#.#...#.#...#.#.."}},
		{"a round corner meets its lines", lines("╭╮", "╰╯"), []string{
			"............",
			"............",
			"...++#++....",
			"..+++.+++...",
			"..++...++...",
			"..#.....#...",
			"..++...++...",
			"..+++.+++...",
			"...++#++....",
			"............",
			"............",
			"............"}},
	} {
		if got := look(c.words); !slices.Equal(got, c.want) {
			t.Errorf("%s: %s\ngot\n%s\nwant\n%s", c.rule,
				c.words, strings.Join(got, NL),
				strings.Join(c.want, NL))
		}
	}
	for _, r := range "┄╳a" {
		if f.tile(r) != nil {
			t.Errorf("%c is a tile, want it the font's", r)
		}
	}
}
