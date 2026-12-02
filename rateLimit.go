package cloud_storage

import (
	"time"
)

type (
	RateLimit struct {
		retryTimes int
		retryLastTime time.Time
		httpRetryTimes int
		retryTimesMax int
	}
)

func (limit *RateLimit) setRetryTimes(retryTimes int) {
	limit.retryTimes = retryTimes
}

func (limit *RateLimit) setRetryLastTime(retryLastTime time.Time) {
	limit.retryLastTime = retryLastTime
}

func (limit *RateLimit) setHttpRetryTimes(httpRetryTimes int) {
	limit.httpRetryTimes = httpRetryTimes
}

func (limit *RateLimit) setRetryTimesMax(retryTimesMax int) {
	limit.retryTimesMax = retryTimesMax
}

func (limit *RateLimit) incRetryTimes() {
	limit.retryTimes++
}

func (limit *RateLimit) resetRetryTimes() {
	limit.retryTimes = 0
}
func (limit *RateLimit) getHttpRetryTimes() int{
	return limit.httpRetryTimes
}

func (limit *RateLimit) checkLimit() bool {
	if limit.retryTimesMax > 0 {
		if time.Now().Sub(limit.retryLastTime) > time.Second {
			limit.resetRetryTimes()
			limit.retryLastTime = time.Now()
		}else if limit.retryTimes > limit.retryTimesMax {
				return true
		}
	}
	return false
}