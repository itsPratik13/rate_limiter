# rate_limiter
Implementation of rate limiter from Alex Xu's book in golang


TODO 1: Install Prometheus client library
TODO 2: Create a Prometheus metrics file
Your responsibilities in this file:


Create a Prometheus Counter for allowed requests.

Create a Prometheus Counter for rejected requests.

Create a Prometheus Counter for errors.

Register all three counters with Prometheus.

Expose a function to increment each counter.
Suggested metric names:

Metric

Prometheus name

Allowed requests

rate_limiter_allowed_total

Rejected requests

rate_limiter_rejected_total

Errors

rate_limiter_errors_total

Learn:

prometheus.NewCounter()

prometheus.CounterOpts

prometheus.MustRegister()

Counter.Inc()

TODO 3: Integrate metrics into RedisBlockRequests
This is the most important part.

You already have a middleware that knows whether a request is allowed, rejected, or has an error.

Find these locations in your existing RedisBlockRequests function.

A. When no matching rule is found


go
if matchedRule == nil

Increment error counter.
B. When the window configuration is invalid


go
if errorfound != nil

Increment error counter.
C. When an unsupported key type is encountered


go
default:

Increment error counter.
D. When Redis returns an error


go
if err != nil

Increment error counter.
E. When the request is rejected


go
if !result.Allowed

Increment rejected counter.
F. When the request is allowed

After this condition:


go
if !result.Allowed {
    // rejected
    return
}

Increment allowed counter.

Call c.Next().
Important: Increment the allowed counter only after confirming result.Allowed == true.

TODO 4: Expose /metrics endpoint
Inside your main() function:


Import promhttp.

Register a GET endpoint /metrics.

Use promhttp.Handler().
Your endpoint should expose metrics in Prometheus-compatible format.

For example, when you visit:


text
http://localhost:3000/metrics
You should eventually see something similar to:


text
# HELP rate_limiter_allowed_total Total allowed requests
# TYPE rate_limiter_allowed_total counter
rate_limiter_allowed_total 10

# HELP rate_limiter_rejected_total Total rejected requests
# TYPE rate_limiter_rejected_total counter
rate_limiter_rejected_total 5

# HELP rate_limiter_errors_total Total rate limiter errors
# TYPE rate_limiter_errors_total counter
rate_limiter_errors_total 2
TODO 5: Test your metrics manually
Start your application.


bash
go run .
Then test:


Visit /health.

Visit /fixedWindow several times.

Exceed the configured rate limit.

Visit /metrics.

Check whether allowed and rejected counters increase correctly.
You should also test your other three limiter routes.

TODO 6: Configure Prometheus
Create a prometheus.yml file in your project root.

Tasks:


Configure Prometheus to scrape your Go application.

Set the scrape target to localhost:3000.

Set the metrics path to /metrics.

Run Prometheus.

Open localhost:9090.

Search for rate_limiter_allowed_total.
TODO 7: Load testing with k6 or Vegeta
I recommend starting with Vegeta because it's straightforward for HTTP load testing.

Install Vegeta:


bash
go install github.com/tsenart/vegeta@latest
Tasks:


Send 100 requests to /fixedWindow.

Send 500 requests to /slidingLog.

Send 1000 requests to /slidingWindowCounter.

Observe how many requests receive HTTP 200.

Observe how many requests receive HTTP 429.

Check Prometheus metrics after each test.
Example command:
echo "GET http://localhost:3000/fixedWindow" | vegeta attack -duration=10s -rate=20 | vegeta report














