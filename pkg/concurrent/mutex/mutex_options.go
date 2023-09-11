package mutex

import "time"

type Option interface {
	Apply(mutex *mutex)
}

// Expire Option (Sets the lock expire time)
// Use this option to minimize the Dead Lock
type expireOption struct {
	expire time.Duration
}

func (e *expireOption) Apply(mutex *mutex) {
	mutex.expire = e.expire
}

func WithExpire(expire time.Duration) Option {
	return &expireOption{expire: expire}
}

// Waiting time to retry in case of failed lock
// Use this option to avoid active Dead Lock
// You can set a waiting time for the process to retry acquiring the lock and a drift amount that will be added to the waiting time after each retry
// By default the drift time is 0
type waitingTime struct {
	waiting time.Duration
	drift   time.Duration
}

func (w *waitingTime) Apply(mutex *mutex) {
	mutex.waiting = w.waiting
	mutex.drift = w.drift
}

func WithWaiting(duration time.Duration) Option {
	return &waitingTime{waiting: duration,
		drift: 0 * time.Millisecond}
}

func WithWaitingPlusDrift(waiting, drift time.Duration) Option {
	return &waitingTime{waiting: waiting, drift: drift}
}

// Max tries for acquiring lock for a key
// Use this Option to minimize the local busy-check concurrency
// Increasing this value can cause process time-out or active dead lock:
// - Before increasing this verify if the process time-out parameters are greater than maxTries*(waitingTime + (maxTries*drift)) value
// - Longer waiting time have shown to be better than increasing the max tries
type maxTries struct {
	maxTries int
}

func (m *maxTries) Apply(mutex *mutex) {
	mutex.maxTries = m.maxTries
}

func WithMaxTries(amx int) Option {
	return &maxTries{maxTries: amx}
}
