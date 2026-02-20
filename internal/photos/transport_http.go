package photos

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

type Handler struct {
	service *Service
}

type errorResponse struct {
	Error string `json:"error"`
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// ServeHTTP gets photos by earth date.
// @Summary Get rover photos
// @Tags photos
// @Produce json
// @Param earth_date query string false "Earth date (YYYY-MM-DD)"
// @Success 200 {object} Response
// @Failure 400 {object} errorResponse
// @Failure 405 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Failure 502 {object} errorResponse
// @Router /photos [get]
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	earthDate := r.URL.Query().Get("earth_date")
	if earthDate == "" {
		earthDate = DefaultEarthDate
	}

	resp, err := h.service.Fetch(r.Context(), earthDate)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidUpstreamURL), errors.Is(err, ErrBuildUpstreamRequest):
			writeJSONError(w, http.StatusInternalServerError, err.Error())
		default:
			writeJSONError(w, http.StatusBadGateway, "upstream request failed")
		}
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		contentType := resp.Header.Get("Content-Type")
		if contentType == "" {
			contentType = "application/json"
		}
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(resp.StatusCode)
		if _, copyErr := io.Copy(w, resp.Body); copyErr != nil && !errors.Is(copyErr, io.EOF) {
			return
		}
		return
	}

	result, err := h.service.Transform(resp.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "invalid upstream response")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(result)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
