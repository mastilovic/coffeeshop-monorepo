package retention

import "time"

// Dayparts match the v1 quiet-period buckets in Europe/Belgrade local time.
// Morning is [06, 11), midday [11, 14), afternoon [14, 17), evening [17, 22).
const (
	DaypartMorning   = "morning"
	DaypartMidday    = "midday"
	DaypartAfternoon = "afternoon"
	DaypartEvening   = "evening"
)

var weekdays = []time.Weekday{
	time.Monday,
	time.Tuesday,
	time.Wednesday,
	time.Thursday,
	time.Friday,
	time.Saturday,
	time.Sunday,
}

var dayparts = []string{DaypartMorning, DaypartMidday, DaypartAfternoon, DaypartEvening}

// QuietSlot is one weekday × daypart count.
type QuietSlot struct {
	Weekday string `json:"weekday"`
	Daypart string `json:"daypart"`
	Count   int    `json:"count"`
}

// QuietSummary is the quiet-period block returned with dashboard analytics.
type QuietSummary struct {
	WindowDays       int         `json:"windowDays"`
	TotalEvents      int         `json:"totalEvents"`
	InsufficientData bool        `json:"insufficientData"`
	Slots            []QuietSlot `json:"slots"`
	Quietest         []QuietSlot `json:"quietest"`
}

func EmptyQuietSummary() QuietSummary {
	return QuietSummary{
		WindowDays:       QuietWindowDays,
		TotalEvents:      0,
		InsufficientData: true,
		Slots:            []QuietSlot{},
		Quietest:         []QuietSlot{},
	}
}

// SummarizeQuietPeriods buckets stamp event instants and names the quietest slots.
// Events outside the four dayparts are ignored. When fewer than QuietMinEvents fall
// in the window, the summary is flagged insufficient and quietest is left empty if
// there is no activity at all.
func SummarizeQuietPeriods(instants []time.Time, now time.Time) QuietSummary {
	loc, err := time.LoadLocation(DefaultTimezone)
	if err != nil {
		loc = time.UTC
	}
	windowStart := now.In(loc).AddDate(0, 0, -QuietWindowDays)
	counts := map[string]int{}
	for _, weekday := range weekdays {
		for _, part := range dayparts {
			counts[slotKey(weekday.String(), part)] = 0
		}
	}
	total := 0
	for _, instant := range instants {
		local := instant.In(loc)
		if local.Before(windowStart) || local.After(now.In(loc)) {
			continue
		}
		part, ok := daypartForHour(local.Hour())
		if !ok {
			continue
		}
		counts[slotKey(local.Weekday().String(), part)]++
		total++
	}

	slots := make([]QuietSlot, 0, len(weekdays)*len(dayparts))
	for _, weekday := range weekdays {
		for _, part := range dayparts {
			slots = append(slots, QuietSlot{
				Weekday: weekday.String(),
				Daypart: part,
				Count:   counts[slotKey(weekday.String(), part)],
			})
		}
	}

	summary := QuietSummary{
		WindowDays:       QuietWindowDays,
		TotalEvents:      total,
		InsufficientData: total < QuietMinEvents,
		Slots:            slots,
		Quietest:         []QuietSlot{},
	}
	if total == 0 {
		summary.Slots = []QuietSlot{}
		return summary
	}
	summary.Quietest = quietestSlots(slots, summary.InsufficientData)
	return summary
}

func quietestSlots(slots []QuietSlot, insufficient bool) []QuietSlot {
	min := -1
	for _, slot := range slots {
		if !insufficient && slot.Count == 0 {
			continue
		}
		if min < 0 || slot.Count < min {
			min = slot.Count
		}
	}
	if min < 0 {
		return []QuietSlot{}
	}
	out := []QuietSlot{}
	for _, slot := range slots {
		if slot.Count == min && (insufficient || slot.Count > 0) {
			out = append(out, slot)
		}
	}
	return out
}

func daypartForHour(hour int) (string, bool) {
	switch {
	case hour >= 6 && hour < 11:
		return DaypartMorning, true
	case hour >= 11 && hour < 14:
		return DaypartMidday, true
	case hour >= 14 && hour < 17:
		return DaypartAfternoon, true
	case hour >= 17 && hour < 22:
		return DaypartEvening, true
	default:
		return "", false
	}
}

func slotKey(weekday, daypart string) string {
	return weekday + "|" + daypart
}

// MergeQuietSummaries sums per-shop slot counts into one scoped summary.
func MergeQuietSummaries(parts []QuietSummary) QuietSummary {
	if len(parts) == 0 {
		return EmptyQuietSummary()
	}
	counts := map[string]int{}
	total := 0
	for _, part := range parts {
		total += part.TotalEvents
		for _, slot := range part.Slots {
			counts[slotKey(slot.Weekday, slot.Daypart)] += slot.Count
		}
	}
	slots := make([]QuietSlot, 0, len(weekdays)*len(dayparts))
	for _, weekday := range weekdays {
		for _, daypart := range dayparts {
			slots = append(slots, QuietSlot{
				Weekday: weekday.String(),
				Daypart: daypart,
				Count:   counts[slotKey(weekday.String(), daypart)],
			})
		}
	}
	summary := QuietSummary{
		WindowDays:       QuietWindowDays,
		TotalEvents:      total,
		InsufficientData: total < QuietMinEvents,
		Slots:            slots,
		Quietest:         []QuietSlot{},
	}
	if total == 0 {
		summary.Slots = []QuietSlot{}
		return summary
	}
	summary.Quietest = quietestSlots(slots, summary.InsufficientData)
	return summary
}
