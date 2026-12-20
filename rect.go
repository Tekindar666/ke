package ke

// Rect is an axis-aligned rectangle: a box that is never rotated.
//
// (X, Y) is the top-left corner, W is the width and H is the height,
// in the same pixel coordinates as [Screen].
type Rect struct {
	X, Y, W, H float64
}

// Overlaps reports whether r and o share any area.
//
// Rectangles that only touch along an edge do not overlap.
func (r Rect) Overlaps(o Rect) bool {
	return r.X < o.X+o.W &&
		r.X+r.W > o.X &&
		r.Y < o.Y+o.H &&
		r.Y+r.H > o.Y
}
