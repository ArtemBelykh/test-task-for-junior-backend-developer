package task

import "time"

// тип периодичности задачим
type RecurrenceType string

const (
	RecurrenceDaily         RecurrenceType = "daily"
	RecurrenceMonthly       RecurrenceType = "monthly"
	RecurrenceSpecificDates RecurrenceType = "specific_dates"
	RecurrenceEvenOdd       RecurrenceType = "even_odd"
)

func (t RecurrenceType) Valid() bool {
	switch t {
	case RecurrenceDaily, RecurrenceMonthly, RecurrenceSpecificDates, RecurrenceEvenOdd:
		return true
	default:
		return false
	}
}

type Recurrence struct {
	Type RecurrenceType

	IntervalDays int
	StartDate    time.Time

	DayOfMonth int

	SpecificDates []time.Time

	Parity string
}

// MatchesDate возвращает true, если задача с данной периодичностью
// должна быть показана на указанную дату.
func (r *Recurrence) MatchesDate(date time.Time) bool {
	// Работаем только с датой (без времени), всё в UTC
	d := date.UTC().Truncate(24 * time.Hour)

	switch r.Type {
	case RecurrenceDaily:
		start := r.StartDate.UTC().Truncate(24 * time.Hour)
		if d.Before(start) {
			return false
		}
		// Количество дней между датой и стартом
		diffDays := int(d.Sub(start).Hours() / 24)
		// Попадает в интервал если разница кратна интервалу
		return diffDays%r.IntervalDays == 0

	case RecurrenceMonthly:
		return d.Day() == r.DayOfMonth

	case RecurrenceSpecificDates:
		for _, sd := range r.SpecificDates {
			if sd.UTC().Truncate(24 * time.Hour).Equal(d) {
				return true
			}
		}
		return false

	case RecurrenceEvenOdd:
		day := d.Day()
		if r.Parity == "even" {
			return day%2 == 0
		}
		return day%2 != 0
	}

	return false
}
