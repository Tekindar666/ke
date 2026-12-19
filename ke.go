// Package ke is a small 2D game framework.
//
// A game implements the [Game] interface and hands it to [Run].
// ke owns the window and the game loop, and calls the game's
// Update and Draw methods at the right times.
package ke

import (
	"runtime"
	"time"

	"github.com/veandco/go-sdl2/sdl"
)

// TickRate is how many times per second [Game.Update] is called,
// no matter how fast the screen refreshes.
const TickRate = 128

// Dt is the length of one tick in seconds (1 / [TickRate]).
//
// Use it to turn per-second values into per-tick values:
//
//	x += speedPerSecond * ke.Dt
const Dt = 1.0 / TickRate

// maxElapsed caps how much time one frame can add to the accumulator,
// so a long freeze doesn't trigger hundreds of catch-up updates.
const maxElapsed = 0.25

func init() {
	// SDL must run on the main OS thread on macOS.
	runtime.LockOSThread()
}

// Game is what a game implements to run on ke.
type Game interface {
	// Update advances the game by one tick (exactly [Dt] seconds).
	// It is called [TickRate] times per second.
	Update(in *Input)

	// Draw paints the current state of the game onto s.
	// It is called once per frame, after any updates for that frame.
	Draw(s *Screen)
}

// Run opens a window and runs g until the window is closed.
//
// It blocks until the game ends, and returns an error if the window
// could not be created.
func Run(title string, width, height int, g Game) error {
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		return err
	}
	defer sdl.Quit()

	window, err := sdl.CreateWindow(title,
		sdl.WINDOWPOS_CENTERED, sdl.WINDOWPOS_CENTERED,
		int32(width), int32(height),
		sdl.WINDOW_SHOWN)
	if err != nil {
		return err
	}
	defer window.Destroy()

	renderer, err := sdl.CreateRenderer(window, -1,
		sdl.RENDERER_ACCELERATED|sdl.RENDERER_PRESENTVSYNC)
	if err != nil {
		return err
	}
	defer renderer.Destroy()

	screen := &Screen{renderer: renderer}
	input := &Input{}

	lastTime := time.Now()
	accumulator := 0.0

	for {
		now := time.Now()
		elapsed := now.Sub(lastTime).Seconds()
		lastTime = now
		accumulator += min(elapsed, maxElapsed)

		for event := sdl.PollEvent(); event != nil; event = sdl.PollEvent() {
			switch event.(type) {
			case *sdl.QuitEvent:
				return nil
			}
		}

		input.keys = sdl.GetKeyboardState()
		for accumulator >= Dt {
			g.Update(input)
			accumulator -= Dt
		}

		g.Draw(screen)
		renderer.Present()
	}
}
