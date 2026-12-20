package ke

import (
	_ "embed"
	"fmt"
	"image"
	"os"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type Font struct {
	face font.Face
}

func LoadFont(path string, size float64) (*Font, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	// todo: check file postfix

	return newFont(data, size)
}

//go:embed fonts/fusion-pixel-12px-proportional-zh_hans.ttf
var defaultFontData []byte

var defaultFont = sync.OnceValue(func() *Font {
	f, err := newFont(defaultFontData, 12)
	if err != nil {
		panic(fmt.Errorf("ke: parse default font: %w", err))
	}
	return f
})

// DefaultFont returns ke's built-in font: Fusion Pixel, 12 px,
// Simplified Chinese and Latin. It is parsed on first use and shared after that.
func DefaultFont() *Font {
	return defaultFont()
}

func newFont(data []byte, size float64) (*Font, error) {
	loadedFont, err := opentype.Parse(data)
	if err != nil {
		return nil, err
	}

	face, err := opentype.NewFace(loadedFont, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil, err
	}

	return &Font{face: face}, nil
}

// Measure returns the size text takes up when drawn with f at scale 1:
// its width, and the font's line height. Multiply both by the scale
// passed to [Screen.DrawText] to get the size on screen.
func (f *Font) Measure(text string) (w, h int) {
	return font.MeasureString(f.face, text).Ceil(), f.face.Metrics().Height.Ceil()
}

func (f *Font) rasterize(text string) *image.Alpha {
	width := font.MeasureString(f.face, text)
	m := f.face.Metrics()
	img := image.NewAlpha(image.Rect(0, 0, width.Ceil(), m.Height.Ceil())) // fill in font size?

	d := font.Drawer{
		Dst:  img,
		Src:  image.Opaque,
		Face: f.face,
		Dot:  fixed.P(0, m.Ascent.Ceil()),
	}

	d.DrawString(text)
	return img
}
