// graphic0 is DEC's special graphics from 0x41 to 0x7e, as st has it
// from rxvt: 0 where a rune is itself.
var graphic0 = [62]rune{
	'↑', '↓', '→', '←', '█', '▚', '☃', // A to G
	0, 0, 0, 0, 0, 0, 0, 0, // H to O
	0, 0, 0, 0, 0, 0, 0, 0, // P to W
	0, 0, 0, 0, 0, 0, 0, ' ', // X to _
	'◆', '▒', '␉', '␌', '␍', '␊', '°', '±', // ` to g
	'␤', '␋', '┘', '┐', '┌', '└', '┼', '⎺', // h to o
	'⎻', '─', '⎼', '⎽', '├', '┤', '┴', '┬', // p to w
	'│', '≤', '≥', 'π', '≠', '£', '·', // x to ~
}
