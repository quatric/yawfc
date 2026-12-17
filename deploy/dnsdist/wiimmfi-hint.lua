-- dnsdist rule: note a console that looks up one of Wiimmfi's NAS names, for wwfc's <dnsHintsFile> folder (see config_example.xml).
-- The folder must be writable by the dnsdist user. Paste before the dynBlockRulesGroup setup in dnsdist.conf.
local wiimmfiFile = "/var/lib/wfc-dnshints/wiimmfi.txt"
local wiimmfiSeen = {} -- ip -> {expiry, host}: consoles that just asked for one of Wiimmfi's NAS names
local function noteWiimmfi(ip, host)
  local now = os.time()
  wiimmfiSeen[ip] = { now + 120, host }
  local lines = {}
  for k, v in pairs(wiimmfiSeen) do
    if v[1] <= now then wiimmfiSeen[k] = nil else lines[#lines + 1] = k .. " " .. v[1] .. " " .. v[2] end
  end
  local tmp = wiimmfiFile .. ".tmp"
  local f = io.open(tmp, "w")
  if f then
    f:write(table.concat(lines, "\n") .. "\n")
    f:close()
    os.rename(tmp, wiimmfiFile)
  end
end
addAction(LuaRule(function(dq)
  if dq.qtype == DNSQType.A then
    local name = dq.qname:toString():lower()
    if name:find("%.nas%.wiimmfi%.de%.$") then
      noteWiimmfi(dq.remoteaddr:toString(), name:sub(1, -2))
    end
  end
  return false
end), NoneAction())
