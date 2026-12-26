# RV art style

The rules every sprite and tile follows. Ed steers the art by changing this file or by giving feedback in chat; the generators in `gen/` follow it. The first version used the defaults below, and every rule is open to change.

## Look

- Simple, clean, geometric shapes: rectangles, rounded corners, flat color areas.
- No gradients and no dithering (checkerboard mixing of two colors).
- Playful, not grim. Zombies are a bit silly: big round heads, googly eyes looking two ways, arms up.

## Palette

NA16 (lospec.com/palette-list/na16), 16 colors, nothing else. `na16.hex` is the source of truth; `gen/lib.lua` gives the colors names:

| name | hex | used for |
|---|---|---|
| gray | `8c8fae` | wall top, RV roof unit |
| dusk | `584563` | road, wall south face |
| plum | `3e2137` | road specks, dark shading |
| brown | `9a6348` | |
| tan | `d79b7d` | RV shaded side and rear |
| cream | `f5edba` | RV body, wall highlight, eyes |
| lime | `c0c741` | grass blades |
| olive | `647d34` | grass |
| orange | `e4943a` | RV side stripes |
| red | `9d303b` | RV front and rear lights |
| pink | `d26471` | |
| purple | `70377f` | zombie shirt |
| mint | `7ec4c1` | zombie skin |
| teal | `34859d` | RV windshield, zombie skin shade |
| deepteal | `17434b` | grass specks |
| ink | `1f0e1c` | outlines, tires, pupils, mouths |

Readability comes first: sprites must stand out against both grass (olive) and road (dusk). That's why zombies are mint and the RV is cream.

## Light and outline

- Light comes from the top-left: top and left edges are lighter, right and bottom edges darker.
- Sprites (RV, zombies) get a 1-pixel `ink` outline on the outside. Tiles don't.
- Every pixel is either fully opaque or fully transparent.

## Perspective

- Tiles and the RV are seen straight from above.
- Walls are raised blocks: a light top edge and a darker south face strip along the bottom.
- Characters (zombies) use a three-quarter view: seen from above but showing their front, facing down the screen toward the RV.

## Sizes and frames

| sheet | frame | frames and tags |
|---|---|---|
| `tiles` | 16×16 | one frame per tile kind, each tagged with its name: `grass`, `road`, `wall` |
| `rv` | 32×40 | 5 tilt frames, −30°, −15°, 0°, 15°, 30°, left to right; tag `tilt` |
| `zombie` | 16×16 | 2 frames, 250 ms each; tag `walk` |

- **RV:** the upright frame is exactly the 16×32 collision box, outline included, centered in the 32×40 frame. The frame is bigger so a tilted RV still fits. Draw it with the frame's center on the collision box's center. Negative angles lean the front left, positive ones right, matching `atan2(dx, -dy)`.
- **Tiles:** each tile must repeat seamlessly next to itself.
- Sheets are horizontal strips of same-size frames with no trimming. The asset check enforces this.
