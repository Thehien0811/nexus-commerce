local available_key = KEYS[1]
local holds_key = KEYS[2]
local order_id = ARGV[1]
local quantity = tonumber(ARGV[2])

local existing = redis.call('HGET', holds_key, order_id)
if not existing then
    return 0
end
if tonumber(existing) ~= quantity then
    return -1
end

if redis.call('EXISTS', available_key) == 1 then
    redis.call('INCRBY', available_key, quantity)
end
redis.call('HDEL', holds_key, order_id)
if redis.call('HLEN', holds_key) == 0 then
    redis.call('DEL', holds_key)
end
return 1
