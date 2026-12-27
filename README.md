# Metafrazo

Run `go run .` from this directory with Go 1.24 or later, then open http://localhost:8080.

Practice starts in French. Switch languages above the sentence. Submit with Ctrl+Enter or the Check translation button. Select a history entry to see its feedback.

Copy `.env.example` to `.env` and set `OPENAI_API_KEY` before starting the app. An existing environment variable takes precedence. The app selects sentences locally and sends the sentence, language, practice focus and answer to OpenAI for feedback using the model configured by `OPENAI_MODEL`. The default is `gpt-6.1-terra`. Restart the app after changing the model. If the key is missing, set it, restart the app and select Retry on the saved answer.

The app stores practice history and unfinished attempts in `practice.db`. Stop the app before committing the database to the repository. History includes a CSV download.

Run `go test ./...` to check the practice flow.
