package ke

import (
	"image"
	"image/color"
	"reflect"
	"testing"
)

func TestDashSegments(t *testing.T) {
	tests := []struct {
		name           string
		x1, y1, x2, y2 int
		dash, gap      int
		want           [][4]int
	}{
		{"horizontal", 0, 0, 9, 0, 3, 2, [][4]int{{0, 0, 2, 0}, {5, 0, 7, 0}}},
		{"last dash cut at end", 0, 0, 6, 0, 3, 2, [][4]int{{0, 0, 2, 0}, {5, 0, 6, 0}}},
		{"dotted", 0, 0, 4, 0, 1, 1, [][4]int{{0, 0, 0, 0}, {2, 0, 2, 0}, {4, 0, 4, 0}}},
		{"vertical up", 0, 4, 0, 0, 2, 1, [][4]int{{0, 4, 0, 3}, {0, 1, 0, 0}}},
		{"diagonal", 0, 0, 4, 4, 2, 1, [][4]int{{0, 0, 1, 1}, {3, 3, 4, 4}}},
		{"no gap is solid dashes", 0, 0, 3, 0, 2, 0, [][4]int{{0, 0, 1, 0}, {2, 0, 3, 0}}},
		{"single point", 5, 5, 5, 5, 3, 2, [][4]int{{5, 5, 5, 5}}},
		{"bad dash and gap clamp", 0, 0, 2, 0, 0, -1, [][4]int{{0, 0, 0, 0}, {1, 0, 1, 0}, {2, 0, 2, 0}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := dashSegments(tt.x1, tt.y1, tt.x2, tt.y2, tt.dash, tt.gap)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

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
