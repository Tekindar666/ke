local lib = dofile(app.params.gen .. "/lib.lua")

local S = 16

local function speckle(c, rnd, count, name)
  for _ = 1, count do
    c:set(math.floor(rnd() * S), math.floor(rnd() * S), name)
  end
end

local function grass()
  local c = lib.canvas(S, S)
  local rnd = lib.rng(1)
  c:fill("olive")
  speckle(c, rnd, 10, "deepteal")
  for _ = 1, 5 do
    local x, y = math.floor(rnd() * S), math.floor(rnd() * (S - 1)) + 1
    c:set(x, y, "lime")
    c:set(x, y - 1, "lime")
  end
  return c
end

local function road()
  local c = lib.canvas(S, S)
  local rnd = lib.rng(2)
  c:fill("dusk")
  speckle(c, rnd, 8, "plum")
  speckle(c, rnd, 3, "gray")
  return c
end

-- A raised block lit from the top-left: light top and left edges, a darker
-- strip at the bottom for its south face.
local function wall()
  local c = lib.canvas(S, S)
  c:fill("gray")
  c:rect(0, 0, S, 1, "cream")
  c:rect(0, 0, 1, S - 4, "cream")
  c:rect(S - 1, 1, 1, S - 4, "dusk")
  c:rect(0, S - 4, S, 3, "dusk")
  c:rect(0, S - 1, S, 1, "plum")
  c:rect(4, 5, 8, 1, "dusk")
  return c
end

lib.save("tiles", S, S, {
  { canvas = grass() },
  { canvas = road() },
  { canvas = wall() },
}, {
  { name = "grass", from = 1, to = 1 },
  { name = "road", from = 2, to = 2 },
  { name = "wall", from = 3, to = 3 },
})
