package handler

import (
	"assignment1/services"
	"assignment1/structs"
	"encoding/json"
	"net/http"
	"time"
)

func StatusHandler(start time.Time) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Only GET is supported.", http.StatusNotImplemented)
			return
		}

		restStatus := services.CheckRestCountriesStatus()
		currStatus := services.CheckCurrencyStatus()

		resp := structs.StatusResponse{
			RestCountriesAPI: restStatus,
			CurrenciesAPI:    currStatus,
			Version:          VERSION,
			Uptime:           int(time.Since(start).Seconds()),
		}

		w.Header().Set("content-type", CONTENT_TYPE_JSON)
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(resp)
	}
}