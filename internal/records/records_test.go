package records

import (
	"reflect"
	"testing"
	"time"
)

type FakeClock struct {
	CurrentDate time.Time
}

func (fc *FakeClock) Now() time.Time {
	return fc.CurrentDate
}

func TestRecords(t *testing.T) {
	t.Run("format string correctly", func(t *testing.T) {
		records := Records{
			{plateNumberSets[0], time.Monday},
			{plateNumberSets[1], time.Tuesday},
			{plateNumberSets[2], time.Wednesday},
			{plateNumberSets[3], time.Thursday},
			{plateNumberSets[4], time.Friday},
			{plateNumberSets[0], time.Saturday},
		}
		have := records.String()
		want := `Lunes: 1-2-5-7
Martes: 3-4-8-9
Miércoles: 2-5-6-0
Jueves: 1-3-7-8
Viernes: 4-6-9-0
Sábado: 1-2-5-7`

		if have != want {
			t.Errorf("have %s want %s", have, want)
		}
	})
}

func TestGenerateRecords(t *testing.T) {
	assertRecords := func(t testing.TB, have, want Records) {
		if !reflect.DeepEqual(have, want) {
			t.Errorf("have %v want %v", have, want)
		}
	}

	t.Run("generate records with the correct length", func(t *testing.T) {
		fc := &FakeClock{time.Now()}
		have := len(GenerateRecords(0, fc))

		if have != recordCount {
			t.Errorf("have length %d want %d", have, recordCount)
		}
	})
	t.Run("generate records with correct weekdays and number sets", func(t *testing.T) {
		startIndex := 0

		// October 3, 2025 - Friday
		startDate := time.Date(2025, time.October, 3, 12, 0, 0, 0, time.UTC)
		fc := &FakeClock{startDate}

		have := GenerateRecords(startIndex, fc)
		want := Records{
			{plateNumberSets[1], time.Saturday},
			{plateNumberSets[2], time.Monday},
			{plateNumberSets[3], time.Tuesday},
			{plateNumberSets[4], time.Wednesday},
			{plateNumberSets[0], time.Thursday},
			{plateNumberSets[1], time.Friday},
		}

		assertRecords(t, have, want)
	})
}

func TestCalcStartDate(t *testing.T) {
	t.Run("get start date", func(t *testing.T) {
		// October 3, 2025 - Friday
		startDate := time.Date(2025, time.October, 3, 12, 0, 0, 0, time.UTC)
		have := calcStartDate(startDate)
		want := startDate

		assertDate(t, have, want)
	})
	t.Run("get previous Saturday is provided date is a Sunday", func(t *testing.T) {
		// October 5, 2025 - Sunday
		startDate := time.Date(2025, time.October, 5, 12, 0, 0, 0, time.UTC)
		have := calcStartDate(startDate)
		// October 4, 2025 - Saturday
		want := time.Date(2025, time.October, 4, 12, 0, 0, 0, time.UTC)

		assertWeekday(t, have.Weekday(), time.Saturday)
		assertDate(t, have, want)
	})
	t.Run("get previous date if time contraint is met", func(t *testing.T) {
		// October 3, 2025 - 06:00
		date := time.Date(2025, time.October, 3, 6, 0, 0, 0, time.UTC)
		have := calcStartDate(date)
		// October 2, 2025
		want := time.Date(2025, time.October, 2, 6, 0, 0, 0, time.UTC)

		assertDate(t, have, want)
	})
	t.Run("ignore time constraint if Sunday rule is met", func(t *testing.T) {
		// October 5, 2025 - Sunday (06:00)
		startDate := time.Date(2025, time.October, 5, 6, 0, 0, 0, time.UTC)
		have := calcStartDate(startDate)
		// October 4, 2025 - Saturday
		want := time.Date(2025, time.October, 4, 6, 0, 0, 0, time.UTC)

		assertWeekday(t, have.Weekday(), time.Saturday)
		assertDate(t, have, want)
	})
}

func TestGetRecordDate(t *testing.T) {
	t.Run("get next date", func(t *testing.T) {
		// October 3, 2025 - Friday
		startDate := time.Date(2025, time.October, 3, 12, 0, 0, 0, time.UTC)
		have := getRecordDate(startDate)
		want := startDate.AddDate(0, 0, 1)

		if !have.Equal(want) {
			t.Errorf("have %v want %v", have, want)
		}
	})
	t.Run("get next Monday if date is Saturday", func(t *testing.T) {
		// October 4, 2025 - Saturday
		startDate := time.Date(2025, time.October, 4, 12, 0, 0, 0, time.UTC)
		have := getRecordDate(startDate)
		// October 6, 2025 – Monday
		want := time.Date(2025, time.October, 6, 12, 0, 0, 0, time.UTC)

		if have.Weekday() != time.Monday {
			t.Errorf("weekday is not Monday, have %v", have.Weekday())
		}
		if !have.Equal(want) {
			t.Errorf("have %v want %v", have, want)
		}
	})
}

func assertWeekday(t testing.TB, have, want time.Weekday) {
	t.Helper()
	if have != want {
		t.Errorf("have weekday %s want %s", have, want)
	}
}

func assertDate(t testing.TB, have, want time.Time) {
	t.Helper()
	if !have.Equal(want) {
		t.Errorf("have %v want %v", have, want)
	}
}
