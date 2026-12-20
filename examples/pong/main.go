package main

import (
	"fmt"
	"log"
	"math/rand/v2"

	"github.com/Tekindar666/ke"
)

const (
	minHeight     = 480
	wallThickness = 10
	wallPadding   = 20
	maxNudge      = 150
	paddleSpeed   = 400
	// below paddleSpeed, so a paddle can always keep up with the ball vertically
	maxBallDy   = 300
	maxServeDy  = 100
	dashLength  = 12
	dashGap     = 10
	centerLineW = 2
	scoreScale  = 3
	scoreGap    = 30 // from the center line to each score
	scoreTop    = 10 // below the top wall

	// relative to the repo root, so run with: go run ./examples/pong
	// see https://github.com/Tekindar666/ke/issues/1
	assetsDir   = "examples/pong/assets/"
	musicVolume = 0.3
)

var (
	background  = ke.Color{R: 0x24, G: 0x29, B: 0x33}
	foreground  = ke.Color{R: 0xD8, G: 0xDE, B: 0xE9}
	wallColor   = ke.Color{R: 0x4C, G: 0x56, B: 0x6A}
	paddleColor = ke.Color{R: 0x88, G: 0xC0, B: 0xD0}
	ballColor   = ke.Color{R: 0xEB, G: 0xCB, B: 0x8B}
)

type Ball struct {
	ke.Rect
	dx float64
	dy float64
}

type Pong struct {
	width   float64
	height  float64
	paddle1 ke.Rect
	paddle2 ke.Rect
	topWall ke.Rect
	botWall ke.Rect
	ball    Ball
	score1  uint32
	score2  uint32

	hitSound   *ke.Sound
	wallSound  *ke.Sound
	scoreSound *ke.Sound
	music      *ke.Music
}

// set up the field once the screen size is known
func (p *Pong) Start(w, h int) error {
	p.width, p.height = float64(w), float64(h)

	const paddleW, paddleH = 10, 80
	paddleY := (p.height - paddleH) / 2
	p.paddle1 = ke.Rect{X: 20, Y: paddleY, W: paddleW, H: paddleH}
	p.paddle2 = ke.Rect{X: p.width - 20 - paddleW, Y: paddleY, W: paddleW, H: paddleH}

	p.topWall = ke.Rect{X: 0, Y: wallPadding, W: p.width, H: wallThickness}
	p.botWall = ke.Rect{X: 0, Y: p.height - wallPadding - wallThickness, W: p.width, H: wallThickness}

	const ballSize = 10
	p.ball = Ball{
		ke.Rect{X: (p.width - ballSize) / 2, Y: (p.height - ballSize) / 2, W: ballSize, H: ballSize},
		500.5,
		0.0,
	}

	var err error
	if p.hitSound, err = ke.LoadSound(assetsDir + "hit.wav"); err != nil {
		return err
	}
	if p.wallSound, err = ke.LoadSound(assetsDir + "wall.wav"); err != nil {
		return err
	}
	if p.scoreSound, err = ke.LoadSound(assetsDir + "score.wav"); err != nil {
		return err
	}
	if p.music, err = ke.LoadMusic(assetsDir + "music.ogg"); err != nil {
		return err
	}

	ke.SetMusicVolume(musicVolume)
	p.music.Play()
	return nil
}

// what happens in one tick
func (p *Pong) Update(in *ke.Input) {
	// keep ball moving
	p.ball.X += p.ball.dx * ke.Dt
	p.ball.Y += p.ball.dy * ke.Dt

	// todo: centralize this logic
	if p.ball.Overlaps(p.paddle1) && p.ball.dx < 0 {
		p.ball.dx = -p.ball.dx
		p.ball.dy = clampDy(p.ball.dy + nudge())
		p.hitSound.Play()
	}
	if p.ball.Overlaps(p.paddle2) && p.ball.dx > 0 {
		p.ball.dx = -p.ball.dx
		p.ball.dy = clampDy(p.ball.dy + nudge())
		p.hitSound.Play()
	}

	// only bounce while moving into the wall, so the sound plays once per hit
	if p.ball.Overlaps(p.topWall) && p.ball.dy < 0 {
		p.ball.dy = -p.ball.dy
		p.wallSound.Play()
	}
	if p.ball.Overlaps(p.botWall) && p.ball.dy > 0 {
		p.ball.dy = -p.ball.dy
		p.wallSound.Play()
	}

	// todo: make re-spawned ball wait a bit
	out := false
	if p.ball.X+p.ball.W < 0 {
		p.score2++
		out = true
	}
	if p.ball.X > p.width {
		p.score1++
		out = true
	}
	if out {
		p.ball.X = (p.width - p.ball.W) / 2
		p.ball.Y = (p.height - p.ball.H) / 2
		p.ball.dy = (rand.Float64()*2 - 1) * maxServeDy
		p.scoreSound.Play()
	}

	if in.IsDown(ke.KeyW) {
		p.paddle1.Y -= paddleSpeed * ke.Dt
	}
	if in.IsDown(ke.KeyS) {
		p.paddle1.Y += paddleSpeed * ke.Dt
	}
	if in.IsDown(ke.KeyUp) {
		p.paddle2.Y -= paddleSpeed * ke.Dt
	}
	if in.IsDown(ke.KeyDown) {
		p.paddle2.Y += paddleSpeed * ke.Dt
	}
}

func (p *Pong) Draw(screen *ke.Screen) {
	screen.Clear(background)
	p.drawCenterLine(screen)
	p.drawScores(screen)
	drawRect(screen, p.paddle1, paddleColor)
	drawRect(screen, p.paddle2, paddleColor)
	drawRect(screen, p.topWall, wallColor)
	drawRect(screen, p.botWall, wallColor)
	drawRect(screen, p.ball.Rect, ballColor)
}

// dashed line down the middle, between the walls; decoration only
func (p *Pong) drawCenterLine(screen *ke.Screen) {
	x := int(p.width/2) - centerLineW/2
	top := int(p.topWall.Y + p.topWall.H)
	bottom := int(p.botWall.Y)
	for y := top + dashGap; y < bottom; y += dashLength + dashGap {
		h := min(dashLength, bottom-y)
		screen.FillRect(x, y, centerLineW, h, wallColor)
	}
}

// one score on each side of the center line, the left one right-aligned
// so it grows away from the line
func (p *Pong) drawScores(screen *ke.Screen) {
	f := ke.DefaultFont()
	center := int(p.width / 2)
	y := int(p.topWall.Y+p.topWall.H) + scoreTop

	left := fmt.Sprint(p.score1)
	w, _ := f.Measure(left)
	screen.DrawText(f, left, center-scoreGap-w*scoreScale, y, scoreScale, foreground)

	screen.DrawText(f, fmt.Sprint(p.score2), center+scoreGap, y, scoreScale, foreground)
}

func nudge() float64 {
	return (rand.Float64()*2 - 1) * maxNudge
}

func clampDy(dy float64) float64 {
	return max(min(dy, maxBallDy), -maxBallDy)
}

func drawRect(screen *ke.Screen, r ke.Rect, c ke.Color) {
	screen.FillRect(int(r.X), int(r.Y), int(r.W), int(r.H), c)
}

func main() {
	if err := ke.Run("pong", minHeight, &Pong{}); err != nil {
		log.Fatal(err)
	}
}
