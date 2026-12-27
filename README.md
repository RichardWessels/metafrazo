# Metafrazo

Run `go run .` from this directory with Go 1.24 or later, then open http://localhost:8080.

Practice starts in French. Switch languages above the sentence. Press Ctrl+Enter to check your translation or Ctrl+Shift+Enter to skip the exercise. On Mac, use Command in place of Ctrl. Select a history entry to see its feedback.

Copy `.env.example` to `.env` and set `OPENAI_API_KEY` before starting the app. An existing environment variable takes precedence. The app asks OpenAI to generate each exercise using the selected language, practice plan, recent prompts, graded answers and feedback. It also sends each submitted translation to OpenAI for evaluation using the model configured by `OPENAI_MODEL`. The default is `gpt-6.1-terra`. Restart the app after changing the model. If the key is missing, set it, restart the app and retry generation or evaluation.

The app stores practice history and unfinished attempts in `practice.db`. Stop the app before committing the database to the repository. History includes a CSV download.

Run `go test ./...` to check the practice flow.
