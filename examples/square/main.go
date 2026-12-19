// Square is a demo: a square you move with h, j, k, l.
package main

import (
	"log"

	"github.com/Tekindar666/ke"
)

const (
	screenWidth  = 640
	screenHeight = 480
	size         = 40
	speed        = 400
)

var (
	background = ke.Color{R: 25, G: 25, B: 25}
	yellow     = ke.Color{R: 240, G: 200, B: 60}
)

// Square is the game state: the position of the square's top-left corner.
type Square struct {
	x, y float64
}

func (s *Square) Update(in *ke.Input) {
	if in.IsDown(ke.KeyH) {
		s.x -= speed * ke.Dt
	}
	if in.IsDown(ke.KeyJ) {
		s.y += speed * ke.Dt
	}
	if in.IsDown(ke.KeyK) {
		s.y -= speed * ke.Dt
	}
	if in.IsDown(ke.KeyL) {
		s.x += speed * ke.Dt
	}
}

func (s *Square) Draw(screen *ke.Screen) {
	screen.Clear(background)
	screen.FillRect(int(s.x), int(s.y), size, size, yellow)
}

func main() {
	game := &Square{
		x: (screenWidth - size) / 2,
		y: (screenHeight - size) / 2,
	}
	if err := ke.Run("square", screenWidth, screenHeight, game); err != nil {
		log.Fatal(err)
	}
}
