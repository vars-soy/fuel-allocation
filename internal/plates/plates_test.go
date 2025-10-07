package plates

import (
	"slices"
	"testing"
)

func TestPlateNumberSet(t *testing.T) {
	t.Run("compile time check", func(t *testing.T) {
		var _ = PlateNumberSet{}
	})
	t.Run("gets created with values", func(t *testing.T) {
		have := PlateNumberSet{1, 2, 3}
		want := []int{1, 2, 3}

		if !slices.Equal(have, want) {
			t.Errorf("have %v want %v", have, want)
		}
	})
	t.Run("creates string from values", func(t *testing.T) {
		set := PlateNumberSet{1, 2, 3}
		have := set.String()
		want := "1-2-3"

		if have != want {
			t.Errorf("have %q want %q", have, want)
		}
	})
}
