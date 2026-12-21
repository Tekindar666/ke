package ke

import "github.com/veandco/go-sdl2/sdl"

// Key is a physical key on the keyboard.
//
// Keys are matched by position, not by letter, so [KeyH] is the key
// where H sits on a US QWERTY keyboard, whatever the user's layout.
type Key int

// Values match SDL scancodes, so Input can index SDL's keyboard state directly.
const (
	KeyA Key = Key(sdl.SCANCODE_A)
	KeyB Key = Key(sdl.SCANCODE_B)
	KeyC Key = Key(sdl.SCANCODE_C)
	KeyD Key = Key(sdl.SCANCODE_D)
	KeyE Key = Key(sdl.SCANCODE_E)
	KeyF Key = Key(sdl.SCANCODE_F)
	KeyG Key = Key(sdl.SCANCODE_G)
	KeyH Key = Key(sdl.SCANCODE_H)
	KeyI Key = Key(sdl.SCANCODE_I)
	KeyJ Key = Key(sdl.SCANCODE_J)
	KeyK Key = Key(sdl.SCANCODE_K)
	KeyL Key = Key(sdl.SCANCODE_L)
	KeyM Key = Key(sdl.SCANCODE_M)
	KeyN Key = Key(sdl.SCANCODE_N)
	KeyO Key = Key(sdl.SCANCODE_O)
	KeyP Key = Key(sdl.SCANCODE_P)
	KeyQ Key = Key(sdl.SCANCODE_Q)
	KeyR Key = Key(sdl.SCANCODE_R)
	KeyS Key = Key(sdl.SCANCODE_S)
	KeyT Key = Key(sdl.SCANCODE_T)
	KeyU Key = Key(sdl.SCANCODE_U)
	KeyV Key = Key(sdl.SCANCODE_V)
	KeyW Key = Key(sdl.SCANCODE_W)
	KeyX Key = Key(sdl.SCANCODE_X)
	KeyY Key = Key(sdl.SCANCODE_Y)
	KeyZ Key = Key(sdl.SCANCODE_Z)

	Key0 Key = Key(sdl.SCANCODE_0)
	Key1 Key = Key(sdl.SCANCODE_1)
	Key2 Key = Key(sdl.SCANCODE_2)
	Key3 Key = Key(sdl.SCANCODE_3)
	Key4 Key = Key(sdl.SCANCODE_4)
	Key5 Key = Key(sdl.SCANCODE_5)
	Key6 Key = Key(sdl.SCANCODE_6)
	Key7 Key = Key(sdl.SCANCODE_7)
	Key8 Key = Key(sdl.SCANCODE_8)
	Key9 Key = Key(sdl.SCANCODE_9)

	KeyF1  Key = Key(sdl.SCANCODE_F1)
	KeyF2  Key = Key(sdl.SCANCODE_F2)
	KeyF3  Key = Key(sdl.SCANCODE_F3)
	KeyF4  Key = Key(sdl.SCANCODE_F4)
	KeyF5  Key = Key(sdl.SCANCODE_F5)
	KeyF6  Key = Key(sdl.SCANCODE_F6)
	KeyF7  Key = Key(sdl.SCANCODE_F7)
	KeyF8  Key = Key(sdl.SCANCODE_F8)
	KeyF9  Key = Key(sdl.SCANCODE_F9)
	KeyF10 Key = Key(sdl.SCANCODE_F10)
	KeyF11 Key = Key(sdl.SCANCODE_F11)
	KeyF12 Key = Key(sdl.SCANCODE_F12)

	KeyUp    Key = Key(sdl.SCANCODE_UP)
	KeyDown  Key = Key(sdl.SCANCODE_DOWN)
	KeyLeft  Key = Key(sdl.SCANCODE_LEFT)
	KeyRight Key = Key(sdl.SCANCODE_RIGHT)

	KeySpace     Key = Key(sdl.SCANCODE_SPACE)
	KeyEnter     Key = Key(sdl.SCANCODE_RETURN)
	KeyEscape    Key = Key(sdl.SCANCODE_ESCAPE)
	KeyTab       Key = Key(sdl.SCANCODE_TAB)
	KeyBackspace Key = Key(sdl.SCANCODE_BACKSPACE)
	KeyDelete    Key = Key(sdl.SCANCODE_DELETE)
	KeyInsert    Key = Key(sdl.SCANCODE_INSERT)
	KeyHome      Key = Key(sdl.SCANCODE_HOME)
	KeyEnd       Key = Key(sdl.SCANCODE_END)
	KeyPageUp    Key = Key(sdl.SCANCODE_PAGEUP)
	KeyPageDown  Key = Key(sdl.SCANCODE_PAGEDOWN)

	KeyMinus        Key = Key(sdl.SCANCODE_MINUS)
	KeyEquals       Key = Key(sdl.SCANCODE_EQUALS)
	KeyLeftBracket  Key = Key(sdl.SCANCODE_LEFTBRACKET)
	KeyRightBracket Key = Key(sdl.SCANCODE_RIGHTBRACKET)
	KeyBackslash    Key = Key(sdl.SCANCODE_BACKSLASH)
	KeySemicolon    Key = Key(sdl.SCANCODE_SEMICOLON)
	KeyApostrophe   Key = Key(sdl.SCANCODE_APOSTROPHE)
	KeyGrave        Key = Key(sdl.SCANCODE_GRAVE)
	KeyComma        Key = Key(sdl.SCANCODE_COMMA)
	KeyPeriod       Key = Key(sdl.SCANCODE_PERIOD)
	KeySlash        Key = Key(sdl.SCANCODE_SLASH)

	KeyLeftShift  Key = Key(sdl.SCANCODE_LSHIFT)
	KeyRightShift Key = Key(sdl.SCANCODE_RSHIFT)
	KeyLeftCtrl   Key = Key(sdl.SCANCODE_LCTRL)
	KeyRightCtrl  Key = Key(sdl.SCANCODE_RCTRL)
	KeyLeftAlt    Key = Key(sdl.SCANCODE_LALT)
	KeyRightAlt   Key = Key(sdl.SCANCODE_RALT)
	KeyLeftSuper  Key = Key(sdl.SCANCODE_LGUI)
	KeyRightSuper Key = Key(sdl.SCANCODE_RGUI)
)

// Input is the keyboard state for the current tick.
type Input struct {
	keys []uint8
}

// IsDown reports whether k is held down right now.
func (in *Input) IsDown(k Key) bool {
	return int(k) < len(in.keys) && in.keys[k] == 1
}
