package store

import (
	"encoding/json"
	"time"

	"github.com/medicine-finder/backend/internal/domain"
)

func unmarshalHours(b []byte, oh *domain.OpeningHours) error {
	return json.Unmarshal(b, oh)
}

// eatLocation is Ethiopian time (EAT, UTC+3). Falls back to a fixed zone if
// the tz database is unavailable.
var eatLocation = func() *time.Location {
	if loc, err := time.LoadLocation("Africa/Addis_Ababa"); err == nil {
		return loc
	}
	return time.FixedZone("EAT", 3*60*60)
}()

var weekdayKey = map[time.Weekday]string{
	time.Monday:    "mon",
	time.Tuesday:   "tue",
	time.Wednesday: "wed",
	time.Thursday:  "thu",
	time.Friday:    "fri",
	time.Saturday:  "sat",
	time.Sunday:    "sun",
}

// IsOpenNow reports whether a pharmacy is open given its weekly hours, in
// Ethiopian local time. Unknown/empty hours report closed=false (treated as
// open-unknown by callers that display it).
func IsOpenNow(oh domain.OpeningHours) bool {
	if len(oh) == 0 {
		return false
	}
	now := time.Now().In(eatLocation)
	day, ok := oh[weekdayKey[now.Weekday()]]
	if !ok || day.Open == "" || day.Close == "" {
		return false
	}
	open, err1 := time.ParseInLocation("15:04", day.Open, eatLocation)
	close, err2 := time.ParseInLocation("15:04", day.Close, eatLocation)
	if err1 != nil || err2 != nil {
		return false
	}
	nowMin := now.Hour()*60 + now.Minute()
	openMin := open.Hour()*60 + open.Minute()
	closeMin := close.Hour()*60 + close.Minute()
	if closeMin <= openMin { // overnight (e.g. 22:00–06:00)
		return nowMin >= openMin || nowMin < closeMin
	}
	return nowMin >= openMin && nowMin < closeMin
}
