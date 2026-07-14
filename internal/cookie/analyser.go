package cookie

import (
	"fmt"
	"io"
	"time"
)

func ParseDate(dateStr string) (time.Time, error) {
	date, err := time.Parse(time.DateOnly, dateStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date %q, expected YYYY-MM-DD: %w", dateStr, err)
	}
	return date, nil
}

func FilterByDate(entries []LogEntry, date time.Time) []LogEntry {
	var filtered []LogEntry

	for _, entry := range entries {
		if sameDay(entry.Timestamp, date) {
			filtered = append(filtered, entry)
			continue
		}

		if entry.Timestamp.Before(date) {
			break // As entries are sorted by most recent timestamp we can exit as soon as we encounter a cookie with date older than our target
		}
	}
	return filtered
}

func MostActive(entries []LogEntry) []string {
	counts := make(map[string]int)
	maxCount := 0

	for _, entry := range entries {
		counts[entry.Cookie]++
		if counts[entry.Cookie] > maxCount {
			maxCount = counts[entry.Cookie]
		}
	}

	var mostActive []string
	for cookieName, count := range counts {
		if count == maxCount {
			mostActive = append(mostActive, cookieName)
		}
	}
	return mostActive
}

func MostActiveForDate(r io.Reader, date time.Time) ([]string, error) {
	entries, err := ReadEntries(r)
	if err != nil {
		return nil, fmt.Errorf("reading entries: %w", err)
	}

	filtered := FilterByDate(entries, date)
	return MostActive(filtered), nil
}

func sameDay(t1, t2 time.Time) bool {
	y1, m1, d1 := t1.Date()
	y2, m2, d2 := t2.Date()

	return y1 == y2 && m1 == m2 && d1 == d2
}
