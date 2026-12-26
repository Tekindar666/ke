local M = {}

-- NA16, in the order of art/na16.hex. The asset check reads that file, so a
-- color added here but missing there fails the check.
M.palette = {
  { "gray", "8c8fae" },
  { "dusk", "584563" },
  { "plum", "3e2137" },
  { "brown", "9a6348" },
  { "tan", "d79b7d" },
  { "cream", "f5edba" },
  { "lime", "c0c741" },
  { "olive", "647d34" },
  { "orange", "e4943a" },
  { "red", "9d303b" },
  { "pink", "d26471" },
  { "purple", "70377f" },
  { "mint", "7ec4c1" },
  { "teal", "34859d" },
  { "deepteal", "17434b" },
  { "ink", "1f0e1c" },
}

M.color = {}
for _, entry in ipairs(M.palette) do
  local name, hex = entry[1], entry[2]
  M.color[name] = app.pixelColor.rgba(
    tonumber(hex:sub(1, 2), 16),
    tonumber(hex:sub(3, 4), 16),
    tonumber(hex:sub(5, 6), 16),
    255)
end

-- Deterministic random numbers, so every build makes the same pixels.
function M.rng(seed)
  local state = seed
  return function()
    state = (state * 1103515245 + 12345) % 2147483648
    return state / 2147483648
  end
end

local Canvas = {}
Canvas.__index = Canvas

function M.canvas(w, h)
  return setmetatable({ w = w, h = h, px = {} }, Canvas)
end

function Canvas:inside(x, y)
  return x >= 0 and y >= 0 and x < self.w and y < self.h
end

function Canvas:set(x, y, name)
  if name ~= nil and M.color[name] == nil then
    error("unknown color: " .. name)
  end
  if self:inside(x, y) then
    self.px[y * self.w + x] = name
  end
end

function Canvas:get(x, y)
  if not self:inside(x, y) then
    return nil
  end
  return self.px[y * self.w + x]
end

function Canvas:rect(x, y, w, h, name)
  for j = y, y + h - 1 do
    for i = x, x + w - 1 do
      self:set(i, j, name)
    end
  end
end

function Canvas:fill(name)
  self:rect(0, 0, self.w, self.h, name)
end

-- Paints `name` on every empty pixel that touches a filled one (4 neighbors).
function Canvas:outline(name)
  local edge = {}
  for y = 0, self.h - 1 do
    for x = 0, self.w - 1 do
      if self:get(x, y) == nil and (self:get(x - 1, y) or self:get(x + 1, y)
          or self:get(x, y - 1) or self:get(x, y + 1)) then
        edge[#edge + 1] = { x, y }
      end
    end
  end
  for _, p in ipairs(edge) do
    self:set(p[1], p[2], name)
  end
end

function Canvas:image()
  local img = Image(self.w, self.h, ColorMode.RGB)
  for y = 0, self.h - 1 do
    for x = 0, self.w - 1 do
      local name = self:get(x, y)
      if name then
        img:drawPixel(x, y, M.color[name])
      end
    end
  end
  return img
end

-- A sheet is a sprite with one layer; each canvas becomes one frame.
-- frames: list of { canvas = c, duration = seconds }
-- tags:   list of { name = "walk", from = 1, to = 2 } (1-based frames)
function M.save(name, w, h, frames, tags)
  local spr = Sprite(w, h, ColorMode.RGB)
  local pal = Palette(#M.palette)
  for i, entry in ipairs(M.palette) do
    pal:setColor(i - 1, Color(M.color[entry[1]]))
  end
  spr:setPalette(pal)

  local layer = spr.layers[1]
  layer.name = "art"
  for i, f in ipairs(frames) do
    if i > 1 then
      spr:newEmptyFrame(i)
    end
    spr:newCel(layer, i, f.canvas:image(), Point(0, 0))
    spr.frames[i].duration = f.duration or 0.1
  end
  for _, t in ipairs(tags or {}) do
    local tag = spr:newTag(t.from, t.to)
    tag.name = t.name
  end

  spr:saveAs(app.params.assets .. "/" .. name .. ".aseprite")
  spr:close()
end

return M
