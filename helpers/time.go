package helpers

import "time"

func MustParseRFC3339(ts string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, ts)
	if err == nil {
		return t
	}
	t, err = time.Parse(time.RFC3339, ts)
	if err != nil {
		return time.Time{}
	}
	return t
}

func DurationHoursInYear(start, end time.Time, year int) (float64, bool) {
	if start.IsZero() || end.IsZero() {
		return 0, false
	}

	if end.Before(start) {
		start, end = end, start
	}

	var periodStart, periodEnd time.Time
	if year == 0 {
		periodStart = start
		periodEnd = end
	} else {
		periodStart = time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
		periodEnd = time.Date(year+1, 1, 1, 0, 0, 0, 0, time.UTC)
	}

	ovStart := maxTime(start, periodStart)
	ovEnd := minTime(end, periodEnd)
	if !ovEnd.After(ovStart) {
		return 0, false
	}
	dur := ovEnd.Sub(ovStart).Hours()
	return dur, true
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
func maxTime(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}
