package main

import (
	"github.com/ciscogarcia/check-reminder/api"
	"net/http"
)

func main() {
	mux := api.SetRoutes()
	srv := &http.Server{
		Addr:    ":4001",
		Handler: mux,
	}
	srv.ListenAndServe()
}
