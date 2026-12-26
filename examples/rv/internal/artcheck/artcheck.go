// Package artcheck reads the RV game's exported Aseprite sheets and checks
// them against the art rules: NA16 colors only, no partial transparency, and
// the expected frame size per sheet.
package artcheck

import (
	"bufio"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// FrameSizes is the expected frame size of every sheet, by file name.
// A sheet missing here, or listed here but not exported, is a problem.
var FrameSizes = map[string]image.Point{
	"tiles":  {16, 16},
	"rv":     {32, 40},
	"zombie": {16, 16},
}

type Frame struct {
	X, Y, W, H int
	Duration   int // milliseconds
	Trimmed    bool
	Rotated    bool
}

type Tag struct {
	Name      string
	From, To  int // 0-based frame indexes, both included
	Direction string
}

type Sheet struct {
	Name   string // file name without extension, e.g. "rv"
	Image  string // PNG file name, relative to the sheet's folder
	W, H   int
	Frames []Frame
	Tags   []Tag
}

type Problem struct {
	Sheet string
	Msg   string
}

func (p Problem) String() string {
	return p.Sheet + ": " + p.Msg
}

type rect struct {
	X, Y, W, H int
}

type jsonSheet struct {
	Frames []struct {
		Frame    rect `json:"frame"`
		Rotated  bool `json:"rotated"`
		Trimmed  bool `json:"trimmed"`
		Duration int  `json:"duration"`
	} `json:"frames"`
	Meta struct {
		Image string `json:"image"`
		Size  struct {
			W, H int
		} `json:"size"`
		FrameTags []Tag `json:"frameTags"`
	} `json:"meta"`
}

// LoadSheet reads one Aseprite JSON export in array format.
func LoadSheet(path string) (Sheet, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Sheet{}, err
	}
	var js jsonSheet
	if err := json.Unmarshal(data, &js); err != nil {
		return Sheet{}, fmt.Errorf("%s: %w (export with --format json-array)", path, err)
	}
	s := Sheet{
		Name:  strings.TrimSuffix(filepath.Base(path), ".json"),
		Image: js.Meta.Image,
		W:     js.Meta.Size.W,
		H:     js.Meta.Size.H,
		Tags:  js.Meta.FrameTags,
	}
	for _, f := range js.Frames {
		s.Frames = append(s.Frames, Frame{
			X: f.Frame.X, Y: f.Frame.Y, W: f.Frame.W, H: f.Frame.H,
			Duration: f.Duration, Trimmed: f.Trimmed, Rotated: f.Rotated,
		})
	}
	return s, nil
}

// LoadSheets reads every *.json sheet in dir, sorted by name.
func LoadSheets(dir string) ([]Sheet, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	slices.Sort(paths)
	var sheets []Sheet
	for _, p := range paths {
		s, err := LoadSheet(p)
		if err != nil {
			return nil, err
		}
		sheets = append(sheets, s)
	}
	return sheets, nil
}

// LoadPalette reads a .hex palette: one RRGGBB color per line.
func LoadPalette(path string) (map[color.NRGBA]bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	pal := map[color.NRGBA]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		v, err := strconv.ParseUint(line, 16, 32)
		if err != nil || len(line) != 6 {
			return nil, fmt.Errorf("%s: bad color %q", path, line)
		}
		pal[color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}] = true
	}
	return pal, sc.Err()
}

// Check loads every sheet in dir and returns it along with every rule it breaks.
// err is only for problems that stop the check itself, like a bad palette file.
func Check(dir, palettePath string) ([]Sheet, []Problem, error) {
	pal, err := LoadPalette(palettePath)
	if err != nil {
		return nil, nil, err
	}
	sheets, err := LoadSheets(dir)
	if err != nil {
		return nil, nil, err
	}

	var problems []Problem
	found := map[string]bool{}
	for _, s := range sheets {
		found[s.Name] = true
		for _, msg := range checkSheet(dir, s, pal) {
			problems = append(problems, Problem{s.Name, msg})
		}
	}
	var names []string
	for name := range FrameSizes {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		if !found[name] {
			problems = append(problems, Problem{name, "not exported: " + name + ".json is missing"})
		}
	}
	return sheets, problems, nil
}

func checkSheet(dir string, s Sheet, pal map[color.NRGBA]bool) []string {
	var msgs []string
	addf := func(format string, args ...any) {
		msgs = append(msgs, fmt.Sprintf(format, args...))
	}

	want, ok := FrameSizes[s.Name]
	if !ok {
		addf("no expected frame size; add it to artcheck.FrameSizes")
	}
	if len(s.Frames) == 0 {
		addf("no frames")
	}
	for i, f := range s.Frames {
		if ok && (f.W != want.X || f.H != want.Y) {
			addf("frame %d is %d×%d, want %d×%d", i, f.W, f.H, want.X, want.Y)
		}
		if f.Trimmed || f.Rotated {
			addf("frame %d is trimmed or rotated; export without --trim", i)
		}
		if f.X < 0 || f.Y < 0 || f.X+f.W > s.W || f.Y+f.H > s.H {
			addf("frame %d lies outside the %d×%d sheet", i, s.W, s.H)
		}
	}
	for _, t := range s.Tags {
		if t.From < 0 || t.To >= len(s.Frames) || t.From > t.To {
			addf("tag %q covers frames %d–%d, but the sheet has %d", t.Name, t.From, t.To, len(s.Frames))
		}
	}

	img, err := loadPNG(filepath.Join(dir, s.Image))
	if err != nil {
		addf("%v", err)
		return msgs
	}
	if b := img.Bounds(); b.Dx() != s.W || b.Dy() != s.H {
		addf("%s is %d×%d, but the JSON says %d×%d", s.Image, b.Dx(), b.Dy(), s.W, s.H)
	}
	return append(msgs, checkPixels(img, pal)...)
}

func loadPNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return img, nil
}

func checkPixels(img image.Image, pal map[color.NRGBA]bool) []string {
	var msgs []string
	partial := 0
	var firstPartial image.Point
	offPalette := map[color.NRGBA]image.Point{}

	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			switch {
			case c.A == 0:
			case c.A != 255:
				if partial == 0 {
					firstPartial = image.Pt(x, y)
				}
				partial++
			case !pal[c]:
				if _, seen := offPalette[c]; !seen {
					offPalette[c] = image.Pt(x, y)
				}
			}
		}
	}
	if partial > 0 {
		msgs = append(msgs, fmt.Sprintf("%d partly transparent pixels, first at %d,%d", partial, firstPartial.X, firstPartial.Y))
	}
	for c, p := range offPalette {
		msgs = append(msgs, fmt.Sprintf("color #%02x%02x%02x at %d,%d is not in the palette", c.R, c.G, c.B, p.X, p.Y))
	}
	slices.Sort(msgs)
	return msgs
}
