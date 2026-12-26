// Command artreview serves a local page for reviewing the RV game's art:
// every sheet and frame at 4×, animated tags, a small scene, the asset check,
// and a Regenerate button that runs art/build.sh.
//
// Run it from the repo root: go run ./examples/rv/cmd/artreview
package main

import (
	"context"
	_ "embed"
	"flag"
	"html/template"
	"log"
	"net"
	"net/http"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/Tekindar666/ke/examples/rv/internal/artcheck"
)

const scale = 4

//go:embed page.html
var pageHTML string

//go:embed htmx.min.js
var htmxJS []byte

type server struct {
	dir   string
	tmpl  *template.Template
	build sync.Mutex
}

func main() {
	addr := flag.String("addr", "localhost:8080", "address to listen on; keep it on localhost, the page can run build.sh")
	dir := flag.String("dir", "examples/rv", "the RV game folder")
	flag.Parse()

	s := &server{
		dir:  *dir,
		tmpl: template.Must(template.New("page").Parse(pageHTML)),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.index)
	mux.HandleFunc("POST /regenerate", s.regenerate)
	mux.HandleFunc("GET /htmx.min.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript")
		w.Write(htmxJS)
	})
	assets := http.FileServer(http.Dir(filepath.Join(*dir, "assets")))
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", noCache(assets)))

	log.Printf("artreview: http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, localOnly(mux)))
}

