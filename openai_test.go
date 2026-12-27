package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"metafrazo/practice"
)

type testTransport func(http.ResponseWriter, *http.Request)

func (handler testTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	defer r.Body.Close()
	w := httptest.NewRecorder()
	handler(w, r)
	return w.Result(), nil
}

func TestStructuredOutputs(t *testing.T) {
	for _, tc := range []struct {
		name     string
		schema   string
		response string
	}{
		{
			name: "exercise",
			schema: `{"type":"object","additionalProperties":false,"required":["english","focus"],
                "properties":{"english":{"type":"string"},"focus":{"type":"string"}}}`,
			response: `{"english":"I walk home.","focus":"present tense"}`,
		},
		{
			name: "evaluation",
			schema: `{"type":"object","additionalProperties":false,"required":["verdict","suggestion","feedback","used"],
                "properties":{"verdict":{"type":"string","enum":["Correct","Minor issue","Incorrect"]},
                "suggestion":{"type":"string"},"feedback":{"type":"string"},"used":{"type":"boolean"}}}`,
			response: `{"verdict":"Correct","suggestion":"Je rentre à pied.","feedback":"Natural phrasing.","used":false}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			transport := testTransport(func(w http.ResponseWriter, r *http.Request) {
				var request struct {
					Format struct {
						Type   string
						Schema struct {
							Name   string
							Strict bool
							Schema any
						} `json:"json_schema"`
					} `json:"response_format"`
				}
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Error(err)
					return
				}
				var expected any
				if err := json.Unmarshal([]byte(tc.schema), &expected); err != nil {
					t.Error(err)
					return
				}
				format := request.Format
				if format.Type != "json_schema" || !format.Schema.Strict || format.Schema.Name != tc.name ||
					!reflect.DeepEqual(format.Schema.Schema, expected) {
					t.Errorf("unexpected response format %+v", format)
				}
				json.NewEncoder(w).Encode(map[string]any{
					"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]string{"content": tc.response}}},
				})
			})
			complete := openAIClient("test", defaultModel, &http.Client{Transport: transport})
			if tc.name == "exercise" {
				next, err := practice.Generate("French", nil, complete)
				if err != nil || next.English != "I walk home." {
					t.Fatal(next, err)
				}
			} else {
				grade, err := gradeAnswer(practice.Attempt{Language: "French", Answer: "Je rentre à pied."}, complete)
				if err != nil || grade.Verdict != practice.Correct || grade.Used {
					t.Fatal(grade, err)
				}
			}
		})
	}
}
