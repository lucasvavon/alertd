package api

import (
	"net/http"

	"github.com/lucasvavon/alertd/internal/ingest"
)

func Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", health)
	mux.HandleFunc("POST /ingest/glitchtip", ingest.GlitchTip)
}

func health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}
