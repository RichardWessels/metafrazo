package practice

type Plan struct {
	Focus, Change, Familiar, Reason string
}

func Choose(assessment []Observation) Plan {
	for _, o := range assessment {
		if o.Mistakes >= 2 && o.Since > 0 && o.Mistakes > o.Successes {
			return Plan{o.Focus, "simpler structure", "everyday vocabulary", "A shorter sentence gives you another try at a pattern you’ve missed twice."}
		}
	}
	if len(assessment) == 0 {
		return newPattern()
	}
	o := assessment[len(assessment)-1]
	if o.Since < 3 && o.Successes+o.Mistakes < 2 {
		return newPattern()
	}
	if o.Successes >= 2 && o.Mistakes == 0 {
		return Plan{o.Focus, "extra clause", "familiar grammar", "You’ve used this pattern correctly twice. Try it with an extra clause."}
	}
	if o.Successes == 0 && o.Mistakes == 0 {
		return Plan{o.Focus, "new context", "familiar grammar", "Try " + o.Focus + " in a different situation."}
	}
	if o.Successes == 0 {
		return Plan{o.Focus, "simpler structure", "everyday vocabulary", "Try this pattern again in a shorter sentence."}
	}
	return Plan{o.Focus, "new context", "familiar grammar", "Use a pattern you got right in a different situation."}
}

func newPattern() Plan {
	return Plan{Change: "new pattern", Familiar: "everyday vocabulary", Reason: "Practise a new pattern in an everyday situation."}
}
