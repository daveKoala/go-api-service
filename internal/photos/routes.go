package photos

import "net/http"

func RegisterRoutes(mux *http.ServeMux, handler *Handler) {
	mux.Handle("/photos", handler)
}