// localOnly rejects requests whose Host isn't this machine, so another website
// can't reach the server through DNS tricks. POSTs must also carry htmx's
// HX-Request header, which a plain cross-site form can't set.
func localOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		if host != "localhost" && host != "127.0.0.1" && host != "::1" {
			http.Error(w, "local requests only", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodPost && r.Header.Get("HX-Request") != "true" {
			http.Error(w, "missing HX-Request header", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func noCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func (s *server) index(w http.ResponseWriter, r *http.Request) {
	s.render(w, "page", s.load(buildResult{}))
}

func (s *server) regenerate(w http.ResponseWriter, r *http.Request) {
	if !s.build.TryLock() {
		s.render(w, "main", s.load(buildResult{Ran: true, Failed: true, Log: "a build is already running"}))
		return
	}
	defer s.build.Unlock()

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, "bash", filepath.Join(s.dir, "art", "build.sh")).CombinedOutput()
	res := buildResult{Ran: true, Log: string(out)}
	if err != nil {
		res.Failed = true
		res.Log += "\n" + err.Error()
	}
	s.render(w, "main", s.load(res))
}

func (s *server) render(w http.ResponseWriter, name string, v view) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.ExecuteTemplate(w, name, v); err != nil {
		log.Print(err)
	}
}

type buildResult struct {
	Ran    bool
	Failed bool
	Log    string
}

type view struct {
	Build    buildResult
	Err      string
	Problems []artcheck.Problem
	Sheets   []sheetView
	Scene    *sceneView
}

type sheetView struct {
	Name     string
	URL      string
	W, H     int
	Frames   []frameView
	Anims    []animView
	Problems []string
}

// sprite is one frame drawn as a CSS background crop of the sheet, at scale.
type sprite struct {
	URL       string
	W, H      int
	BgX, BgY  int
	BgW, BgH  int
	Left, Top int
}

type frameView struct {
	Index    int
	Duration int
	Tags     []string
	sprite
}

type animView struct {
	Name     string
	Frames   int
	Duration int // milliseconds, whole loop
	From, To int // background-position-x at the start and end of the loop
	sprite
}

type sceneView struct {
	W, H    int
	Sprites []sprite
}

func (s *server) load(res buildResult) view {
	v := view{Build: res}
	assets := filepath.Join(s.dir, "assets")
	sheets, problems, err := artcheck.Check(assets, filepath.Join(s.dir, "art", "na16.hex"))
	if err != nil {
		v.Err = err.Error()
		return v
	}
	v.Problems = problems

	version := time.Now().UnixNano()
	byName := map[string]artcheck.Sheet{}
	for _, sh := range sheets {
		byName[sh.Name] = sh
		v.Sheets = append(v.Sheets, newSheetView(sh, version, problems))
	}
	v.Scene = newScene(byName, version)
	return v
}

func sheetURL(sh artcheck.Sheet, version int64) string {
	return "/assets/" + sh.Image + "?v=" + strconv.FormatInt(version, 10)
}

func frameSprite(sh artcheck.Sheet, url string, f artcheck.Frame) sprite {
	return sprite{
		URL: url,
		W:   f.W * scale, H: f.H * scale,
		BgX: -f.X * scale, BgY: -f.Y * scale,
		BgW: sh.W * scale, BgH: sh.H * scale,
	}
}

func newSheetView(sh artcheck.Sheet, version int64, problems []artcheck.Problem) sheetView {
	url := sheetURL(sh, version)
	sv := sheetView{Name: sh.Name, URL: url, W: sh.W * scale, H: sh.H * scale}
	for i, f := range sh.Frames {
		fv := frameView{Index: i, Duration: f.Duration, sprite: frameSprite(sh, url, f)}
		for _, t := range sh.Tags {
			if i >= t.From && i <= t.To {
				fv.Tags = append(fv.Tags, t.Name)
			}
		}
		sv.Frames = append(sv.Frames, fv)
	}
	for _, t := range sh.Tags {
		if t.From < 0 || t.To >= len(sh.Frames) || t.From > t.To {
			continue
		}
		first, last := sh.Frames[t.From], sh.Frames[t.To]
		a := animView{Name: t.Name, Frames: t.To - t.From + 1, sprite: frameSprite(sh, url, first)}
		for _, f := range sh.Frames[t.From : t.To+1] {
			a.Duration += f.Duration
		}
		a.From = -first.X * scale
		a.To = -(last.X + last.W) * scale
		sv.Anims = append(sv.Anims, a)
	}
	for _, p := range problems {
		if p.Sheet == sh.Name {
			sv.Problems = append(sv.Problems, p.Msg)
		}
	}
	return sv
}

var sceneMap = []string{
	"..##....========....##..",
	"..##....========........",
	"........========...###..",
	"#.......========...###..",
	"#.......========........",
	"........========........",
	"..##....========.....#..",
	"..##....========.....#..",
}

type placed struct {
	sheet string
	frame int
	x, y  int // world pixels of the frame's center
}

var scenePieces = []placed{
	{"rv", 2, 160, 84},
	{"rv", 3, 222, 36},
	{"zombie", 0, 140, 30},
	{"zombie", 1, 186, 100},
	{"zombie", 0, 100, 60},
	{"zombie", 1, 280, 76},
}

func newScene(sheets map[string]artcheck.Sheet, version int64) *sceneView {
	tiles, ok := sheets["tiles"]
	if !ok {
		return nil
	}
	tileFrame := map[byte]int{}
	for _, t := range tiles.Tags {
		switch t.Name {
		case "grass":
			tileFrame['.'] = t.From
		case "road":
			tileFrame['='] = t.From
		case "wall":
			tileFrame['#'] = t.From
		}
	}

	sc := &sceneView{}
	tileURL := sheetURL(tiles, version)
	for ty, row := range sceneMap {
		for tx := range len(row) {
			i, ok := tileFrame[row[tx]]
			if !ok || i >= len(tiles.Frames) {
				continue
			}
			f := tiles.Frames[i]
			sp := frameSprite(tiles, tileURL, f)
			sp.Left, sp.Top = tx*f.W*scale, ty*f.H*scale
			sc.Sprites = append(sc.Sprites, sp)
			sc.W = max(sc.W, sp.Left+sp.W)
			sc.H = max(sc.H, sp.Top+sp.H)
		}
	}
	for _, p := range scenePieces {
		sh, ok := sheets[p.sheet]
		if !ok || p.frame >= len(sh.Frames) {
			continue
		}
		f := sh.Frames[p.frame]
		sp := frameSprite(sh, sheetURL(sh, version), f)
		sp.Left, sp.Top = (p.x-f.W/2)*scale, (p.y-f.H/2)*scale
		sc.Sprites = append(sc.Sprites, sp)
	}
	return sc
}
