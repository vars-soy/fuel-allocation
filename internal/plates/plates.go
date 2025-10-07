package plates

import (
	"strconv"
	"strings"
)

type PlateNumberSet []int

func (p *PlateNumberSet) String() string {
	if len(*p) == 0 {
		return ""
	}

	var sb strings.Builder
	for i, v := range *p {
		sb.WriteString(strconv.Itoa(v))
		if i+1 < len(*p) {
			sb.WriteString("-")
		}
	}
	return sb.String()
}
