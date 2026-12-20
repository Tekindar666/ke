package ke

import (
	"image"
	"strings"
	"testing"
)

func TestDefaultFontIsShared(t *testing.T) {
	a := DefaultFont()
	b := DefaultFont()
	if a == nil {
		t.Fatal("DefaultFont() returned nil")
	}
	if a != b {
		t.Errorf("DefaultFont() returned different fonts: %p and %p", a, b)
	}
}

func TestLoadFont(t *testing.T) {
	if _, err := LoadFont("fonts/fusion-pixel-12px-proportional-zh_hans.ttf", 12); err != nil {
		t.Errorf("valid font: unexpected error: %v", err)
	}
	if _, err := LoadFont("fonts/missing.ttf", 12); err == nil {
		t.Error("missing file: expected an error, got nil")
	}
	if _, err := LoadFont("fonts/OFL.txt", 12); err == nil {
		t.Error("not a font: expected an error, got nil")
	}
}

func TestRasterize(t *testing.T) {
	f := DefaultFont()
	lineHeight := f.face.Metrics().Height.Ceil()

	tests := []struct {
		name    string
		text    string
		wantInk bool
	}{
		{"empty", "", false},
		{"space", " ", false},
		{"latin", "Hi", true},
		{"digits", "0123456789", true},
		{"chinese", "分数", true},
		{"mixed", "Hi 分数 3", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img := f.rasterize(tt.text)
			b := img.Bounds()

			if b.Dy() != lineHeight {
				t.Errorf("height = %d, want %d", b.Dy(), lineHeight)
			}
			if tt.text == "" && b.Dx() != 0 {
				t.Errorf("width = %d, want 0 for empty text", b.Dx())
			}
			if tt.text != "" && b.Dx() == 0 {
				t.Errorf("width = 0, want > 0")
			}

			ink, blurry := countPixels(img)
			if (ink > 0) != tt.wantInk {
				t.Errorf("ink pixels = %d, wantInk %v", ink, tt.wantInk)
			}
			if blurry > 0 {
				t.Errorf("%d partially transparent pixels, want 0 (pixel font should be sharp)", blurry)
			}

			t.Logf("%dx%d\n%s", b.Dx(), b.Dy(), asciiArt(img))
		})
	}
}

func TestRasterizeChineseIsWider(t *testing.T) {
	f := DefaultFont()
	latin := f.rasterize("ab").Bounds().Dx()
	chinese := f.rasterize("分数").Bounds().Dx()
	if chinese <= latin {
		t.Errorf("width of 分数 = %d, ab = %d; want Chinese wider", chinese, latin)
	}
}

// countPixels returns how many pixels have any ink, and how many are
// neither fully empty nor fully solid.
func countPixels(img *image.Alpha) (ink, partial int) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			a := img.AlphaAt(x, y).A
			if a > 0 {
				ink++
			}
			if a > 0 && a < 255 {
				partial++
			}
		}
	}
	return ink, partial
}

// asciiArt draws img as text, '#' for ink and '.' for empty. Handy with go test -v.
func asciiArt(img *image.Alpha) string {
	var sb strings.Builder
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.AlphaAt(x, y).A > 0 {
				sb.WriteByte('#')
			} else {
				sb.WriteByte('.')
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func TestMeasureMatchesRasterize(t *testing.T) {
	f := DefaultFont()
	for _, text := range []string{"", "0", "12", "Hi 分数 3"} {
		w, h := f.Measure(text)
		b := f.rasterize(text).Bounds()
		if w != b.Dx() || h != b.Dy() {
			t.Errorf("Measure(%q) = %dx%d, rasterize size = %dx%d", text, w, h, b.Dx(), b.Dy())
		}
	}
}
