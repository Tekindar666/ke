package ke

import "github.com/veandco/go-sdl2/sdl"

// Color is an opaque RGB color. Each channel goes from 0 to 255.
type Color struct {
	R, G, B uint8
}

// Screen is what a game draws onto in [Game.Draw].
//
// Coordinates are in pixels. (0, 0) is the top-left corner,
// x grows to the right and y grows downward.
type Screen struct {
	renderer *sdl.Renderer
}

// Clear fills the whole screen with c.
// Call it at the start of Draw to erase the previous frame.
func (s *Screen) Clear(c Color) {
	s.renderer.SetDrawColor(c.R, c.G, c.B, 255)
	s.renderer.Clear()
}

// FillRect draws a solid rectangle with its top-left corner at (x, y),
// w pixels wide and h pixels tall.
func (s *Screen) FillRect(x, y, w, h int, c Color) {
	s.renderer.SetDrawColor(c.R, c.G, c.B, 255)
	s.renderer.FillRect(&sdl.Rect{X: int32(x), Y: int32(y), W: int32(w), H: int32(h)})
}
