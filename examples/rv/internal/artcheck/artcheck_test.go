package artcheck

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testSheetJSON = `{ "frames": [
  { "frame": { "x": 0, "y": 0, "w": 16, "h": 16 }, "rotated": false, "trimmed": false, "duration": 100 },
  { "frame": { "x": 16, "y": 0, "w": 16, "h": 16 }, "rotated": false, "trimmed": false, "duration": 100 }
 ],
 "meta": { "image": "zombie.png", "size": { "w": 32, "h": 16 },
  "frameTags": [ { "name": "walk", "from": 0, "to": 1, "direction": "forward" } ] }
}`

func writeTestFiles(t *testing.T, paint func(img *image.NRGBA)) (dir, palette string) {
	t.Helper()
	dir = t.TempDir()
	palette = filepath.Join(dir, "pal.hex")
	if err := os.WriteFile(palette, []byte("1f0e1c\n7ec4c1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "zombie.json"), []byte(testSheetJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	img := image.NewNRGBA(image.Rect(0, 0, 32, 16))
	img.Set(3, 3, color.NRGBA{0x1f, 0x0e, 0x1c, 255})
	img.Set(20, 5, color.NRGBA{0x7e, 0xc4, 0xc1, 255})
	if paint != nil {
		paint(img)
	}
	f, err := os.Create(filepath.Join(dir, "zombie.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	return dir, palette
}

func onlyZombie(t *testing.T) {
	t.Helper()
	saved := FrameSizes
	FrameSizes = map[string]image.Point{"zombie": {16, 16}}
	t.Cleanup(func() { FrameSizes = saved })
}

func TestCheckPasses(t *testing.T) {
	onlyZombie(t)
	dir, pal := writeTestFiles(t, nil)
	sheets, problems, err := Check(dir, pal)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Fatalf("problems = %v, want none", problems)
	}
	if len(sheets) != 1 || len(sheets[0].Frames) != 2 || sheets[0].Tags[0].Name != "walk" {
		t.Fatalf("sheets = %+v", sheets)
	}
}

func TestCheckFindsProblems(t *testing.T) {
	tests := []struct {
		name  string
		sizes map[string]image.Point
		paint func(img *image.NRGBA)
		want  string
	}{
		{"off palette", nil, func(img *image.NRGBA) { img.Set(1, 1, color.NRGBA{255, 0, 0, 255}) }, "#ff0000 at 1,1 is not in the palette"},
		{"partial alpha", nil, func(img *image.NRGBA) { img.Set(2, 4, color.NRGBA{0x1f, 0x0e, 0x1c, 128}) }, "1 partly transparent pixels, first at 2,4"},
		{"wrong frame size", map[string]image.Point{"zombie": {16, 32}}, nil, "frame 0 is 16×16, want 16×32"},
		{"unknown sheet", map[string]image.Point{}, nil, "no expected frame size"},
		{"missing sheet", map[string]image.Point{"zombie": {16, 16}, "rv": {32, 40}}, nil, "rv.json is missing"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			onlyZombie(t)
			if tt.sizes != nil {
				FrameSizes = tt.sizes
			}
			dir, pal := writeTestFiles(t, tt.paint)
			_, problems, err := Check(dir, pal)
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range problems {
				if strings.Contains(p.Msg, tt.want) {
					return
				}
			}
			t.Fatalf("problems = %v, want one containing %q", problems, tt.want)
		})
	}
}
