package codegen

// Go usa a menor representação decimal que recupera o mesmo binary64.
// Experimentamos de 1 a 17 dígitos (17 bastam para binary64). O printf da
// biblioteca C fornece o decimal mais próximo nessa precisão. Testamos
// também os vizinhos, pois a faixa de arredondamento em torno de uma
// potência de dois pode ser assimétrica.
const floatPrintHelper = `local function _roundtrips(n, scale, x)
  return tonumber(tostring(n) .. "e" .. tostring(scale)) == x
end

local function _shortest(x)
  for p = 1, 17 do
    local head, tail, exponent = string.format("%." .. (p - 1) .. "e", x)
      :match("^(%d)%.?(%d*)e([+-]%d+)$")
    local digits = head .. tail
    local n = tonumber(digits)
    local scale = tonumber(exponent) - (p - 1)
    if _roundtrips(n, scale, x) then return n, scale end
    local lower, lowerScale = n - 1, scale
    if digits:match("^10*$") then
      -- O predecessor decimal de mesma precisão usa outra escala.
      lower, lowerScale = n * 10 - 1, scale - 1
    end
    if _roundtrips(lower, lowerScale, x) then return lower, lowerScale end
    if _roundtrips(n + 1, scale, x) then return n + 1, scale end
  end
  error("unable to format float64")
end

local function _println_value(v)
  if math.type(v) ~= "float" then return tostring(v) end
  if v ~= v then return "NaN" end
  if v == math.huge then return "+Inf" end
  if v == -math.huge then return "-Inf" end
  if v == 0 then return 1 / v < 0 and "-0" or "0" end
  if string.format("%.1f", 1.5) ~= "1.5" then
    error("float64 formatting requires C numeric locale")
  end

  local sign = v < 0 and "-" or ""
  local n, scale = _shortest(math.abs(v))
  local digits = tostring(n)
  local exponent = scale + #digits - 1
  digits = digits:gsub("0+$", "")
  if exponent < -4 or exponent >= 6 then
    local mantissa = digits:sub(1, 1)
    if #digits > 1 then mantissa = mantissa .. "." .. digits:sub(2) end
    return sign .. mantissa .. "e" .. (exponent < 0 and "-" or "+")
      .. string.format("%02d", math.abs(exponent))
  end
  local point = exponent + 1
  if point <= 0 then
    return sign .. "0." .. string.rep("0", -point) .. digits
  end
  if point >= #digits then
    return sign .. digits .. string.rep("0", point - #digits)
  end
  return sign .. digits:sub(1, point) .. "." .. digits:sub(point + 1)
end
`
