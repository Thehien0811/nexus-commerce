local available_key = KEYS[1]
local holds_key = KEYS[2]
local order_id = ARGV[1]
local quantity = tonumber(ARGV[2])
local available_from_postgres = tonumber(ARGV[3])

if not quantity or quantity <= 0 or not available_from_postgres then
    return -2
end

local existing = redis.call('HGET', holds_key, order_id)
if existing then
    if tonumber(existing) == quantity then
        return 2
    end
    return -1
end

local available = redis.call('GET', available_key)
if not available then
    available = available_from_postgres
    redis.call('SET', available_key, available)
else
    available = tonumber(available)
end

if not available or available < quantity then
    return 0
end

redis.call('DECRBY', available_key, quantity)
redis.call('HSET', holds_key, order_id, quantity)
return 1
