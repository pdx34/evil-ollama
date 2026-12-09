package http_server

import (
	"net/http"
)

func StartServer(addr string) {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/chat", Chat())
	mux.HandleFunc("GET /api/tags", Tags())
	mux.HandleFunc("POST /api/show", Show())
	http.ListenAndServe(addr, mux)
}
