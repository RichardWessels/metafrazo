package practice

import (
	_ "embed"
	"errors"
	"strings"
	"text/template"
)

//go:embed prompts/generation.txt
var generationText string

var generationPrompt = template.Must(template.New("generation").Parse(generationText))

type Generation struct {
	Language        string
	Plan            Plan
	Assessment      []Observation
	Evidence        []Attempt
	RecentPrompts   []string
	RetryReason     string `json:",omitempty"`
	PracticeRequest string `json:",omitempty"`
}

func Generate(language string, history []Attempt, complete func(string, any, any) error) (Attempt, error) {
	return GenerateWithRequest(language, history, "", complete)
}

func GenerateWithRequest(language string, history []Attempt, request string, complete func(string, any, any) error) (Attempt, error) {
	assessment := Assess(history)
	input := Generation{Language: language, Plan: Choose(assessment), Assessment: assessment, PracticeRequest: strings.TrimSpace(request)}
	if input.PracticeRequest != "" {
		input.Plan = Plan{Reason: "Practise the requested exercise."}
	}
	included := map[string]bool{}
	for _, observation := range assessment {
		for _, id := range observation.Evidence {
			included[id] = true
		}
	}
	for _, attempt := range history {
		if len(input.RecentPrompts) < 10 {
			input.RecentPrompts = append(input.RecentPrompts, attempt.English)
		}
		if included[attempt.ID] {
			input.Evidence = append(input.Evidence, attempt)
		}
	}

	for attempt := 0; attempt < 2; attempt++ {
		var prompt strings.Builder
		if err := generationPrompt.Execute(&prompt, input); err != nil {
			return Attempt{}, err
		}
		var result struct{ English, Focus string }
		if err := complete(prompt.String(), input, &result); err != nil {
			return Attempt{}, err
		}
		english := strings.TrimSpace(result.English)
		focus := input.Plan.Focus
		if focus == "" {
			focus = strings.TrimSpace(result.Focus)
		}
		if normalizedPrompt(english) == "" || focus == "" {
			input.RetryReason = "The previous response had a blank required field."
			continue
		}
		if repeated(english, input.RecentPrompts) {
			input.RetryReason = "The previous sentence repeated a recent prompt. Choose a different situation."
			continue
		}
		return Attempt{Language: language, English: english, Focus: focus, Reason: input.Plan.Reason}, nil
	}
	return Attempt{}, errors.New("Could not generate a fresh exercise. " + input.RetryReason + " Please retry.")
}

func normalizedPrompt(sentence string) string {
	return strings.TrimRight(strings.Join(strings.Fields(sentence), " "), ".!? ")
}

func repeated(sentence string, recent []string) bool {
	for _, prompt := range recent {
		if strings.EqualFold(normalizedPrompt(prompt), normalizedPrompt(sentence)) {
			return true
		}
	}
	return false
}
