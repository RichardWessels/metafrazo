package practice

type Example struct {
	English, Target, Hint string
	Alternatives          []string
}

type Lesson struct {
	Focus    string
	Examples []Example
}

func Generate(language string, history []Attempt) (Attempt, error) {
	lessons := bank[language]
	skills := make([]string, len(lessons))
	for i, l := range lessons {
		skills[i] = l.Focus
	}
	plan := Choose(Assess(history), skills)
	for _, l := range lessons {
		if l.Focus != plan.Focus {
			continue
		}
		// Each set has a baseline, a shorter review, a new context and an extended challenge.
		order := []int{0, 2, 1, 3}
		switch plan.Change {
		case "simpler structure":
			order = []int{1, 0, 2, 3}
		case "extra clause":
			order = []int{3, 2, 0, 1}
		case "new context":
			order = []int{2, 0, 1, 3}
		}
		// History is newest first. Keep the most recent position for each prompt.
		last := make(map[string]int)
		for i := len(history) - 1; i >= 0; i-- {
			last[history[i].English] = i + 1
		}
		best := l.Examples[order[0]]
		for _, n := range order[1:] {
			if last[best.English] == 0 {
				break
			}
			candidate := l.Examples[n]
			if last[candidate.English] == 0 || last[candidate.English] > last[best.English] {
				best = candidate
			}
		}
		if best.English != l.Examples[order[0]].English {
			plan.Reason = "Revisit " + plan.Focus + " in a different situation."
		}
		return Attempt{Language: language, English: best.English, Focus: l.Focus, Reason: plan.Reason}, nil
	}
	return Attempt{}, errMissing
}
