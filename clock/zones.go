package clock

import "time"

// Zone is a time zone, with the present rules for summer time.
type Zone struct {
	Name     string
	Standard int // minutes ahead of UTC, without summer time
	Summer   Summer
}

// Summer says when the clocks are an hour ahead.
type Summer uint8

const (
	Never     Summer = iota
	America          // from the 2nd Sunday in March to the 1st in November, 2:00
	Europe           // from the last Sunday in March to the last in October, 1:00 UTC
	Australia        // from the 1st Sunday in October to the 1st in April, 2:00 standard time
	Zealand          // from the last Sunday in September to the 1st in April, 2:00 standard time
)

// Zones are the ones to choose from, from west to east.
var Zones = [...]Zone{
	{"Honolulu", -600, Never},
	{"Anchorage", -540, America},
	{"Los Angeles", -480, America},
	{"Phoenix", -420, Never},
	{"Denver", -420, America},
	{"Mexico City", -360, Never},
	{"Chicago", -360, America},
	{"Bogota", -300, Never},
	{"New York", -300, America},
	{"Halifax", -240, America},
	{"St. John's", -210, America},
	{"São Paulo", -180, Never},
	{"UTC", 0, Never},
	{"London", 0, Europe},
	{"Lagos", 60, Never},
	{"Berlin, Paris", 60, Europe},
	{"Johannesburg", 120, Never},
	{"Athens, Helsinki", 120, Europe},
	{"Istanbul, Nairobi", 180, Never},
	{"Dubai", 240, Never},
	{"Karachi", 300, Never},
	{"India", 330, Never},
	{"Kathmandu", 345, Never},
	{"Dhaka", 360, Never},
	{"Bangkok, Jakarta", 420, Never},
	{"China, Singapore", 480, Never},
	{"Perth", 480, Never},
	{"Tokyo, Seoul", 540, Never},
	{"Adelaide", 570, Australia},
	{"Brisbane", 600, Never},
	{"Sydney", 600, Australia},
	{"Auckland", 720, Zealand},
}

// Offset is how many minutes the zone is ahead of UTC at a time.
func (z *Zone) Offset(utc time.Time) int {
	year := utc.Add(minutes(z.Standard)).Year()
	// at is a moment on a Sunday, in minutes after midnight in standard time.
	at := func(m time.Month, n, minute int) time.Time {
		return sunday(year, m, n).Add(minutes(minute - z.Standard))
	}
	summer := false
	switch z.Summer {
	case America: // ends at 2:00 in summer time
		summer = !utc.Before(at(time.March, 2, 120)) && utc.Before(at(time.November, 1, 60))
	case Europe:
		summer = !utc.Before(at(time.March, -1, 60+z.Standard)) && utc.Before(at(time.October, -1, 60+z.Standard))
	case Australia:
		summer = utc.Before(at(time.April, 1, 120)) || !utc.Before(at(time.October, 1, 120))
	case Zealand:
		summer = utc.Before(at(time.April, 1, 120)) || !utc.Before(at(time.September, -1, 120))
	}
	if summer {
		return z.Standard + 60
	}
	return z.Standard
}

// sunday is the nth Sunday of a month, or the last one for -1, at midnight.
func sunday(year int, m time.Month, n int) time.Time {
	if n < 0 {
		last := time.Date(year, m+1, 0, 0, 0, 0, 0, time.UTC)
		return last.AddDate(0, 0, -int(last.Weekday()))
	}
	first := time.Date(year, m, 1, 0, 0, 0, 0, time.UTC)
	return first.AddDate(0, 0, (7-int(first.Weekday()))%7+7*(n-1))
}
