package users

import "net/http"

func RegisterRoutes(mux *http.ServeMux, handler *Handler) {
	mux.HandleFunc("POST /user", handler.Create)
	mux.HandleFunc("GET /user/{id}", handler.GetByID)
	mux.HandleFunc("DELETE /user/{id}", handler.DeleteByID)
}
