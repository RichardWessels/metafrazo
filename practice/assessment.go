package practice

const (
	Correct    = "Correct"
	MinorIssue = "Minor issue"
	Incorrect  = "Incorrect"
)

type Attempt struct {
	ID                                                                                   string
	Date, Language, English, Focus, Reason, Answer, Verdict, Suggestion, Feedback, Topic string
	Used                                                                                 bool
}

type Observation struct {
	Focus                      string
	Evidence                   []string
	Mistakes, Successes, Since int
}

// Input is newest first. Keep recent evidence and up to three older unresolved mistakes.
func Assess(history []Attempt) []Observation {
	var results []Observation
	seen := map[string]int{}
	older := 0
	index := 0
	for _, a := range history {
		if a.Verdict == "" {
			continue
		}
		index++
		pos, exists := seen[a.Focus]
		if index > 10 {
			if older == 3 || exists || a.Verdict != Incorrect {
				continue
			}
			older++
		}
		if !exists {
			pos = len(results)
			seen[a.Focus] = pos
			results = append(results, Observation{Focus: a.Focus, Since: index - 1})
		}
		o := &results[pos]
		o.Evidence = append(o.Evidence, a.ID)
		if a.Verdict == Incorrect {
			o.Mistakes++
		} else if a.Used {
			o.Successes++
		}
	}
	return results
}
