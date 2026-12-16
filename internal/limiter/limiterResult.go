package limiter

type LimiterResult struct{
	Allowed    bool
	RetryAfter int64
	Remaining  int64
	Limit      int64
}