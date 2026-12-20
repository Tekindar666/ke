package ke

import (
	"image"
	"image/color"
	"testing"
)

func TestAlphaToPixels(t *testing.T) {
	img := image.NewAlpha(image.Rect(0, 0, 3, 2))
	img.SetAlpha(0, 0, color.Alpha{A: 0})
	img.SetAlpha(1, 0, color.Alpha{A: 255})
	img.SetAlpha(2, 0, color.Alpha{A: 128})
	img.SetAlpha(0, 1, color.Alpha{A: 255})

	got := alphaToPixels(img)
	want := []uint32{
		0xFFFFFF00, 0xFFFFFFFF, 0xFFFFFF80,
		0xFFFFFFFF, 0xFFFFFF00, 0xFFFFFF00,
	}

	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("pixel %d = %#08x, want %#08x", i, got[i], want[i])
		}
	}
}
