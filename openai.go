package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"text/template"
	"time"

	"metafrazo/practice"
)

const defaultModel = "gpt-6.1-terra"
const missingKeyMessage = "Set"
const invalidKeyMessage = "Check"

func responseFormat(input any) (map[string]any, error) {
	var name string
	var required []string
	properties := map[string]any{}
	switch data := input.(type) {
	case practice.Generation:
		name = "exercise"
		required = []string{"english"}
		if data.Plan.Focus == "" {
			required = append(required, "focus")
		}
	case evaluation:
		name = "evaluation"
		required = []string{"verdict", "suggestion", "feedback", "used"}
		properties["verdict"] = map[string]any{
			"type": "string",
			"enum": []string{practice.Correct, practice.MinorIssue, practice.Incorrect},
		}
		properties["used"] = map[string]string{"type": "boolean"}
	default:
		return nil, errors.New("Unknown OpenAI request type.")
	}
	for _, field := range required {
		if _, exists := properties[field]; !exists {
			properties[field] = map[string]string{"type": "string"}
		}
	}
	return map[string]any{
		"type": "json_schema",
		"json_schema": map[string]any{
			"name":   name,
			"strict": true,
			"schema": map[string]any{
				"type":                 "object",
				"properties":           properties,
				"required":             required,
				"additionalProperties": false,
			},
		},
	}, nil
}

func openAI(key, model string) func(string, any, any) error {
	return openAIClient(key, model, &http.Client{Timeout: 25 * time.Second})
}

func openAIClient(key, model string, client *http.Client) func(string, any, any) error {
	return func(prompt string, data, output any) error {
		if key == "" {
			return errors.New(missingKeyMessage)
		}
		format, err := responseFormat(data)
		if err != nil {
			return err
		}
		input, err := json.Marshal(data)
		if err != nil {
			return err
		}
		body, err := json.Marshal(map[string]any{
			"model":           model,
			"response_format": format,
			"messages": []map[string]string{
				{"role": "system", "content": prompt},
				{"role": "user", "content": string(input)},
			},
		})
		if err != nil {
			return err
		}
		req, err := http.NewRequest(http.MethodPost, "https://api.openai.com/v1/chat/completions", bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return errors.New("Could not reach OpenAI. Please retry.")
		}
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusUnauthorized {
			return errors.New(invalidKeyMessage)
		}
		if resp.StatusCode != http.StatusOK {
			return errors.New("OpenAI could not complete the request. Please retry.")
		}
		var result struct {
			Choices []struct {
				FinishReason string `json:"finish_reason"`
				Message      struct{ Content, Refusal string }
			}
		}
		if json.NewDecoder(resp.Body).Decode(&result) != nil || len(result.Choices) == 0 {
			return errors.New("OpenAI returned an incomplete response. Please retry.")
		}
		choice := result.Choices[0]
		if choice.Message.Refusal != "" {
			return errors.New("OpenAI declined the request. Please retry.")
		}
		if choice.FinishReason != "stop" || json.Unmarshal([]byte(choice.Message.Content), output) != nil {
			return errors.New("OpenAI returned an incomplete response. Please retry.")
		}
		return nil
	}
}

//go:embed prompts/evaluation.txt
var evaluationText string

var evaluationPrompt = template.Must(template.New("evaluation").Parse(evaluationText))

type evaluation struct {
	Language string `json:"language"`
	English  string `json:"english"`
	Focus    string `json:"focus"`
	Answer   string `json:"answer"`
}

func gradeAnswer(a practice.Attempt, complete func(string, any, any) error) (practice.Attempt, error) {
	input := evaluation{Language: a.Language, English: a.English, Focus: a.Focus, Answer: a.Answer}
	var prompt strings.Builder
	if err := evaluationPrompt.Execute(&prompt, input); err != nil {
		return a, err
	}

	var grade struct {
		Verdict, Suggestion, Feedback string
		Used                          *bool
	}
	err := complete(prompt.String(), input, &grade)
	if err != nil {
		return a, err
	}
	if (grade.Verdict != practice.Correct && grade.Verdict != practice.MinorIssue && grade.Verdict != practice.Incorrect) || grade.Used == nil ||
		strings.TrimSpace(grade.Suggestion) == "" || strings.TrimSpace(grade.Feedback) == "" {
		return a, errors.New("OpenAI returned incomplete feedback. Please retry.")
	}
	a.Verdict = grade.Verdict
	a.Suggestion = grade.Suggestion
	a.Feedback = grade.Feedback
	a.Used = *grade.Used
	if a.Verdict == practice.Incorrect {
		a.Topic = a.Focus
	}
	return a, nil
}
