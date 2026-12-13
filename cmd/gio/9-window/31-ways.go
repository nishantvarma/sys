// ways gives each arrow key's direction, for the eye to go after ` (toward).
var ways = map[key.Name]image.Point{
	key.NameLeftArrow:  {-1, 0},
	key.NameRightArrow: {1, 0},
	key.NameUpArrow:    {0, -1},
	key.NameDownArrow:  {0, 1},
}
