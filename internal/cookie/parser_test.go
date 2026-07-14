package cookie

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseLine(t *testing.T) {
	ref, err := time.Parse(time.RFC3339, "2018-12-09T14:19:00+00:00")
	require.NoError(t, err)

	tests := []struct {
		name    string
		line    string
		want    LogEntry
		wantErr error
	}{
		{
			name: "valid line",
			line: "AtY0laUfhglK3lC7,2018-12-09T14:19:00+00:00",
			want: LogEntry{Cookie: "AtY0laUfhglK3lC7", Timestamp: ref.UTC()},
		},
		{
			name: "whitespace is trimmed",
			line: "  AtY0laUfhglK3lC7 ,  2018-12-09T14:19:00+00:00  ",
			want: LogEntry{Cookie: "AtY0laUfhglK3lC7", Timestamp: ref.UTC()},
		},
		{
			name:    "too few fields",
			line:    "AtY0laUfhglK3lC7",
			wantErr: ErrInvalidFormat,
		},
		{
			name:    "too many fields",
			line:    "AtY0laUfhglK3lC7,2018-12-09T14:19:00+00:00,extra",
			wantErr: ErrInvalidFormat,
		},
		{
			name:    "empty cookie",
			line:    ",2018-12-09T14:19:00+00:00",
			wantErr: ErrEmptyCookie,
		},
		{
			name:    "whitespace-only cookie",
			line:    "  ,2018-12-09T14:19:00+00:00",
			wantErr: ErrEmptyCookie,
		},
		{
			name:    "invalid timestamp",
			line:    "cookie,not-a-timestamp",
			wantErr: ErrBadTimestamp,
		},
		{
			name:    "empty line",
			line:    "",
			wantErr: ErrInvalidFormat,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseLine(tt.line)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want.Cookie, got.Cookie)
			assert.True(t, got.Timestamp.Equal(tt.want.Timestamp), "timestamp mismatch")
		})
	}
}

func TestReadEntries(t *testing.T) {
	ref1, _ := time.Parse(time.RFC3339, "2018-12-09T14:19:00+00:00")
	ref2, _ := time.Parse(time.RFC3339, "2018-12-09T10:13:00+00:00")

	t.Run("reads valid entries and skips header", func(t *testing.T) {
		input := strings.NewReader(
			"cookie,timestamp\n" +
				"AtY0laUfhglK3lC7,2018-12-09T14:19:00+00:00\n" +
				"SAZuXPGUrfbcn5UA,2018-12-09T10:13:00+00:00\n",
		)

		entries, err := ReadEntries(input)
		assert.NoError(t, err)
		require.Len(t, entries, 2)

		assert.Equal(t, "AtY0laUfhglK3lC7", entries[0].Cookie)
		assert.True(t, entries[0].Timestamp.Equal(ref1.UTC()))
		assert.Equal(t, "SAZuXPGUrfbcn5UA", entries[1].Cookie)
		assert.True(t, entries[1].Timestamp.Equal(ref2.UTC()))
	})

	t.Run("skips malformed lines", func(t *testing.T) {
		input := strings.NewReader(
			"cookie,timestamp\n" +
				"AtY0laUfhglK3lC7,2018-12-09T14:19:00+00:00\n" +
				"bad-line\n" +
				",2018-12-09T10:13:00+00:00\n" +
				"good,not-a-timestamp\n" +
				"SAZuXPGUrfbcn5UA,2018-12-09T10:13:00+00:00\n",
		)

		entries, err := ReadEntries(input)
		assert.NoError(t, err)
		assert.Len(t, entries, 2)
	})
}
