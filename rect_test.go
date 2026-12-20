package ke

import "testing"

func TestRectOverlaps(t *testing.T) {
	a := Rect{X: 0, Y: 0, W: 10, H: 10}

	tests := []struct {
		name string
		b    Rect
		want bool
	}{
		{"same", Rect{0, 0, 10, 10}, true},
		{"partial", Rect{5, 5, 10, 10}, true},
		{"inside", Rect{2, 2, 2, 2}, true},
		{"contains", Rect{-5, -5, 20, 20}, true},
		{"left", Rect{-20, 0, 10, 10}, false},
		{"right", Rect{20, 0, 10, 10}, false},
		{"above", Rect{0, -20, 10, 10}, false},
		{"below", Rect{0, 20, 10, 10}, false},
		{"touching edge", Rect{10, 0, 10, 10}, false},
		{"diagonal apart", Rect{11, 11, 5, 5}, false},
	}

	for _, tt := range tests {
		if got := a.Overlaps(tt.b); got != tt.want {
			t.Errorf("%s: a.Overlaps(%v) = %v, want %v", tt.name, tt.b, got, tt.want)
		}
		if got := tt.b.Overlaps(a); got != tt.want {
			t.Errorf("%s: %v.Overlaps(a) = %v, want %v", tt.name, tt.b, got, tt.want)
		}
	}
}
