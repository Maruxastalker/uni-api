package bookingutils

import "time"

func PtrDuration(d time.Duration) *time.Duration {
	return &d
}
