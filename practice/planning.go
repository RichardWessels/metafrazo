package practice

type Plan struct {
	Focus, Change, Familiar, Reason string
}

func Choose(assessment []Observation, skills []string) Plan {
	seen := map[string]bool{}
	for _, o := range assessment {
		seen[o.Focus] = true
		if o.Mistakes >= 2 && o.Since > 0 && o.Mistakes > o.Successes {
			return Plan{o.Focus, "simpler structure", "everyday vocabulary", "A shorter sentence gives you another try at a pattern you’ve missed twice."}
		}
	}
	for _, skill := range skills {
		if !seen[skill] {
			return Plan{skill, "new pattern", "everyday vocabulary", "Practise " + skill + " in an everyday situation."}
		}
	}
	for i := len(assessment) - 1; i >= 0; i-- {
		o := assessment[i]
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
	return Plan{}
}
