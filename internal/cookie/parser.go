package cookie

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
	"time"
)

type LogEntry struct {
	Cookie    string
	Timestamp time.Time
}

var (
	ErrInvalidFormat = errors.New("invalid cookie log format")
	ErrEmptyCookie   = errors.New("empty cookie field")
	ErrBadTimestamp  = errors.New("invalid timestamp")
)

func ParseLine(line string) (LogEntry, error) {
	fields := strings.Split(line, ",")
	if len(fields) != 2 {
		return LogEntry{}, fmt.Errorf("%w", ErrInvalidFormat)
	}

	cookieName := strings.TrimSpace(fields[0])
	if cookieName == "" {
		return LogEntry{}, fmt.Errorf("%w", ErrEmptyCookie)
	}

	ts, err := time.Parse(time.RFC3339, strings.TrimSpace(fields[1]))
	if err != nil {
		return LogEntry{}, fmt.Errorf("%v: %w", err, ErrBadTimestamp)
	}

	return LogEntry{Cookie: cookieName, Timestamp: ts.UTC()}, nil
}

func ReadEntries(r io.Reader) ([]LogEntry, error) {
	var entries []LogEntry

	scanner := bufio.NewScanner(r)
	lineNum := 0

	for scanner.Scan() {
		line := scanner.Text()
		lineNum++

		if lineNum == 1 && strings.EqualFold(strings.TrimSpace(line), "cookie,timestamp") {
			continue
		}

		entry, err := ParseLine(line)
		if err != nil {
			log.Printf("warning: skipping line %d: %v", lineNum, err)
			continue
		}

		entries = append(entries, entry)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading log: %w", err)
	}

	return entries, nil
}
