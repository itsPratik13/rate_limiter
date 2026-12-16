local key = KEYS[1]

local window = tonumber(ARGV[1])
local limit = tonumber(ARGV[2])

-- Increment request counter
local count = redis.call("INCR", key)

-- Set expiration only for the first request
if count == 1 then
    redis.call("EXPIRE", key, window)
end

-- Retrieve remaining TTL
local ttl = redis.call("TTL", key)

-- Calculate remaining requests
local remaining = limit - count

-- Never return a negative remaining count
if remaining < 0 then
    remaining = 0
end

-- Return multiple values
return {count, remaining, ttl}