
-- KEYS[1] = Redis key
-- ARGV[1] = Bucket capacity
-- ARGV[2] = Leak interval in milliseconds
-- ARGV[3] = Current timestamp in milliseconds

local key = KEYS[1]

local capacity = tonumber(ARGV[1])
local leak_interval = tonumber(ARGV[2])
local now = tonumber(ARGV[3])

-- Read existing bucket state
local state = redis.call("HMGET", key, "water", "last_leak")

local water = tonumber(state[1]) or 0
local last_leak = tonumber(state[2]) or now

-- Calculate elapsed time
local elapsed = math.max(0, now - last_leak)

-- Calculate leaked water
local leaked = elapsed / leak_interval

-- Update bucket water
water = math.max(0, water - leaked)

-- Update last leak timestamp
if water == 0 then
    last_leak = now
else
    last_leak = last_leak + leaked * leak_interval
end

-- Check whether bucket is full
if water + 1 > capacity then

    local retry_after = math.ceil(
        (water + 1 - capacity) * leak_interval
    )

    redis.call(
        "HSET", key,
        "water", water,
        "last_leak", last_leak
    )

    redis.call("PEXPIRE", key, math.ceil(capacity * leak_interval))

    return {0, 0, retry_after}
end

-- Add incoming request
water = water + 1

redis.call(
    "HSET", key,
    "water", water,
    "last_leak", last_leak
)

redis.call("PEXPIRE", key, math.ceil(capacity * leak_interval))

-- Return allowed, remaining capacity, retry
return {
    1,
    math.floor(capacity - water),
    0
}
