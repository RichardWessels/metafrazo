package practice

import "testing"

func TestChoose(t *testing.T) {
	for _, tc := range []struct {
		observation Observation
		change      string
	}{
		{Observation{Focus: "mit", Mistakes: 2, Since: 1}, "simpler structure"},
		{Observation{Focus: "mit", Successes: 1}, "new context"},
		{Observation{Focus: "mit", Successes: 2}, "extra clause"},
	} {
		plan := Choose([]Observation{tc.observation}, []string{"mit"})
		if plan.Change != tc.change {
			t.Errorf("got %v", plan)
		}
	}
}
