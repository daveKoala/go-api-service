package photos

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
)

const DefaultEarthDate = "2015-6-3"

// Proxy is a struct (a concrete type): it stores data/state in fields.
// Here, state means the outbound client and target upstream URL.
//
// Interface comparison:
// - A struct describes "what data exists" and can have methods.
// - An interface describes "what behavior is required" (method signatures only).
// - A type satisfies an interface implicitly by implementing its methods.
//
// Proxy has ServeHTTP, so *Proxy satisfies http.Handler automatically.
type Proxy struct {
	client      *http.Client
	upstreamURL string
}

type UpstreamResponse struct {
	Photos []Photo `json:"photos"`
}

type Photo struct {
	ID        int    `json:"id"`
	Sol       int    `json:"sol"`
	Camera    Camera `json:"camera"`
	ImgSrc    string `json:"img_src"`
	EarthDate string `json:"earth_date"`
	Rover     Rover  `json:"rover"`
}

type Camera struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	RoverID  int    `json:"rover_id"`
	FullName string `json:"full_name"`
}

type Rover struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	LandingDate string  `json:"landing_date"`
	LaunchDate  *string `json:"launch_date"` // nullable in sample
	Status      *string `json:"status"`      // nullable in sample
}

type Response struct {
	Photos []PhotoOut `json:"photos"`
}

type PhotoOut struct {
	ID        int    `json:"id"`
	Sol       int    `json:"sol"`
	ImgSrc    string `json:"img_src"`
	EarthDate string `json:"earth_date"`
	Rover     string `json:"rover"`
}

func NewProxy(client *http.Client, upstreamURL string) *Proxy {
	return &Proxy{
		client:      client,
		upstreamURL: upstreamURL,
	}
}

// How is this being called?
func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	earthDate := r.URL.Query().Get("earth_date")
	if earthDate == "" {
		earthDate = DefaultEarthDate
	}

	u, err := url.Parse(p.upstreamURL)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "invalid upstream URL configuration")
		return
	}

	query := u.Query()
	query.Set("earth_date", earthDate)
	u.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, u.String(), nil)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to build upstream request")
		return
	}

	// Previous steps was about building the request; this step is about executing it and handling the response.
	resp, err := p.client.Do(req)
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "upstream request failed")
		return
	}
	defer resp.Body.Close()

	// Preserve upstream non-200 responses as pass-through for now.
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

	var upstream UpstreamResponse
	if decodeErr := json.NewDecoder(resp.Body).Decode(&upstream); decodeErr != nil {
		writeJSONError(w, http.StatusBadGateway, "invalid upstream response")
		return
	}

	result := Response{
		Photos: make([]PhotoOut, 0, len(upstream.Photos)),
	}
	for _, photo := range upstream.Photos {
		result.Photos = append(result.Photos, PhotoOut{
			ID:        photo.ID,
			Sol:       photo.Sol,
			ImgSrc:    photo.ImgSrc,
			EarthDate: photo.EarthDate,
			Rover:     photo.Rover.Name,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if encodeErr := json.NewEncoder(w).Encode(result); encodeErr != nil {
		return
	}
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
