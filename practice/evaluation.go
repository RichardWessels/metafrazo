package practice

import (
	"errors"
	"strings"
)

var errMissing = errors.New("no matching mock exercise")

func normalize(s string) string {
	s = strings.ReplaceAll(strings.ToLower(s), "’", "'")
	s = strings.ReplaceAll(s, ",", "")
	return strings.TrimRight(strings.Join(strings.Fields(s), " "), ".!? ")
}

func Evaluate(a Attempt) (Attempt, error) {
	for _, l := range bank[a.Language] {
		for _, e := range l.Examples {
			if e.English != a.English {
				continue
			}
			a.Suggestion = e.Target
			a.Verdict = "Revise"
			a.Topic = l.Focus
			a.Feedback = e.Hint
			if l.Focus == "the dative after mit" && a.English == "I'm going to the market with my sister." && normalize(a.Answer) == "meine schwester begleitet mich zum markt" {
				a.Verdict = "Correct"
				a.Topic = ""
				a.Feedback = "This expresses the same idea with begleiten. You’ll get another chance to practise mit."
				return a, nil
			}
			a.Used = normalize(a.Answer) == normalize(e.Target)
			for _, alt := range e.Alternatives {
				if normalize(a.Answer) == normalize(alt) {
					a.Used = true
				}
			}
			if a.Used {
				a.Verdict = "Correct"
				a.Topic = ""
				a.Feedback = "Your translation sounds natural and preserves the meaning."
			}
			return a, nil
		}
	}
	return a, errMissing
}
