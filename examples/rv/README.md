# rv

Top-down RV survival game built on `ke`. The world is a tile grid; the camera follows the RV and only the tiles on screen are drawn.

```
go run ./examples/rv
```

## Design

```
Start  -> parseMap(level1), place the RV, camera.follow(RV)
Update -> keys -> throttle, brake, steer
          player.drive(...)
            -> updateSpeed()        speed up / brake / coast
            -> velocity()           dx, dy in pixels per second
            -> world.slide()        one axis at a time, stops at walls
          camera.follow(RV center)
Draw   -> world.draw(screen, cam)
            -> cam.visibleTiles()   which tiles are on screen
            -> tile.color()         one FillRect per tile
            -> cam.toScreen()       world pixels -> screen pixels
          player.draw(screen, cam)
```

Keys: `K`/up throttle, `J`/down brake, `H`/left and `L`/right steer.

### Files

- `main.go`: game state (`game`) and the `ke.Game` methods.
- `rv.go`: the vehicle (`rv`).
- `tilemap.go`: tiles, the map, and turning map text into a `tileMap`.
- `level1.go`: the first map, as text.
- `camera.go`: which part of the world is on screen.

### Game state

`game` holds everything and implements `ke.Game`. `Update` changes it, `Draw` only reads it.

- `world *tileMap`: the map.
- `cam camera`: the visible area.
- `player rv`: the vehicle.

`rv` is just the vehicle: an embedded `ke.Rect` (position and size in world pixels, so `player.X` and `player.Overlaps` work directly) plus `speed` and its driving stats (`acc`, `brake`, `drag`, `maxSpeed`, `minSteer`, `maxSteer`), all per second. They're fields, not constants, so RV upgrades can change them. For now `draw` is a placeholder: a light rectangle with a red stripe at the front.

### Tiles and the map

- `tileSize = 16`: every tile is 16×16 world pixels. Use the constant, never a literal `16`.
- `tile`: a small integer kind (`grass`, `road`, `wall`). `color()` gives its placeholder color until sprites exist.
- `tileMap`: `w × h` tiles in one flat slice, row by row (`index = y*w + x`). All access goes through `at` and `set`, so the `[y][x]` vs `[x][y]` mix-up can't happen.
- `inBounds(x, y)`: whether a tile position is on the map. Outside the map, `at` returns `wall` so the edge acts as a barrier, and `set` does nothing.
- `draw(screen, cam)`: one `FillRect` per visible tile, in the tile's color.
- `overlapsWall(rect)`: whether a rectangle overlaps any `wall` tile. Touching an edge doesn't count.
- `slide(&rect, dx, dy)`: moves a rectangle one axis at a time without entering walls, and reports which axis was blocked. It works on any `ke.Rect`, so zombies can share it; each caller decides how to react (the RV loses its speed when blocked in front).

### Driving

Lane scrolling: the RV faces up the map, and the player drives it. Up and down control the speed, left and right steer. Nothing moves on its own; the camera follows the RV. No rotation, so sprites never turn.

Driving is car-like: up speeds the RV up, letting go coasts it to a stop, down brakes. Steering gets stronger with speed, but keeps a small minimum at speed 0, so the RV can always slide sideways out of a spot where a wall blocks it. There's no reverse: `speed` never goes below 0. So the player is a position and size (`ke.Rect`) plus a forward `speed`.

The camera keeps the RV in the center of the screen.

### Maps

Maps are hand-made and the same every run. Each map is text in code, one character per tile: `.` grass, `=` road, `#` wall. `parseMap` turns it into a `tileMap` and returns an error for uneven rows or unknown characters.

`level1` is 56×220 tiles (896×3520 world pixels, about 6–7 screens tall). The bottom row is the start and the RV drives toward the top. The road splits and merges twice, with a long diagonal stretch between, and buildings sit in the grass. Bigger maps come later.

### Coordinates

- **World pixels:** positions on the whole map. The player and the camera live here.
- **Tile positions:** `tile = worldPixel / tileSize`, `worldPixel = tile * tileSize`.
- **Screen pixels:** `screen = world - camera`. Only `toScreen` does this.

### Camera

- `x, y`: world position of the screen's top-left corner. `w, h`: screen size.
- `follow(x, y)`: centers the camera on the target.
- `visibleTiles()`: the first and last tile in view, both included. They can fall outside the map, so `draw` clamps them. This is the culling step: tiles outside it are skipped.
- `Update` calls `follow` on the RV's center every tick. It doesn't stop at the map edges yet, so the background shows past them.

# status

- [ ] remove the old pseudo-3D `drawRoad`, `topHalfWidth` and `roadColor` from `main.go`. Nothing calls them now.
- [ ] larger maps: decide between bigger text maps, a map editor (Tiled, LDtk), or generated maps.
