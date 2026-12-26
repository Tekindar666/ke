local lib = dofile(app.params.gen .. "/lib.lua")

-- The frame is bigger than the 16x32 collision box so a tilted RV still fits.
-- The RV's center sits at the frame's center.
local W, H = 32, 40
local angles = { -30, -15, 0, 15, 30 }

-- The RV seen from above, in its own coordinates: u across (-7..7), v along
-- (-15..15), front at v = -15. Returns a color name, or nil outside the body.
-- With the 1-pixel outline, the upright RV is exactly 16x32.
local function body(u, v)
  local au, av = math.abs(u), math.abs(v)
  if au > 7 or av > 15 then return nil end
  if au > 6 and av > 14 then return nil end

  if au > 6 and ((v > -12 and v < -7) or (v > 7 and v < 12)) then return "ink" end
  if v < -13 then return "red" end
  if v < -9 and au < 5.5 then
    if v < -12 and u < -2 then return "mint" end
    return "teal"
  end
  if v > 13 then
    if au > 4.5 then return "red" end
    return "tan"
  end
  if au > 5 and v > -8 and v < 12 then return "orange" end
  if u > 4 then return "tan" end
  if au < 3 and v > -4 and v < 2 then
    if v > 0 then return "dusk" end
    return "gray"
  end
  if u > -3 and u < 0 and v > 6 and v < 9 then return "gray" end
  return "cream"
end

local function frame(deg)
  local c = lib.canvas(W, H)
  local a = math.rad(deg)
  local cos, sin = math.cos(a), math.sin(a)
  for py = 0, H - 1 do
    for px = 0, W - 1 do
      local x, y = px + 0.5 - W / 2, py + 0.5 - H / 2
      local u = x * cos + y * sin
      local v = -x * sin + y * cos
      c:set(px, py, body(u, v))
    end
  end
  c:outline("ink")
  return c
end

local frames = {}
for i, deg in ipairs(angles) do
  frames[i] = { canvas = frame(deg) }
end

lib.save("rv", W, H, frames, {
  { name = "tilt", from = 1, to = #frames },
})
