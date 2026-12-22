
-- Sliding Window Counter Rate Limiter

local base_key = KEYS[1]
local window = tonumber(ARGV[1])
local limit = tonumber(ARGV[2])

-- Validate inputs
if not base_key or base_key == "" then
    return redis.error_reply("missing base key")
end

if not window or not limit
    or window <= 0
    or limit <= 0
    or window ~= math.floor(window)
    or limit ~= math.floor(limit) then
    return redis.error_reply("invalid limit or window")
end

-- Get Redis server time
local redis_time = redis.call("TIME")

local now_ms = tonumber(redis_time[1]) * 1000
              + math.floor(tonumber(redis_time[2]) / 1000)

-- Identify windows
local current_window = math.floor(now_ms / window)
local elapsed = now_ms % window

local current_key = base_key .. ":" .. current_window
local previous_key = base_key .. ":" .. (current_window - 1)

-- Read counters
local current_count =
    tonumber(redis.call("GET", current_key) or "0")

local previous_count =
    tonumber(redis.call("GET", previous_key) or "0")

-- Calculate weighted previous count
local previous_weight = (window - elapsed) / window

local estimated_count =
    previous_count * previous_weight + current_count

local projected_count = estimated_count + 1

-- Reject request
if projected_count > limit then

    local retry_after = window - elapsed

    if previous_count > 0 then

        local required_elapsed =
            window * (
                1 - (limit - current_count - 1) / previous_count
            )

        if required_elapsed > elapsed then
            retry_after = math.min(
                retry_after,
                math.ceil(required_elapsed - elapsed)
            )
        end
    end

    local remaining = math.max(
        0,
        math.floor(limit - estimated_count)
    )

    return {
        0,
        remaining,
        retry_after,
        math.ceil(estimated_count)
    }
end

-- Accept request
current_count = redis.call("INCR", current_key)

-- Expire current counter
redis.call("PEXPIRE", current_key, window * 2)

-- Recalculate estimated count
estimated_count =
    previous_count * previous_weight + current_count

local remaining = math.max(
    0,
    math.floor(limit - estimated_count)
)

return {
    1,
    remaining,
    0,
    math.ceil(estimated_count)
}
