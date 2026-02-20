package routes

import (
	"net/http"

	"go-api-service/internal/apidocs"
	"go-api-service/internal/photos"
	"go-api-service/internal/users"
)

type Config struct {
	HTTPClient        *http.Client
	PhotosUpstreamURL string
}

func Register(mux *http.ServeMux, config Config) {
	apidocs.RegisterRoutes(mux)

	photoService := photos.NewService(config.HTTPClient, config.PhotosUpstreamURL)
	photoHandler := photos.NewHandler(photoService)
	photos.RegisterRoutes(mux, photoHandler)

	userStore := users.NewStore()
	userService := users.NewService(userStore)
	userHandler := users.NewHandler(userService)
	users.RegisterRoutes(mux, userHandler)
}
