// blocks is the block elements from ▀ on, in Unicode's order: the parts of
// the cell each inks, and how strongly, of 255.
var blocks = [...]struct {
	parts []eighths
	ink   uint8
}{
	{[]eighths{{0, 0, 8, 4}}, 255},                 // ▀
	{[]eighths{{0, 7, 8, 8}}, 255},                 // ▁
	{[]eighths{{0, 6, 8, 8}}, 255},                 // ▂
	{[]eighths{{0, 5, 8, 8}}, 255},                 // ▃
	{[]eighths{{0, 4, 8, 8}}, 255},                 // ▄
	{[]eighths{{0, 3, 8, 8}}, 255},                 // ▅
	{[]eighths{{0, 2, 8, 8}}, 255},                 // ▆
	{[]eighths{{0, 1, 8, 8}}, 255},                 // ▇
	{[]eighths{{0, 0, 8, 8}}, 255},                 // █
	{[]eighths{{0, 0, 7, 8}}, 255},                 // ▉
	{[]eighths{{0, 0, 6, 8}}, 255},                 // ▊
	{[]eighths{{0, 0, 5, 8}}, 255},                 // ▋
	{[]eighths{{0, 0, 4, 8}}, 255},                 // ▌
	{[]eighths{{0, 0, 3, 8}}, 255},                 // ▍
	{[]eighths{{0, 0, 2, 8}}, 255},                 // ▎
	{[]eighths{{0, 0, 1, 8}}, 255},                 // ▏
	{[]eighths{{4, 0, 8, 8}}, 255},                 // ▐
	{[]eighths{{0, 0, 8, 8}}, 64},                  // ░
	{[]eighths{{0, 0, 8, 8}}, 128},                 // ▒
	{[]eighths{{0, 0, 8, 8}}, 192},                 // ▓
	{[]eighths{{0, 0, 8, 1}}, 255},                 // ▔
	{[]eighths{{7, 0, 8, 8}}, 255},                 // ▕
	{[]eighths{downleft}, 255},                     // ▖
	{[]eighths{downright}, 255},                    // ▗
	{[]eighths{upleft}, 255},                       // ▘
	{[]eighths{upleft, downleft, downright}, 255},  // ▙
	{[]eighths{upleft, downright}, 255},            // ▚
	{[]eighths{upleft, upright, downleft}, 255},    // ▛
	{[]eighths{upleft, upright, downright}, 255},   // ▜
	{[]eighths{upright}, 255},                      // ▝
	{[]eighths{upright, downleft}, 255},            // ▞
	{[]eighths{upright, downleft, downright}, 255}, // ▟
}
