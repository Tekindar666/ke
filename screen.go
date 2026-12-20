package ke

import (
	"image"

	"github.com/veandco/go-sdl2/sdl"
)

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

// DrawText draws text in font f with its top-left corner at (x, y).
//
// scale enlarges the text by a whole number (1 = the font's own size,
// 2 = twice as big) so pixel fonts stay sharp. Values below 1 count as 1.
// Empty text draws nothing.
func (s *Screen) DrawText(f *Font, text string, x, y, scale int, c Color) {
	if text == "" {
		return
	}
	scale = max(scale, 1)

	img := f.rasterize(text)
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if w == 0 || h == 0 {
		return
	}

	texture, err := s.renderer.CreateTexture(sdl.PIXELFORMAT_RGBA8888,
		sdl.TEXTUREACCESS_STATIC, int32(w), int32(h))
	if err != nil {
		return
	}
	defer texture.Destroy()

	texture.UpdateRGBA(nil, alphaToPixels(img), w)
	texture.SetBlendMode(sdl.BLENDMODE_BLEND)
	texture.SetColorMod(c.R, c.G, c.B)

	s.renderer.Copy(texture, nil, &sdl.Rect{
		X: int32(x),
		Y: int32(y),
		W: int32(w * scale),
		H: int32(h * scale),
	})
}

// alphaToPixels turns an opacity mask into white RGBA8888 pixels
// (0xRRGGBBAA) that keep the mask's alpha, ready for Texture.UpdateRGBA.
func alphaToPixels(img *image.Alpha) []uint32 {
	b := img.Bounds()
	pixels := make([]uint32, 0, b.Dx()*b.Dy())
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			pixels = append(pixels, 0xFFFFFF00|uint32(img.AlphaAt(x, y).A))
		}
	}
	return pixels
}
