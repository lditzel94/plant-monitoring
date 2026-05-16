package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/lditzel94/plant-monitoring/api"
)

const asyncAPIHTML = `<!DOCTYPE html>
<html>
<head>
  <title>Plant Monitoring Event API</title>
  <meta charset="utf-8"/>
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <link rel="stylesheet" href="https://unpkg.com/@asyncapi/react-component@latest/styles/default.min.css">
</head>
<body>
<div id="asyncapi"></div>
<script src="https://unpkg.com/@asyncapi/react-component@latest/browser/standalone/index.js"></script>
<script>
AsyncApiStandalone.render({
  schema: { url: '/asyncapi/asyncapi.yaml' },
  config: { show: { sidebar: true, info: true, servers: true, operations: true, messages: true, schemas: true } },
}, document.getElementById('asyncapi'));
</script>
</body>
</html>`

type AsyncAPIHandler struct{}

func NewAsyncAPIHandler() *AsyncAPIHandler {
	return &AsyncAPIHandler{}
}

func (h *AsyncAPIHandler) RegisterRoutes(r chi.Router) {
	r.Get("/asyncapi", h.ui)
	r.Get("/asyncapi/asyncapi.yaml", h.spec)
}

func (h *AsyncAPIHandler) ui(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(asyncAPIHTML))
}

func (h *AsyncAPIHandler) spec(w http.ResponseWriter, r *http.Request) {
	data, err := api.AsyncAPIFS.ReadFile("asyncapi.yaml")
	if err != nil {
		http.Error(w, "spec not found", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/yaml")
	_, _ = w.Write(data)
}
