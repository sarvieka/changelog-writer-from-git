package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/sarvieka/changelog-writer-from-git/backend/internal/service"
	"github.com/sarvieka/changelog-writer-from-git/backend/internal/validation"
)

const maxRequestBytes = 16 << 10
const generationTimeout = 2 * time.Minute

type Generator interface {
	Generate(context.Context, validation.Request) (string, error)
}

type requestBody struct {
	RepositoryURL string `json:"repository_url"`
	From          string `json:"from"`
	To            string `json:"to"`
	Format        string `json:"format"`
}

type responseBody struct {
	Format  string `json:"format"`
	Content string `json:"content"`
}

type errorBody struct {
	Error string `json:"error"`
}

// NewHandler returns the API routes with a single allowed frontend origin.
func NewHandler(allowedOrigin string, generate Generator) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handleHealth)
	mux.HandleFunc("POST /api/changelog", func(w http.ResponseWriter, r *http.Request) {
		handleChangelog(w, r, generate)
	})
	return cors(allowedOrigin, mux)
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = io.WriteString(w, `{"status":"ok"}`+"\n")
}

func handleChangelog(w http.ResponseWriter, r *http.Request, generate Generator) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var body requestBody
	if err := decoder.Decode(&body); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, "request body exceeds 16 KiB")
			return
		}
		writeError(w, http.StatusBadRequest, "invalid JSON request: "+err.Error())
		return
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, "request body exceeds 16 KiB")
			return
		}
		writeError(w, http.StatusBadRequest, "request must contain exactly one JSON object")
		return
	}

	request, err := validation.Validate(validation.Request{
		RepositoryURL: body.RepositoryURL,
		From:          body.From,
		To:            body.To,
		Format:        body.Format,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), generationTimeout)
	defer cancel()
	content, err := generate.Generate(ctx, request)
	if err != nil {
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			writeError(w, http.StatusGatewayTimeout, "repository processing timed out")
		case errors.Is(err, service.ErrCloneFailed):
			writeError(w, http.StatusBadGateway, "could not clone the public GitHub repository")
		case errors.Is(err, service.ErrInvalidRange):
			writeError(w, http.StatusUnprocessableEntity, "the requested Git revision range is not available")
		default:
			writeError(w, http.StatusInternalServerError, "could not generate changelog")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(responseBody{Format: request.Format, Content: content})
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorBody{Error: message})
}

func cors(allowedOrigin string, next http.Handler) http.Handler {
	allowedOrigins := make(map[string]struct{})
	for _, origin := range strings.Split(allowedOrigin, ",") {
		allowedOrigins[strings.TrimSpace(origin)] = struct{}{}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			if _, allowed := allowedOrigins[origin]; !allowed {
				writeError(w, http.StatusForbidden, "origin is not allowed")
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
		}
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Access-Control-Max-Age", "600")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ValidateOrigin checks the configured CORS origin at startup.
func ValidateOrigin(origin string) error {
	origins := strings.Split(origin, ",")
	for _, value := range origins {
		value = strings.TrimSpace(value)
		u, err := url.Parse(value)
		if err != nil || value == "" || strings.ContainsAny(value, "\r\n") || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "" && u.Path != "/" {
			return fmt.Errorf("frontend origin must contain valid HTTP or HTTPS origins")
		}
	}
	return nil
}
