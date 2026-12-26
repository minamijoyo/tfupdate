package release

import (
	"fmt"
	"regexp"
	"strconv"
	"time"
)

// minReleaseAgeDaysRegexp is a regular expression for a minimum release age
// in days such as 7d.
var minReleaseAgeDaysRegexp = regexp.MustCompile(`^([0-9]+)d$`)

// maxMinReleaseAgeDays is the maximum number of days which can be represented
// as time.Duration.
const maxMinReleaseAgeDays = int64(1<<63-1) / int64(24*time.Hour)

// ParseMinReleaseAge parses a minimum release age string.
// It accepts a day format like "7d" in addition to the Go duration format
// like "72h" or "30m". An empty string is parsed as 0, which means disabled.
// A negative value is not allowed.
func ParseMinReleaseAge(s string) (time.Duration, error) {
	if s == "" {
		return 0, nil
	}

	if m := minReleaseAgeDaysRegexp.FindStringSubmatch(s); m != nil {
		days, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil || days > maxMinReleaseAgeDays {
			return 0, fmt.Errorf("failed to parse minimum release age: %s is out of range", s)
		}
		return time.Duration(days) * 24 * time.Hour, nil
	}

	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("failed to parse minimum release age: %s is not a valid duration such as 7d or 24h", s)
	}

	if d < 0 {
		return 0, fmt.Errorf("failed to parse minimum release age: %s must not be negative", s)
	}

	return d, nil
}
