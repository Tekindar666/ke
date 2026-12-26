package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/Tekindar666/ke"
)

const tileSize = 16

type tile uint8

const (
	grass tile = iota
	road
	wall
)

func (t tile) color() ke.Color {
	switch t {
	case road:
		return ke.Color{R: 0x4C, G: 0x56, B: 0x6A}
	case wall:
		return ke.Color{R: 0x88, G: 0x6E, B: 0x5A}
	default:
		return ke.Color{R: 0x5E, G: 0x8C, B: 0x4A}
	}
}

type tileMap struct {
	w, h  int
	tiles []tile // row by row: index = y*w + x
}

func newTileMap(w, h int) *tileMap {
	return &tileMap{
		w:     w,
		h:     h,
		tiles: make([]tile, w*h),
	}
}

var tileChars = map[rune]tile{
	'.': grass,
	'=': road,
	'#': wall,
}

func parseMap(text string) (*tileMap, error) {
	rows := strings.Split(strings.TrimSpace(text), "\n")
	w := len(rows[0])
	m := newTileMap(w, len(rows))

	for y, row := range rows {
		if len(row) != w {
			return nil, fmt.Errorf("row %d is %d tiles wide, want %d", y, len(row), w)
		}
		for x, c := range row {
			t, ok := tileChars[c]
			if !ok {
				return nil, fmt.Errorf("row %d, column %d: unknown tile %q", y, x, c)
			}
			m.set(x, y, t)
		}
	}
	return m, nil
}

func (m *tileMap) inBounds(x, y int) bool {
	return x >= 0 && x < m.w && y >= 0 && y < m.h
}

// Outside the map counts as wall.
func (m *tileMap) at(x, y int) tile {
	if !m.inBounds(x, y) {
		return wall
	}
	return m.tiles[y*m.w+x]
}

func (m *tileMap) set(x, y int, t tile) {
	if !m.inBounds(x, y) {
		return
	}
	m.tiles[y*m.w+x] = t
}

func (m *tileMap) overlapsWall(r ke.Rect) bool {
	x0 := int(math.Floor(r.X / tileSize))
	y0 := int(math.Floor(r.Y / tileSize))
	x1 := int(math.Ceil((r.X+r.W)/tileSize)) - 1
	y1 := int(math.Ceil((r.Y+r.H)/tileSize)) - 1

	for ty := y0; ty <= y1; ty++ {
		for tx := x0; tx <= x1; tx++ {
			if m.at(tx, ty) == wall {
				return true
			}
		}
	}
	return false
}

func (m *tileMap) slide(r *ke.Rect, dx, dy float64) (blockedX, blockedY bool) {
	next := *r
	next.X += dx
	if m.overlapsWall(next) {
		blockedX = true
	} else {
		*r = next
	}

	next = *r
	next.Y += dy
	if m.overlapsWall(next) {
		blockedY = true
	} else {
		*r = next
	}
	return blockedX, blockedY
}

func (m *tileMap) draw(s *ke.Screen, cam camera) {
	x0, y0, x1, y1 := cam.visibleTiles()
	x0, y0 = max(x0, 0), max(y0, 0)
	x1, y1 = min(x1, m.w-1), min(y1, m.h-1)

	for ty := y0; ty <= y1; ty++ {
		for tx := x0; tx <= x1; tx++ {
			sx, sy := cam.toScreen(float64(tx*tileSize), float64(ty*tileSize))
			s.FillRect(sx, sy, tileSize, tileSize, m.at(tx, ty).color())
		}
	}
}
