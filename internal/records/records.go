package records

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/charmbracelet/huh"
	"github.com/vars-soy/fuel-allocation/internal/esdays"
	"github.com/vars-soy/fuel-allocation/internal/plates"
)

type Clock interface {
	Now() time.Time
}

type Record struct {
	PlateNumberSet plates.PlateNumberSet
	Weekday        time.Weekday
}

const recordCount int = 6

type Records [recordCount]Record

func (r *Records) String() string {
	var sb strings.Builder
	for i, v := range r {
		day, err := esdays.ToSpanish(v.Weekday)
		if err != nil {
			log.Fatal(err)
		}
		sb.WriteString(fmt.Sprintf("%s: %s", day, &v.PlateNumberSet))
		if i+1 < len(r) {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}

var plateNumberSets = [5]plates.PlateNumberSet{
	{1, 2, 5, 7},
	{3, 4, 8, 9},
	{2, 5, 6, 0},
	{1, 3, 7, 8},
	{4, 6, 9, 0},
}

var PlateNumberSetOptions = []huh.Option[int]{
	huh.NewOption(plateNumberSets[0].String(), 0),
	huh.NewOption(plateNumberSets[1].String(), 1),
	huh.NewOption(plateNumberSets[2].String(), 2),
	huh.NewOption(plateNumberSets[3].String(), 3),
	huh.NewOption(plateNumberSets[4].String(), 4),
}

func GenerateRecords(
	currentPlatesIndex int,
	c Clock,
) Records {
	if len(plateNumberSets) == 0 {
		return Records{}
	}

	date := calcStartDate(c.Now())
	records := Records{}
	for i := range recordCount {
		plateSetIndex := (currentPlatesIndex + 1 + i) % len(plateNumberSets)
		date = getRecordDate(date)
		records[i] = Record{
			plateNumberSets[plateSetIndex],
			date.Weekday(),
		}
	}
	return records
}

func calcStartDate(date time.Time) time.Time {
	timeConstraint := time.Date(date.Year(), date.Month(), date.Day(), 6, 30, 0, 0, date.Location())

	if date.Weekday() == time.Sunday || date.Before(timeConstraint) {
		date = date.AddDate(0, 0, -1)
	}

	return date
}

func getRecordDate(date time.Time) time.Time {
	daysToAdd := 1
	if date.Weekday() == time.Saturday {
		daysToAdd = 2
	}
	return date.AddDate(0, 0, daysToAdd)
}
