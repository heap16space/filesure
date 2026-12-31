// Command server runs the API and the built frontend together, for local use
// or for any host that runs a normal Go program.
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"companysearch/pkg/httpapi"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/search", httpapi.Search)
	mux.Handle("/", http.FileServer(http.Dir("web/dist")))

	srv := &http.Server{Addr: ":" + port, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("listening on http://localhost:%s", port)
	log.Fatal(srv.ListenAndServe())
}
