package app

import (
	"fmt"
	"net/http"
)

func ConnectedEventStreamHandler(runtime string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "text/event-stream")
		w.Header().Set("cache-control", "no-cache")
		_, _ = fmt.Fprintf(w, "event: connected\ndata: {\"runtime\":%q}\n\n", runtime)
	}
}
