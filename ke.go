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
	// Start is called once, before the first Update, with the game's
	// logical screen size in pixels. The size never changes while running,
	// so this is the place to set up anything that depends on it, and to
	// load music and sounds. If Start returns an error, [Run] stops and
	// returns it.
	Start(w, h int) error

	// Update advances the game by one tick (exactly [Dt] seconds).
	// It is called [TickRate] times per second.
	Update(in *Input)

	// Draw paints the current state of the game onto s.
	// It is called once per frame, after any updates for that frame.
	Draw(s *Screen)
}

// Run opens a fullscreen window and runs g until the player quits
// (Cmd+Q on macOS).
//
// height is the smallest logical height the game wants, in pixels.
// ke scales the game up by the largest whole number that keeps at least
// that height, then gives the game whatever logical size fills the screen
// at that scale. Wider screens get a wider game, and pixels stay sharp.
// The final size is passed to [Game.Start].
//
// Run blocks until the game ends, and returns an error if the window
// could not be created.
func Run(title string, height int, g Game) error {
	if err := sdl.Init(sdl.INIT_VIDEO | sdl.INIT_AUDIO); err != nil {
		return err
	}
	defer sdl.Quit()

	if err := openAudio(); err != nil {
		return err
	}
	defer closeAudio()

	sdl.SetHint(sdl.HINT_RENDER_SCALE_QUALITY, "nearest")

	mode, err := sdl.GetDesktopDisplayMode(0)
	if err != nil {
		return err
	}

	window, err := sdl.CreateWindow(title,
		sdl.WINDOWPOS_UNDEFINED, sdl.WINDOWPOS_UNDEFINED,
		mode.W, mode.H,
		sdl.WINDOW_SHOWN|sdl.WINDOW_FULLSCREEN_DESKTOP|sdl.WINDOW_ALLOW_HIGHDPI)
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

	outW, outH, err := renderer.GetOutputSize()
	if err != nil {
		return err
	}
	w, h := logicalSize(int(outW), int(outH), height)
	if err := renderer.SetLogicalSize(int32(w), int32(h)); err != nil {
		return err
	}
	if err := renderer.SetIntegerScale(true); err != nil {
		return err
	}
	sdl.ShowCursor(sdl.DISABLE)

	screen := &Screen{renderer: renderer}
	input := &Input{}

	if err := g.Start(w, h); err != nil {
		return err
	}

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

// logicalSize picks the game size for a screen of outW x outH real pixels:
// the largest whole-number scale that keeps at least minHeight logical pixels,
// and the logical size that fills the screen at that scale.
func logicalSize(outW, outH, minHeight int) (w, h int) {
	if minHeight < 1 {
		return outW, outH
	}
	scale := max(outH/minHeight, 1)
	return outW / scale, outH / scale
}
