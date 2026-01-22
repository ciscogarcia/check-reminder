package api

import (
	"net/http"
)

func SetRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /payer", GetPayer)
	mux.HandleFunc("POST /payer", PostPayer)

	return mux
}
