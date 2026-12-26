package main

import (
	"testing"

	"github.com/Tekindar666/ke"
)

func TestTileMapStartsAsGrass(t *testing.T) {
	m := newTileMap(3, 2)
	for y := range 2 {
		for x := range 3 {
			if got := m.at(x, y); got != grass {
				t.Errorf("at(%d, %d) = %d, want grass", x, y, got)
			}
		}
	}
}

func TestTileMapSetAt(t *testing.T) {
	m := newTileMap(4, 3)
	m.set(3, 0, road)
	m.set(0, 2, wall)

	if got := m.at(3, 0); got != road {
		t.Errorf("at(3, 0) = %d, want road", got)
	}
	if got := m.at(0, 2); got != wall {
		t.Errorf("at(0, 2) = %d, want wall", got)
	}
	if got := m.at(0, 3); got != wall {
		t.Errorf("at(0, 3) outside = %d, want wall", got)
	}
	if got := m.at(2, 0); got != grass {
		t.Errorf("at(2, 0) = %d, want grass (x and y swapped?)", got)
	}
}

func TestParseMap(t *testing.T) {
	m, err := parseMap("\n.=#\n##.\n")
	if err != nil {
		t.Fatal(err)
	}
	if m.w != 3 || m.h != 2 {
		t.Fatalf("size = %dx%d, want 3x2", m.w, m.h)
	}
	want := [][]tile{{grass, road, wall}, {wall, wall, grass}}
	for y, row := range want {
		for x, tile := range row {
			if got := m.at(x, y); got != tile {
				t.Errorf("at(%d, %d) = %d, want %d", x, y, got, tile)
			}
		}
	}
}

func TestParseMapErrors(t *testing.T) {
	for _, text := range []string{"..\n.", ".x."} {
		if _, err := parseMap(text); err == nil {
			t.Errorf("parseMap(%q) gave no error", text)
		}
	}
}

func TestLevel1Parses(t *testing.T) {
	if _, err := parseMap(level1); err != nil {
		t.Fatal(err)
	}
}

func TestVisibleTiles(t *testing.T) {
	tests := []struct {
		cam            camera
		x0, y0, x1, y1 int
	}{
		{camera{x: 0, y: 0, w: 32, h: 16}, 0, 0, 1, 0},
		{camera{x: 8, y: 0, w: 32, h: 16}, 0, 0, 2, 0},
		{camera{x: -8, y: -8, w: 16, h: 16}, -1, -1, 0, 0},
	}
	for _, tt := range tests {
		x0, y0, x1, y1 := tt.cam.visibleTiles()
		if x0 != tt.x0 || y0 != tt.y0 || x1 != tt.x1 || y1 != tt.y1 {
			t.Errorf("%+v: got %d,%d..%d,%d, want %d,%d..%d,%d", tt.cam, x0, y0, x1, y1, tt.x0, tt.y0, tt.x1, tt.y1)
		}
	}
}

func TestCameraFollow(t *testing.T) {
	c := camera{w: 856, h: 536}
	c.follow(448, 3000)
	if c.x != 20 || c.y != 2732 {
		t.Errorf("camera at (%v, %v), want (20, 2732)", c.x, c.y)
	}
	if sx, sy := c.toScreen(448, 3000); sx != 428 || sy != 268 {
		t.Errorf("target on screen at (%d, %d), want the center (428, 268)", sx, sy)
	}
}

func TestSlide(t *testing.T) {
	m, err := parseMap("#..\n...\n...")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		start  ke.Rect
		dx, dy float64
		want   ke.Rect
		bx, by bool
	}{
		{"free", ke.Rect{X: 16, Y: 16, W: 8, H: 8}, 4, 4, ke.Rect{X: 20, Y: 20, W: 8, H: 8}, false, false},
		{"wall above, slides right", ke.Rect{X: 0, Y: 16, W: 8, H: 8}, 4, -2, ke.Rect{X: 4, Y: 16, W: 8, H: 8}, false, true},
		{"wall left blocks x", ke.Rect{X: 16, Y: 0, W: 8, H: 8}, -2, 0, ke.Rect{X: 16, Y: 0, W: 8, H: 8}, true, false},
		{"map edge blocks", ke.Rect{X: 40, Y: 40, W: 8, H: 8}, 1, 1, ke.Rect{X: 40, Y: 40, W: 8, H: 8}, true, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := tt.start
			bx, by := m.slide(&r, tt.dx, tt.dy)
			if r != tt.want || bx != tt.bx || by != tt.by {
				t.Errorf("got %+v blocked (%v, %v), want %+v blocked (%v, %v)", r, bx, by, tt.want, tt.bx, tt.by)
			}
		})
	}
}

func TestTileMapOutside(t *testing.T) {
	m := newTileMap(2, 2)
	for _, p := range [][2]int{{-1, 0}, {0, -1}, {2, 0}, {0, 2}} {
		if m.inBounds(p[0], p[1]) {
			t.Errorf("inBounds(%d, %d) = true, want false", p[0], p[1])
		}
		if got := m.at(p[0], p[1]); got != wall {
			t.Errorf("at(%d, %d) = %d, want wall", p[0], p[1], got)
		}
		m.set(p[0], p[1], road)
	}
}
