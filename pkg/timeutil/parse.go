package timeutil

import (
	"errors"
	"time"
)

// GetSleepDuration parses the sleep duration string and returns a time.Duration
// ensures interval is greater than 10 seconds.
func GetSleepDuration(interval string) (time.Duration, error) {
	d, err := time.ParseDuration(interval)
	if err != nil {
		return 0, err
	}

	if d <= 10*time.Second {
		return 0, errors.New("interval must be greater than 10 seconds")
	}

	return d, nil
}