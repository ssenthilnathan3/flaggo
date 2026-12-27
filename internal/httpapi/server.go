package httpapi

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"strings"

	"github.com/ssenthilnathan3/flaggo/internal/domain"
	"github.com/ssenthilnathan3/flaggo/internal/kvgo"
	"github.com/ssenthilnathan3/flaggo/internal/service"
)

//go:embed web/*
var webFiles embed.FS

type Server struct {
	service    *service.Service
	adminToken string
	static     http.Handler
}

func New(flagService *service.Service, adminToken string) *Server {
	webRoot, err := fs.Sub(webFiles, "web")
	if err != nil {
		panic(err)
	}
	return &Server{
		service: flagService, adminToken: adminToken,
		static: http.FileServer(http.FS(webRoot)),
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/api/v1/evaluate/", s.evaluate)
	mux.HandleFunc("/api/v1/projects/", s.projects)
	mux.Handle("/", s.static)
	return securityHeaders(mux)
}

func (s *Server) health(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) evaluate(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		methodNotAllowed(writer, http.MethodGet)
		return
	}
	parts := splitPath(request.URL.Path)
	if len(parts) != 6 || parts[0] != "api" || parts[1] != "v1" || parts[2] != "evaluate" {
		http.NotFound(writer, request)
		return
	}
	result, err := s.service.Evaluate(request.Context(), parts[3], parts[4], parts[5], request.URL.Query().Get("subject"))
	if err != nil {
		writeServiceError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, result)
}

func (s *Server) projects(writer http.ResponseWriter, request *http.Request) {
	if !s.authorized(request) {
		writer.Header().Set("WWW-Authenticate", `Bearer realm="flaggo-admin"`)
		writeJSON(writer, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	parts := splitPath(request.URL.Path)
	if len(parts) < 6 || parts[0] != "api" || parts[1] != "v1" || parts[2] != "projects" || parts[4] != "environments" {
		http.NotFound(writer, request)
		return
	}
	project, environment := parts[3], parts[5]

	if len(parts) == 6 {
		if request.Method != http.MethodGet {
			methodNotAllowed(writer, http.MethodGet)
			return
		}
		value, err := s.service.GetEnvironment(request.Context(), project, environment)
		if err != nil {
			writeServiceError(writer, err)
			return
		}
		writeJSON(writer, http.StatusOK, value)
		return
	}
	if len(parts) != 8 || parts[6] != "flags" {
		http.NotFound(writer, request)
		return
	}
	flagKey := parts[7]
	switch request.Method {
	case http.MethodPut:
		var input struct {
			Description string `json:"description"`
			Enabled     bool   `json:"enabled"`
			Rollout     int    `json:"rollout"`
		}
		request.Body = http.MaxBytesReader(writer, request.Body, 1<<20)
		decoder := json.NewDecoder(request.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil {
			writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		value, err := s.service.UpsertFlag(request.Context(), project, environment, domain.Flag{
			Key: flagKey, Description: input.Description, Enabled: input.Enabled, Rollout: input.Rollout,
		})
		if err != nil {
			writeServiceError(writer, err)
			return
		}
		writeJSON(writer, http.StatusOK, value)
	case http.MethodDelete:
		value, err := s.service.DeleteFlag(request.Context(), project, environment, flagKey)
		if err != nil {
			writeServiceError(writer, err)
			return
		}
		writeJSON(writer, http.StatusOK, value)
	default:
		methodNotAllowed(writer, http.MethodPut, http.MethodDelete)
	}
}

func (s *Server) authorized(request *http.Request) bool {
	if s.adminToken == "" {
		return true
	}
	provided := strings.TrimPrefix(request.Header.Get("Authorization"), "Bearer ")
	return len(provided) == len(s.adminToken) && subtle.ConstantTimeCompare([]byte(provided), []byte(s.adminToken)) == 1
}

func writeServiceError(writer http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrFlagNotFound), errors.Is(err, kvgo.ErrNotFound):
		writeJSON(writer, http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, kvgo.ErrUnavailable):
		writeJSON(writer, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
	default:
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func methodNotAllowed(writer http.ResponseWriter, methods ...string) {
	writer.Header().Set("Allow", strings.Join(methods, ", "))
	writeJSON(writer, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
}

func splitPath(path string) []string {
	trimmed := strings.Trim(path, "/")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "/")
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("X-Content-Type-Options", "nosniff")
		writer.Header().Set("X-Frame-Options", "DENY")
		writer.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(writer, request)
	})
}
