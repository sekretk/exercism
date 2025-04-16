package booking

import "time"

// Schedule returns a time.Time from a string containing a date.
func Schedule(date string) time.Time {
	var layout = "1/2/2006 15:04:05"

	var t, _ = time.Parse(layout, date) // time.Time, error

	return t
}

// HasPassed returns whether a date has passed.
func HasPassed(date string) bool {

	var layout = "January 2, 2006 15:04:05"

	var t, _ = time.Parse(layout, date)

	return time.Now().After(t)
}

// IsAfternoonAppointment returns whether a time is in the afternoon.
func IsAfternoonAppointment(date string) bool {
	var layout = "Monday, January 2, 2006 15:04:05"

	var t, _ = time.Parse(layout, date)

	return t.Hour() >= 12 && t.Hour() <= 18
}

// Description returns a formatted string of the appointment time.
func Description(date string) string {
	//7/25/2019 13:45:00
	var layout = "1/2/2006 15:04:05"

	var t, _ = time.Parse(layout, date)

	return t.Format("You have an appointment on Monday, January 2, 2006, at 15:04.")
}

// AnniversaryDate returns a Time with this year's anniversary.
func AnniversaryDate() time.Time {
	return time.Date(time.Now().Year(), time.September, 15, 0, 0, 0, 0, time.UTC)
}
