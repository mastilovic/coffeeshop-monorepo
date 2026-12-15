package retention

import (
	"testing"
	"time"
)

func TestSummarizeQuietPeriods_TuesdayMorningIsQuietest(t *testing.T) {
	loc, err := time.LoadLocation(DefaultTimezone)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 2, 18, 0, 0, 0, loc) // Wednesday
	tuesday := time.Date(2026, 12, 1, 8, 0, 0, 0, loc)
	instants := []time.Time{tuesday}
	otherMornings := []time.Time{
		time.Date(2026, 11, 30, 8, 0, 0, 0, loc), // Monday
		time.Date(2026, 11, 25, 8, 0, 0, 0, loc), // Wednesday
		time.Date(2026, 11, 26, 8, 0, 0, 0, loc), // Thursday
		time.Date(2026, 11, 27, 8, 0, 0, 0, loc), // Friday
		time.Date(2026, 11, 28, 8, 0, 0, 0, loc), // Saturday
		time.Date(2026, 11, 29, 8, 0, 0, 0, loc), // Sunday
	}
	for _, morning := range otherMornings {
		for i := 0; i < 4; i++ {
			instants = append(instants, morning)
		}
	}

	summary := SummarizeQuietPeriods(instants, now)
	if summary.InsufficientData {
		t.Fatalf("expected sufficient data, total=%d", summary.TotalEvents)
	}
	if len(summary.Quietest) != 1 || summary.Quietest[0].Weekday != "Tuesday" || summary.Quietest[0].Daypart != DaypartMorning {
		t.Fatalf("quietest = %#v", summary.Quietest)
	}
}

func TestSummarizeQuietPeriods_EmptyIsInsufficient(t *testing.T) {
	summary := SummarizeQuietPeriods(nil, time.Now())
	if !summary.InsufficientData {
		t.Fatal("expected insufficient data")
	}
	if len(summary.Quietest) != 0 || len(summary.Slots) != 0 {
		t.Fatalf("expected empty quiet summary, got %#v", summary)
	}
}
