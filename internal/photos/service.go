package photos

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

var (
	ErrInvalidUpstreamURL      = errors.New("invalid upstream URL configuration")
	ErrBuildUpstreamRequest    = errors.New("failed to build upstream request")
	ErrInvalidUpstreamResponse = errors.New("invalid upstream response")
)

type Service struct {
	client      *http.Client
	upstreamURL string
}

func NewService(client *http.Client, upstreamURL string) *Service {
	return &Service{
		client:      client,
		upstreamURL: upstreamURL,
	}
}

func (s *Service) Fetch(ctx context.Context, earthDate string) (*http.Response, error) {
	u, err := url.Parse(s.upstreamURL)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidUpstreamURL, err)
	}

	query := u.Query()
	query.Set("earth_date", earthDate)
	u.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBuildUpstreamRequest, err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) Transform(body io.Reader) (Response, error) {
	var upstream UpstreamResponse
	if decodeErr := json.NewDecoder(body).Decode(&upstream); decodeErr != nil {
		return Response{}, ErrInvalidUpstreamResponse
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
	return result, nil
}
