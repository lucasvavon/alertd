package ingest

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
)

type glitchTipPayload struct {
	Action string `json:"action"`
	Data   struct {
		Issue struct {
			ID      string `json:"id"`
			Title   string `json:"title"`
			Level   string `json:"level"`
			Project struct {
				Slug string `json:"slug"`
				Name string `json:"name"`
			} `json:"project"`
			Permalink string `json:"permalink"`
		} `json:"issue"`
	} `json:"data"`
}

func GlitchTip(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20)) // Limit to 1MB
	if err != nil {
		slog.Error("failed to read request body", "err", err)
		http.Error(w, "failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var p glitchTipPayload
	if err := json.Unmarshal(body, &p); err != nil {
		slog.Error("failed to parse JSON payload", "err", err)
		http.Error(w, "invalid JSON payload", http.StatusBadRequest)
		return
	}

	slog.Info("event received",
		"source", "glitchtip",
		"action", p.Action,
		"issue_id", p.Data.Issue.ID,
		"title", p.Data.Issue.Title,
		"level", p.Data.Issue.Level,
		"project", p.Data.Issue.Project.Slug,
		"permalink", p.Data.Issue.Permalink,
	)

	w.WriteHeader(http.StatusAccepted)
}
