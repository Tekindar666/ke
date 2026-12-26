# ke

A small 2D game framework in Go, built for my own projects and for learning.

Status: early idea. Nothing here is final.

## Why

- Learn how games work under the hood: game loop, drawing, input, audio.
- Practice Go with a real project I'll keep using.
- Have a small tool I fully understand, instead of a big engine I don't.

## Guiding rule

**Games decide what goes into `ke`.**

- A feature is added only when a real game needs it.
- If only one game needs something, it stays in that game.
- If two games need the same thing, it can move into `ke`.

## Target games

1. **Pong.** Proves the basics.
2. **RV survival game.** The world has turned to zombies; drive a modified RV and survive. Top-down 2D view, with a choice of roads at intersections.

## Approach

- **2D pixel art.** Fixed game resolution (like 320×240), scaled up to the window by whole numbers so pixels stay sharp.
- **Software rendering.** Draw into my own pixel buffer (`[]uint32`) on the CPU, then hand it to the window.
- **Few dependencies.** SDL2 for the OS-specific parts (window, input, audio output). Write the rest myself.

```
game code  ->  ke  ->  SDL2  ->  OS (window, input, audio)
```

## Scope

### v0.1: needed for Pong

- **Window:** fixed game resolution, whole-number scaling
- **Pixel buffer:** clear, set pixel, fill rectangle, draw line
- **Game loop:** fixed timestep (logic runs 60 times per second, whatever the computer's speed)
- **Input:** keyboard, both "held down" and "just pressed this frame"

### v0.2: needed for the RV game

- **Images:** load PNGs, draw with transparency
- **Sprite drawing:** flipped, clipped at screen edges
- **Aseprite:** load exported sprite sheet + JSON, play animations by tag name
- **Audio:** music and sound effects via SDL_mixer
- **Text:** bitmap font for the HUD

### Stays in each game

- Camera and map scrolling
- Zombies, RV upgrades, branching map
- Menus and game states (may move into `ke` later if both games need the same thing)

### Out of scope

- GPU rendering, shaders, 3D
- Sprite rotation
- Physics engine, entity systems, editors
- Networking, consoles, mobile
- Gamepad (maybe later)
- Being a general-purpose engine for other people

## Milestones

1. Window shows a solid color from my own pixel buffer.
2. Game loop with fixed timestep and keyboard input. Move a rectangle.
3. **Pong** built on `ke`. → v0.1 done.
4. RV game: a top-down road you can drive along, with the camera following the RV.
5. PNG sprites with transparency. The RV and zombies on the road.
6. Aseprite animations.
7. Sound effects and music.
8. Bitmap font HUD. → v0.2 done.

## Decisions

- **Aseprite:** use the exported PNG sprite sheet + JSON, not the `.aseprite` file format.
- **Asset export:** each `.aseprite` source is committed next to its exported `name.png` + `name.json` in the game's `assets/` folder. Export settings: horizontal strip of same-size frames, no trimming, JSON in array format with frame tags. `scripts/export-aseprite.sh [dir...]` re-exports every `.aseprite` file (default: `examples/`). It needs `ASEPRITE` set to the Aseprite binary, or `aseprite` on `PATH`.
- **Audio:** use SDL_mixer, not a custom mixer.
- **Game loop:** callback style. `ke.Run` owns the loop and calls the game's `Update` and `Draw`. `ke` handles the fixed timestep so games don't have to.
- **RV game view:** top-down 2D, not pseudo-3D. Simpler math, normal-size sprites, and branching roads are easy to show on the map.
- **Module path:** `github.com/Tekindar666/ke`. The GitHub repo will be created at the first publishable version. Until then, games use it locally through a `go.work` file.
