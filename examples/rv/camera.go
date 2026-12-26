package main

import "math"

type camera struct {
	x, y float64 // world position of the screen's top-left corner
	w, h int     // screen size in pixels
}

func (c *camera) follow(targetX, targetY float64) {
	c.x = targetX - float64(c.w)/2
	c.y = targetY - float64(c.h)/2
}

func (c camera) toScreen(worldX, worldY float64) (int, int) {
	return int(math.Floor(worldX - c.x)), int(math.Floor(worldY - c.y))
}

// Inclusive, and not clamped to the map.
func (c camera) visibleTiles() (x0, y0, x1, y1 int) {
	x0 = int(math.Floor(c.x / tileSize))
	y0 = int(math.Floor(c.y / tileSize))
	x1 = int(math.Floor((c.x + float64(c.w) - 1) / tileSize))
	y1 = int(math.Floor((c.y + float64(c.h) - 1) / tileSize))
	return x0, y0, x1, y1
}
