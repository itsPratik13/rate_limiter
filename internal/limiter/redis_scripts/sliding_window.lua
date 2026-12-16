
-- Get current Redis server time in microseconds
local currentTime = redis.call("TIME")

local now =
    tonumber(currentTime[1]) * 1000000 +
    tonumber(currentTime[2])

-- Arguments
local window = tonumber(ARGV[1])
local limit = tonumber(ARGV[2])

-- Calculate sliding window cutoff
local cutoff = now - window

-- Remove expired requests
redis.call(
    "ZREMRANGEBYSCORE",
    KEYS[1],
    "-inf",
    cutoff
)

-- Count requests in current window
local count = redis.call("ZCARD", KEYS[1])

-- Check rate limit
if count >= limit then

    -- Get oldest request timestamp
    local oldest = redis.call(
        "ZRANGE",
        KEYS[1],
        0,
        0,
        "WITHSCORES"
    )

    local retryAfter = 0

    if oldest[2] then
        retryAfter = math.ceil(
            (tonumber(oldest[2]) + window - now) / 1000000
        )
    end

    return {0, limit, 0, retryAfter}
end

-- Generate unique request ID
local requestID = redis.call("INCR", KEYS[2])

local member = tostring(now) .. ":" .. tostring(requestID)

-- Add request to sorted set
redis.call(
    "ZADD",
    KEYS[1],
    now,
    member
)

-- Set automatic expiration
redis.call(
    "PEXPIRE",
    KEYS[1],
    math.ceil(window / 1000) + 1000
)

redis.call(
    "PEXPIRE",
    KEYS[2],
    math.ceil(window / 1000) + 1000
)

-- Calculate remaining requests
local remaining = limit - count - 1

return {1, limit, remaining, 0}
