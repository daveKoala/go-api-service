package photos

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestProxy_DefaultEarthDateAndTransformsResponse(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("earth_date"); got != DefaultEarthDate {
			t.Fatalf("expected earth_date %q, got %q", DefaultEarthDate, got)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"photos":[
				{
					"id":24312,
					"sol":1004,
					"camera":{
						"id":46,
						"name":"FHAZ_RIGHT_B",
						"rover_id":2,
						"full_name":"FHAZ_RIGHT_B"
					},
					"img_src":"https://example.com/photo.jpg",
					"earth_date":"2015-06-03",
					"rover":{
						"id":2,
						"name":"Curiosity",
						"landing_date":"2012-08-06",
						"launch_date":null,
						"status":null
					}
				}
			]
		}`))
	}))
	defer upstream.Close()

	service := NewService(upstream.Client(), upstream.URL)
	proxy := NewHandler(service)
	req := httptest.NewRequest(http.MethodGet, "/photos", nil)
	rr := httptest.NewRecorder()

	proxy.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	if ct := rr.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("expected application/json content type, got %q", ct)
	}

	var got Response
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if len(got.Photos) != 1 {
		t.Fatalf("expected 1 photo, got %d", len(got.Photos))
	}
	if got.Photos[0].Rover != "Curiosity" {
		t.Fatalf("expected rover name Curiosity, got %q", got.Photos[0].Rover)
	}

	body := rr.Body.String()
	if strings.Contains(body, `"camera"`) {
		t.Fatalf("expected camera field to be removed, got %q", body)
	}
}

func TestProxy_UsesQueryEarthDateWhenProvided(t *testing.T) {
	const expectedDate = "2016-01-01"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("earth_date"); got != expectedDate {
			t.Fatalf("expected earth_date %q, got %q", expectedDate, got)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"photos":[]}`))
	}))
	defer upstream.Close()

	service := NewService(upstream.Client(), upstream.URL)
	proxy := NewHandler(service)
	req := httptest.NewRequest(http.MethodGet, "/photos?earth_date="+expectedDate, nil)
	rr := httptest.NewRecorder()

	proxy.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}
}

func TestProxy_UpstreamFailureReturnsBadGateway(t *testing.T) {
	client := &http.Client{
		Timeout: 2 * time.Second,
		Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("upstream down")
		}),
	}

	service := NewService(client, "http://example.com")
	proxy := NewHandler(service)
	req := httptest.NewRequest(http.MethodGet, "/photos", nil)
	rr := httptest.NewRecorder()

	proxy.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadGateway {
		t.Fatalf("expected status 502, got %d", rr.Code)
	}

	body, _ := io.ReadAll(rr.Body)
	if !strings.Contains(string(body), "upstream request failed") {
		t.Fatalf("expected upstream error body, got %q", string(body))
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}
