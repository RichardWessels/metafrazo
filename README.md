# Metafrazo

Run `go run .` from this directory with Go 1.24 or later, then open http://localhost:8080.

Practice starts in French. Switch languages above the sentence. Submit with Ctrl+Enter or the Check translation button. Select a history entry to see its feedback.

The local mock uses 16 prompts per language and a finite set of accepted answers. Valid translations outside that set may receive a correction. The assessment, planning, generation and evaluation stages live in `practice/`. A live model requires provider integration before an API key can be used.

The app stores practice history and unfinished attempts in `practice.db`. Stop the app before committing the database to the repository. History includes a CSV download.

Run `go test ./...` to check the practice flow.
