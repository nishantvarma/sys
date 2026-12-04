// ways are the arrows, each the way it points, as the eye goes after `
// (toward)
var ways = map[key.Name]image.Point{
	key.NameLeftArrow:  {-1, 0},
	key.NameRightArrow: {1, 0},
	key.NameUpArrow:    {0, -1},
	key.NameDownArrow:  {0, 1},
}
