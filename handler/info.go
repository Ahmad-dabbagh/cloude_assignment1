package handler

import (
	"assignment1/services"
	"assignment1/structs"
	"encoding/json"
	"net/http"
	"strings"
)

func InfoHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Only GET is supported.", http.StatusNotImplemented)
			return
		}

		// Extract code from /countryinfo/v1/info/{code}
		code := strings.TrimPrefix(r.URL.Path, INFO_PATH)
		code = strings.Trim(code, "/")
		code = strings.ToLower(code)

		if len(code) != 2 {
			http.Error(w, "Country code must be 2 letters (ISO 3166-1 alpha-2). Example: info/no", http.StatusBadRequest)
			return
		}

		info, status, err := services.GetCountryInfoByAlpha2(code)
		if err != nil {
			http.Error(w, err.Error(), status)
			return
		}

		// Map into required output struct
		out := structs.CountryInfoResponse{
			Name:       info.Name,
			Continents: info.Continents,
			Population: info.Population,
			Area:       info.Area,
			Languages:  info.Languages,
			Borders:    info.Borders,
			Flag:       info.FlagPNG,
			Capital:    info.Capital,
		}

		w.Header().Set("content-type", CONTENT_TYPE_JSON)
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(out)
	}
}