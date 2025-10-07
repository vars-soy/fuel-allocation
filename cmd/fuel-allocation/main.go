package main

import (
	"fmt"
	"time"

	"github.com/charmbracelet/huh"
	"github.com/vars-soy/fuel-allocation/internal/records"
)

type Clock struct{}

func (Clock) Now() time.Time {
	return time.Now()
}

func main() {
	var plateNumberSetIndex int
	huh.NewSelect[int]().
		Value(&plateNumberSetIndex).
		Title("Select the current plate number set:").
		Options(records.PlateNumberSetOptions...).
		Run()

	records := records.GenerateRecords(plateNumberSetIndex, &Clock{})

	fmt.Println(records.String())
}
