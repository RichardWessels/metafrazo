package practice

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestGenerationContext(t *testing.T) {
	history := []Attempt{
		{ID: "3", English: "Skipped"},
		{ID: "2", English: "We eat.", Focus: "present", Verdict: Correct, Used: true},
		{ID: "1", English: "I eat.", Focus: "present", Verdict: Correct, Used: true, Answer: "Je mange.", Feedback: "Correct."},
	}
	next, err := Generate("French", history, func(prompt string, input, output any) error {
		if !strings.Contains(prompt, "into French") || !strings.Contains(prompt, "extra clause") || strings.Contains(prompt, history[2].Answer) {
			t.Fatal(prompt)
		}
		data := input.(Generation)
		if data.Language != "French" || data.Plan.Change != "extra clause" || data.Plan.Focus != "present" ||
			len(data.RecentPrompts) != 3 || data.RecentPrompts[0] != "Skipped" ||
			len(data.Evidence) != 2 || data.Evidence[1] != history[2] {
			t.Fatalf("unexpected generation context %+v", data)
		}
		return json.Unmarshal([]byte(`{"English":"I eat when I get home.","Focus":"present"}`), output)
	})
	if err != nil || next.English != "I eat when I get home." || next.Reason == "" {
		t.Fatal(next, err)
	}
}

func TestRetryRepeatedExercise(t *testing.T) {
	history := []Attempt{{ID: "1", English: "I eat.", Focus: "present", Verdict: Correct, Used: true}, {ID: "2", English: "We eat.", Focus: "present", Verdict: Correct, Used: true}}
	calls := 0
	next, err := Generate("French", history, func(prompt string, input, output any) error {
		calls++
		if calls == 1 {
			return json.Unmarshal([]byte(`{"english":"I  EAT!"}`), output)
		}
		if !strings.Contains(prompt, "repeated a recent prompt") {
			t.Fatal(prompt)
		}
		return json.Unmarshal([]byte(`{"english":"I eat when I get home."}`), output)
	})
	if err != nil || calls != 2 || next.Focus != "present" || next.English != "I eat when I get home." {
		t.Fatal(next, err, calls)
	}
}
