package main

import (
	"log"

	"github.com/Tekindar666/ke"
)

const (
	minHeight    = 480
	topHalfWidth = 50

	rvWidth  = 16
	rvHeight = 32

	// level1's road starts centered on this tile column.
	startTileX           = 28
	startTilesFromBottom = 4
)

var (
	skyColor  = ke.Color{R: 0x2E, G: 0x34, B: 0x40}
	roadColor = ke.Color{R: 0xD8, G: 0xDE, B: 0xE9}
)

type game struct {
	height int
	width  int

	world  *tileMap
	cam    camera
	player rv
}

func (g *game) drawRoad(screen *ke.Screen) {
	horizon := g.height / 3
	center := g.width / 2
	bottomHalfWidth := g.width / 3
	bottom := g.height - 1

	screen.DrawLine(center-topHalfWidth, horizon, center-bottomHalfWidth, bottom, roadColor)
	screen.DrawDashedLine(center, horizon, center, bottom, 8, 6, roadColor)
	screen.DrawLine(center+topHalfWidth, horizon, center+bottomHalfWidth, bottom, roadColor)
}

func (g *game) Draw(screen *ke.Screen) {
	screen.Clear(skyColor)
	g.world.draw(screen, g.cam)
	g.player.draw(screen, g.cam)
}

func (g *game) Start(w int, h int) error {
	g.width = w
	g.height = h

	world, err := parseMap(level1)
	if err != nil {
		return err
	}
	g.world = world

	g.player = rv{
		Rect: ke.Rect{
			X: startTileX*tileSize + (tileSize-rvWidth)/2,
			Y: float64((world.h - startTilesFromBottom) * tileSize),
			W: rvWidth,
			H: rvHeight,
		},
		speed:    100,
		acc:      160,
		brake:    400,
		drag:     60,
		maxSpeed: 220,
		minSteer: 30,
		maxSteer: 140,
	}

	g.cam = camera{w: w, h: h}
	g.cam.follow(g.player.X+g.player.W/2, g.player.Y+g.player.H/2)
	return nil
}

func (g *game) Update(in *ke.Input) {
	throttle := 0.0
	if in.IsDown(ke.KeyK) || in.IsDown(ke.KeyUp) {
		throttle = 1
	}
	braking := in.IsDown(ke.KeyJ) || in.IsDown(ke.KeyDown)

	left := in.IsDown(ke.KeyH) || in.IsDown(ke.KeyLeft)
	right := in.IsDown(ke.KeyL) || in.IsDown(ke.KeyRight)

	steer := 0.0
	switch {
	case left && !right:
		steer = -1
	case right && !left:
		steer = 1
	}

	g.player.drive(throttle, braking, steer, g.world)
	g.cam.follow(g.player.X+g.player.W/2, g.player.Y+g.player.H/2)
}

func main() {
	if err := ke.Run("RV", minHeight, &game{}); err != nil {
		log.Fatal(err)
	}
}
