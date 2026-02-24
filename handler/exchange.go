package handler

import (
	"assignment1/services"
	"assignment1/structs"
	"encoding/json"
	"net/http"
	"strings"
)

func ExchangeHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Only GET is supported.", http.StatusNotImplemented)
			return
		}

		code := strings.TrimPrefix(r.URL.Path, EXCHANGE_PATH)
		code = strings.Trim(code, "/")
		code = strings.ToLower(code)

		if len(code) != 2 {
			http.Error(w, "Country code must be 2 letters (ISO 3166-1 alpha-2). Example: exchange/no", http.StatusBadRequest)
			return
		}

		// 1) Base country
		base, status, err := services.GetCountryInfoByAlpha2(code)
		if err != nil {
			http.Error(w, err.Error(), status)
			return
		}

		if base.BaseCurrency == "" {
			http.Error(w, "Could not determine base currency for this country.", http.StatusBadGateway)
			return
		}

		// 2) Neighbor currencies (batch request by alpha3 codes)
		neighborCurrencies, status2, err := services.GetNeighborCurrenciesByAlpha3Codes(base.Borders)
		if err != nil {
			http.Error(w, err.Error(), status2)
			return
		}

		// 3) Exchange rates
		rates := map[string]float64{}
		for _, target := range neighborCurrencies {
			if target == "" || target == base.BaseCurrency {
				continue
			}

			rate, st, err := services.GetExchangeRate(base.BaseCurrency, target)
			if err != nil {
				// “graceful”: نكمّل ونترك العملة اللي فشلت (بدل ما نكسر كل الطلب)
				_ = st
				continue
			}
			rates[target] = rate
		}

		out := structs.ExchangeResponse{
			Country:      base.Name,
			BaseCurrency: base.BaseCurrency,
			ExchangeRates: rates,
		}

		w.Header().Set("content-type", CONTENT_TYPE_JSON)
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(out)
	}
}