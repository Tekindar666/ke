package ke

import "github.com/veandco/go-sdl2/sdl"

// Key is a physical key on the keyboard.
//
// Keys are matched by position, not by letter, so [KeyH] is the key
// where H sits on a US QWERTY keyboard, whatever the user's layout.
type Key int

// Values match SDL scancodes, so Input can index SDL's keyboard state directly.
const (
	KeyH Key = Key(sdl.SCANCODE_H)
	KeyJ Key = Key(sdl.SCANCODE_J)
	KeyK Key = Key(sdl.SCANCODE_K)
	KeyL Key = Key(sdl.SCANCODE_L)
)

// Input is the keyboard state for the current tick.
type Input struct {
	keys []uint8
}

// IsDown reports whether k is held down right now.
func (in *Input) IsDown(k Key) bool {
	return int(k) < len(in.keys) && in.keys[k] == 1
}
