package esdays

import (
	"fmt"
	"testing"
	"time"
)

func TestToSpanish(t *testing.T) {
	t.Run("translates days correctly", func(t *testing.T) {
		translationTests := []struct {
			weekday time.Weekday
			want    string
		}{
			{time.Sunday, "Domingo"},
			{time.Monday, "Lunes"},
			{time.Tuesday, "Martes"},
			{time.Wednesday, "Miércoles"},
			{time.Thursday, "Jueves"},
			{time.Friday, "Viernes"},
			{time.Saturday, "Sábado"},
		}

		for _, tt := range translationTests {
			t.Run(fmt.Sprintf("translation for %s", tt.weekday), func(t *testing.T) {
				have, err := ToSpanish(tt.weekday)
				if err != nil {
					t.Fatalf("have unexpected error %q", err)
				}

				if have != tt.want {
					t.Errorf("incorrect translation: have %q want %q", have, tt.want)
				}
			})
		}
	})
	t.Run("invalid weekday", func(t *testing.T) {
		_, err := ToSpanish(9)

		if err == nil {
			t.Fatalf("want an error but have none")
		}
		if err != ErrInvalidWeekday {
			t.Errorf("have error %q want %q", err, ErrInvalidWeekday)
		}
	})
}
