# pong

Pong built on `ke`. First target game: proves the basics.

```
go run ./examples/pong
```

## ke API (current)

Everything a game can use right now. Hover docs in your editor show the same info, or run `go doc github.com/Tekindar666/ke`.

### Running a game

```go
func Run(title string, height int, g Game) error
```

Opens a **fullscreen** window and runs `g` until the player quits (Cmd+Q). Blocks until then. Returns an error if SDL or the window fails to start.

`height` is the smallest logical height the game wants. ke picks the largest whole-number scale that keeps at least that height, then gives the game the logical size that fills the screen at that scale. Wider screens get a wider game ("Hor+"), and pixels stay sharp. Example: a 3420×2146 screen with `height` 480 → scale 4 → the game is 855×536.

```go
type Game interface {
    Start(w, h int) error
    Update(in *Input)
    Draw(s *Screen)
}
```

| Method | Called | Use it for |
|---|---|---|
| `Start` | once, before the first `Update` | set up anything that depends on the screen size, and load music and sounds. The size never changes while running. Returning an error stops `Run` and returns that error. |
| `Update` | exactly `TickRate` times per second | game logic: movement, collisions, score |
| `Draw` | once per frame (screen refresh rate) | painting the current state, no logic |

Implement both on a pointer receiver (`func (p *Pong) ...`) so `Update` can change the game state.

### Time

```go
const TickRate = 128          // updates per second
const Dt = 1.0 / TickRate     // seconds per update
```

Write speeds in pixels per second and multiply by `Dt` in `Update`:

```go
p.ballX += p.ballSpeedX * ke.Dt
```

### Drawing

```go
type Screen struct { /* hidden */ }

func (s *Screen) Clear(c Color)
func (s *Screen) FillRect(x, y, w, h int, c Color)
func (s *Screen) DrawLine(x1, y1, x2, y2 int, c Color)
func (s *Screen) DrawDashedLine(x1, y1, x2, y2, dash, gap int, c Color)
```

- `(0, 0)` is the top-left corner. x grows right, y grows **down**.
- `FillRect` positions the rectangle by its **top-left corner**.
- Call `Clear` first in `Draw`, or the last frame stays visible.
- Lines are 1 pixel thick and include both end points.
- `DrawDashedLine` draws `dash` pixels on, `gap` pixels off, starting with a dash. `dash` 1, `gap` 1 gives a dotted line.

```go
type Color struct { R, G, B uint8 }   // 0–255 each, always opaque

white := ke.Color{R: 255, G: 255, B: 255}
```

### Rectangles and collision

```go
type Rect struct { X, Y, W, H float64 }   // top-left corner + size

func (r Rect) Overlaps(o Rect) bool
```

- Use `Rect` for anything that takes up space: pads, ball, walls.
- `Overlaps` is true when two rects share area. Touching edges don't count.
- Fields are `float64`, so positions can move by fractions of a pixel. Convert to `int` when drawing.

Embed it to give a type a position, a size, and `Overlaps`:

```go
type ball struct {
    ke.Rect
    dx, dy float64
}

if b.Overlaps(left.Rect) { b.dx = -b.dx }
screen.FillRect(int(b.X), int(b.Y), int(b.W), int(b.H), white)
```

### Music and sounds

```go
func LoadMusic(path string) (*Music, error)   // OGG, MP3 or WAV; streamed while playing
func (m *Music) Play()                        // loops forever, replaces any playing music

func PauseMusic()
func ResumeMusic()
func StopMusic()
func SetMusicVolume(v float64)                // 0.0 silent .. 1.0 full

func LoadSound(path string) (*Sound, error)   // WAV, OGG or MP3; fully loaded
func (s *Sound) Play()                        // fire and forget, can overlap
func (s *Sound) SetVolume(v float64)          // 0.0 .. 1.0
```

- Load in `Start`, not in `main`: `Run` opens audio first. Loading earlier returns an error.
- Call `Play` once, when the thing happens. Audio keeps playing on its own; don't call it every tick.
- Only one music plays at a time, so the music controls are package functions.
- Needs SDL2_mixer installed (`brew install sdl2_mixer`).

### Input

```go
type Input struct { /* hidden */ }

func (in *Input) IsDown(k Key) bool   // held down right now
```

```go
type Key int

// available keys: ke.KeyH, ke.KeyJ, ke.KeyK, ke.KeyL, ke.KeyS, ke.KeyW, ke.KeyUp, ke.KeyDown
```

Keys are physical positions (scancodes), not letters, so they work the same on any keyboard layout.

## Not in ke yet

Things Pong will probably need that `ke` doesn't have. Per the guiding rule, add them to `ke` when Pong actually needs them.

- **"Just pressed" input.** Only "held down" exists. Useful for things like "press Space to serve".
- **Text.** No way to draw the score as numbers yet.
- **Quitting from code.** The game ends only when the window is closed.
