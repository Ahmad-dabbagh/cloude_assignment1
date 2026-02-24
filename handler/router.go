package handler

import (
	"net/http"
	"time"
)

func RegisterRoutes(mux *http.ServeMux, start time.Time) {
	// Endpoints
	mux.HandleFunc(STATUS_PATH, StatusHandler(start))
	mux.HandleFunc(INFO_PATH, InfoHandler())
	mux.HandleFunc(EXCHANGE_PATH, ExchangeHandler())
}