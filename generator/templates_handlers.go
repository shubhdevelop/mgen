package generator

func (g *Generator) generateHandlers() error {
	tmpl := `package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"{{.Service.Module}}/internal/types"
	"{{.Service.Module}}/internal/service"
	"{{.Service.Module}}/internal/errors"
)

{{range $serviceName, $serviceDef := .Services}}

// {{$serviceName}}Handler handles HTTP requests for {{$serviceName}}
type {{$serviceName}}Handler struct {
	service service.{{$serviceName}}
	logger  *zap.Logger
}

// New{{$serviceName}}Handler creates a new {{$serviceName}}Handler
func New{{$serviceName}}Handler(service service.{{$serviceName}}, logger *zap.Logger) *{{$serviceName}}Handler {
	return &{{$serviceName}}Handler{
		service: service,
		logger:  logger,
	}
}

{{end}}

{{range $route := .Routes}}
// {{$route.Name}} handles {{$route.Method}} {{$route.Path}}
func (h *{{range $serviceName, $serviceDef := $.Services}}{{$serviceName}}{{end}}Handler) {{$route.Name}}(w http.ResponseWriter, r *http.Request) {
	{{if ne $route.Name "Health"}}ctx := r.Context(){{end}}

	{{if $route.Params.Path}}
	// Extract path parameters
	{{range $param, $type := $route.Params.Path}}
	{{$param}} := chi.URLParam(r, "{{$param}}")
	if {{$param}} == "" {
		respondError(w, errors.NewBAD_REQUEST("Missing path parameter: {{$param}}", nil))
		return
	}
	{{end}}
	{{end}}

	{{if $route.Body.Type}}
	// Parse request body
	var req types.{{$route.Body.Type}}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, errors.NewBAD_REQUEST("Invalid request body", err))
		return
	}

	// TODO: Add validation
	{{end}}

	// Call service
	{{if eq $route.Name "CreateUser"}}
	result, err := h.service.CreateUser(ctx, &req)
	{{else if eq $route.Name "GetUser"}}
	result, err := h.service.GetUser(ctx, id)
	{{else if eq $route.Name "UpdateUser"}}
	result, err := h.service.UpdateUser(ctx, id, &req)
	{{else if eq $route.Name "Health"}}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
	return
	{{else}}
	result, err := h.service.{{$route.Name}}(ctx)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, {{$route.Response.Status}}, result)
	return
	{{end}}

	{{if ne $route.Name "Health"}}
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, {{$route.Response.Status}}, result)
	{{end}}
}

{{end}}

// Helper functions
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

func respondError(w http.ResponseWriter, err error) {
	appErr, ok := err.(*errors.AppError)
	if !ok {
		appErr = errors.NewINTERNAL("Internal server error", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(appErr.Status)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error": map[string]interface{}{
			"code":    appErr.Code,
			"message": appErr.Message,
		},
	})
}
`

	content, err := g.executeTemplate(tmpl, g.spec)
	if err != nil {
		return err
	}

	return g.writeFile("internal/handler/handler.go", content)
}
