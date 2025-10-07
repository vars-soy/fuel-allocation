package esdays

import (
	"time"
)

type SpanishDaysErr string

func (e SpanishDaysErr) Error() string {
	return string(e)
}

const (
	ErrInvalidWeekday = SpanishDaysErr("cannot perform operation: invalid weekday")
)

var nameMap = map[time.Weekday]string{
	time.Sunday:    "Domingo",
	time.Monday:    "Lunes",
	time.Tuesday:   "Martes",
	time.Wednesday: "Miércoles",
	time.Thursday:  "Jueves",
	time.Friday:    "Viernes",
	time.Saturday:  "Sábado",
}

func ToSpanish(day time.Weekday) (string, error) {
	translation, ok := nameMap[day]

	if !ok {
		return "", ErrInvalidWeekday
	}

	return translation, nil
}
