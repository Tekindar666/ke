local lib = dofile(app.params.gen .. "/lib.lua")

local S = 16

-- Front-facing (three-quarter view): big round head, googly eyes looking two
-- ways, arms up. step 0 and 1 swap the arm and leg heights for a wobbly walk.
local function zombie(step)
  local c = lib.canvas(S, S)

  local la, ra = 6 + step, 7 - step
  c:rect(2, la, 2, 5, "mint")
  c:rect(12, ra, 2, 5, "mint")

  c:rect(5, 13, 2, 2 - step, "dusk")
  c:rect(9, 13, 2, 1 + step, "dusk")

  c:rect(5, 9, 6, 4, "purple")
  c:rect(10, 9, 1, 4, "plum")
  c:set(6, 11, "mint")

  c:rect(4, 2, 8, 7, "mint")
  for _, p in ipairs({ { 4, 2 }, { 11, 2 }, { 4, 8 }, { 11, 8 } }) do
    c:set(p[1], p[2], nil)
  end
  c:rect(11, 3, 1, 5, "teal")
  c:rect(5, 8, 6, 1, "teal")
  c:set(9, 1, "plum")

  c:rect(5, 4, 2, 2, "cream")
  c:set(6, 5, "ink")
  c:rect(8, 3, 3, 3, "cream")
  c:set(8, 3, "ink")

  c:rect(6, 7, 4, 1, "ink")
  c:set(8, 7, "cream")

  c:outline("ink")
  return c
end

lib.save("zombie", S, S, {
  { canvas = zombie(0), duration = 0.25 },
  { canvas = zombie(1), duration = 0.25 },
}, {
  { name = "walk", from = 1, to = 2 },
})
