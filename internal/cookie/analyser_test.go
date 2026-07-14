package cookie

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func makeEntry(cookie string, ts time.Time) LogEntry {
	return LogEntry{Cookie: cookie, Timestamp: ts}
}

func TestParseDate(t *testing.T) {
	ref := time.Date(2018, 12, 9, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		dateStr string
		want    time.Time
		wantErr bool
	}{
		{
			name:    "valid date",
			dateStr: "2018-12-09",
			want:    ref,
		},
		{
			name:    "invalid format",
			dateStr: "09-12-2018",
			wantErr: true,
		},
		{
			name:    "empty string",
			dateStr: "",
			wantErr: true,
		},
		{
			name:    "invalid date",
			dateStr: "not-a-date",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseDate(tt.dateStr)

			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.True(t, result.Equal(tt.want), "expected %v, got %v", tt.want, result)
		})
	}
}

func TestFilterByDate(t *testing.T) {

	dec7 := time.Date(2018, 12, 7, 0, 0, 0, 0, time.UTC)
	dec8 := time.Date(2018, 12, 8, 0, 0, 0, 0, time.UTC)
	dec9 := time.Date(2018, 12, 9, 0, 0, 0, 0, time.UTC)

	t.Run("returns entries on the target date", func(t *testing.T) {
		entries := []LogEntry{
			makeEntry("C", dec9),
			makeEntry("B", dec9),
			makeEntry("A", dec8),
		}
		result := FilterByDate(entries, dec9)
		assert.Len(t, result, 2)
	})

	t.Run("empty input", func(t *testing.T) {
		result := FilterByDate(nil, dec9)
		assert.Empty(t, result)
	})

	t.Run("no entries match the target date", func(t *testing.T) {
		entries := []LogEntry{
			makeEntry("A", dec8.Add(14*time.Hour)),
			makeEntry("B", dec7.Add(10*time.Hour)),
		}
		result := FilterByDate(entries, dec9)
		assert.Empty(t, result)
	})
}

func TestMostActive(t *testing.T) {
	ts := time.Date(2018, 12, 9, 14, 19, 0, 0, time.UTC)

	t.Run("single most active cookie", func(t *testing.T) {
		entries := []LogEntry{
			makeEntry("A", ts),
			makeEntry("A", ts),
			makeEntry("B", ts),
		}
		result := MostActive(entries)
		assert.Equal(t, []string{"A"}, result)
	})

	t.Run("multiple most active cookies", func(t *testing.T) {
		entries := []LogEntry{
			makeEntry("A", ts),
			makeEntry("B", ts),
			makeEntry("A", ts),
			makeEntry("B", ts),
		}
		result := MostActive(entries)
		assert.Len(t, result, 2)
		assert.Contains(t, result, "A")
		assert.Contains(t, result, "B")
	})

	t.Run("empty input", func(t *testing.T) {
		result := MostActive(nil)
		assert.Empty(t, result)
	})
}

func TestMostActiveForDate(t *testing.T) {
	targetDate := time.Date(2018, 12, 9, 0, 0, 0, 0, time.UTC)

	t.Run("returns the most active cookie for a given day", func(t *testing.T) {
		input := strings.NewReader(
			"cookie,timestamp\n" +
				"AtY0laUfhglK3lC7,2018-12-09T14:19:00+00:00\n" +
				"SAZuXPGUrfbcn5UA,2018-12-09T10:13:00+00:00\n" +
				"AtY0laUfhglK3lC7,2018-12-09T06:19:00+00:00\n" +
				"SAZuXPGUrfbcn5UA,2018-12-08T22:03:00+00:00\n",
		)
		result, err := MostActiveForDate(input, targetDate)
		assert.NoError(t, err)
		assert.Equal(t, []string{"AtY0laUfhglK3lC7"}, result)
	})
}
