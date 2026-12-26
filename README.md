# rate_limiter
Implementation of rate limiter from Alex Xu's book in golang















Add the LeakyBucket handler.

Initialize redisLeakyBucket.

Register the new route.

Apply your existing RedisBlockRequests middleware.
Expected route:


go
router.GET(
    "/leakyBucket",
    RedisBlockRequests(redisLeakyBucket, manager),
    LeakyBucketHandler,
)
TODO 5: Verify interface implementation
Add this compile-time check:


go
var _ limiterinterface.RateLimiterInterface = (*limiter.LeakyBucket)(nil)
This ensures your new limiter implements the existing interface.

5. Expected architecture
After implementation, your project should look something like this:


text
internal/
  limiter/
    fixed_window.go
    sliding_log.go
    sliding_window_counter.go
    leaky_bucket.go          <-- NEW

    redis_scripts/
      fixed_window.lua
      sliding_log.lua
      sliding_window_counter.lua
      leaky_bucket.lua       <-- NEW

  limiterinterface/
    interface.go

config/
  rules.yaml

main.go
6. Testing scenarios
Once you finish coding, we'll test these cases:

Scenario

Expected result

First request

Allowed

10 requests quickly

Allowed

11th request immediately

Rejected (429)

Wait 6 seconds

One request's worth of capacity restored

Send another request

Allowed

Different IP

Independent bucket

One important distinction: Leaky Bucket smooths the outgoing request rate. Our current implementation tracks bucket occupancy and rejects requests when full; it doesn't queue HTTP requests and delay their execution.



