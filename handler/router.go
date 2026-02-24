package handler

import (
	"net/http"
	"time"
)

func RegisterRoutes(mux *http.ServeMux, start time.Time) {
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	// Endpoints
	mux.HandleFunc(STATUS_PATH, StatusHandler(start))
	mux.HandleFunc(INFO_PATH, InfoHandler())
	mux.HandleFunc(EXCHANGE_PATH, ExchangeHandler())
}
