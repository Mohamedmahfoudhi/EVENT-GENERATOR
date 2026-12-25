package i18n

import (
	"fmt"
	"time"
)

// Month names as they are used in Tunisia.
var months = map[string][12]string{
	"en": {"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
	"fr": {"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"},
	"ar": {"جانفي", "فيفري", "مارس", "أفريل", "ماي", "جوان", "جويلية", "أوت", "سبتمبر", "أكتوبر", "نوفمبر", "ديسمبر"},
}

// Period writes the dates of an event in the clock of the event, for example "18 mars 2027, 09:00 – 17:00".
func Period(start, end time.Time, timeZone, locale string) string {
	zone, err := time.LoadLocation(timeZone)
	if err != nil {
		zone = time.UTC
	}
	start, end = start.In(zone), end.In(zone)
	day := func(t time.Time) string {
		return fmt.Sprintf("%d %s %d", t.Day(), months[locale][t.Month()-1], t.Year())
	}
	if start.Format(time.DateOnly) == end.Format(time.DateOnly) {
		return fmt.Sprintf("%s, %s – %s", day(start), start.Format("15:04"), end.Format("15:04"))
	}
	return fmt.Sprintf("%s, %s – %s, %s", day(start), start.Format("15:04"), day(end), end.Format("15:04"))
}
