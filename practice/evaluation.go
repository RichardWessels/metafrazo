package practice

import (
	"errors"
	"strings"
)

var errMissing = errors.New("no matching mock exercise")

func normalize(s string) string {
	s = strings.ReplaceAll(s, "’", "'")
	return strings.TrimRight(strings.Join(strings.Fields(s), " "), ".!? ")
}

func Evaluate(a Attempt) (Attempt, error) {
	for _, l := range bank[a.Language] {
		for _, e := range l.Examples {
			if e.English != a.English {
				continue
			}
			answer := normalize(a.Answer)
			a.Suggestion = e.Target
			a.Verdict = Incorrect
			a.Topic = l.Focus
			a.Feedback = e.Hint
			match := e.match(answer)
			a.Used = match != ""
			const alternative = "Meine Schwester begleitet mich zum Markt."
			if l.Focus == "the dative after mit" && e.English == "I'm going to the market with my sister." &&
				equivalent(answer, alternative) {
				match = alternative
				a.Used = false
			}
			if match != "" {
				a.Topic = ""
				a.Verdict = Correct
				a.Feedback = "Your translation sounds natural and preserves the meaning."
				if !a.Used {
					a.Feedback = "This expresses the same idea with begleiten. You’ll get another chance to practise mit."
				}
				if answer != normalize(match) {
					a.Verdict = MinorIssue
					a.Suggestion = match
					a.Feedback = "Check the commas in your translation."
					if strings.EqualFold(answer, normalize(match)) {
						a.Feedback = "Check capitalization in your translation."
					}
				}
			}
			return a, nil
		}
	}
	return a, errMissing
}

func equivalent(answer, target string) bool {
	return strings.EqualFold(strings.ReplaceAll(answer, ",", ""), strings.ReplaceAll(normalize(target), ",", ""))
}

func (e Example) match(answer string) string {
	var partial string
	for _, target := range append([]string{e.Target}, e.Alternatives...) {
		if answer == normalize(target) {
			return target
		}
		if equivalent(answer, target) {
			partial = target
		}
	}
	return partial
}
