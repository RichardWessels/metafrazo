package main

import (
	"encoding/csv"
	"net/http"
	"strconv"
)

func (a *app) csv(w http.ResponseWriter, _ *http.Request) error {
	list, err := a.attempts("")
	if err != nil {
		return err
	}
	w.Header().Set("Content-Disposition", `attachment; filename="history.csv"`)
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	out := csv.NewWriter(w)
	out.Write([]string{"ID", "Date (UTC)", "Language", "English", "Focus", "Reason", "Answer", "Verdict", "Suggestion", "Feedback", "Topic"})
	for _, x := range list {
		out.Write([]string{strconv.FormatInt(x.ID, 10), x.Date, x.Language, x.English, x.Focus, x.Reason, x.Answer, x.Verdict, x.Suggestion, x.Feedback, x.Topic})
	}
	out.Flush()
	return out.Error()
}
