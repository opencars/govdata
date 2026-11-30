package govdata

import (
	"encoding/json"
	"testing"
	"time"
)

func TestResourceCreatedTime_UnmarshalJSON(t *testing.T) {
	cases := map[string]time.Time{
		`"2019-11-12 13:00:00"`:        time.Date(2019, 11, 12, 13, 0, 0, 0, time.UTC),
		`"2026-04-30T07:19:30.144902"`: time.Date(2026, 4, 30, 7, 19, 30, 144902000, time.UTC),
		`"2026-04-30T07:19:30"`:        time.Date(2026, 4, 30, 7, 19, 30, 0, time.UTC),
	}

	for in, want := range cases {
		var got ResourceCreatedTime
		if err := json.Unmarshal([]byte(in), &got); err != nil {
			t.Fatalf("%s: %v", in, err)
		}

		if !got.Time.Equal(want) {
			t.Fatalf("%s: got %s, want %s", in, got.Time, want)
		}
	}
}
