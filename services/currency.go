package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const CURRENCY_BASE = "http://129.241.150.113:9090/currency"



func CheckCurrencyStatus() int {
	_, status, err := tryCurrencyEndpoints("NOK", "EUR")
	if err != nil {
		return status
	}
	return http.StatusOK
}

func GetExchangeRate(base string, target string) (float64, int, error) {
	rate, status, err := tryCurrencyEndpoints(base, target)
	if err != nil {
		return 0, status, err
	}
	return rate, http.StatusOK, nil
}

func tryCurrencyEndpoints(base string, target string) (float64, int, error) {
	base = strings.ToUpper(strings.TrimSpace(base))
	target = strings.ToUpper(strings.TrimSpace(target))

	if base == "" || target == "" {
		return 0, http.StatusBadRequest, errors.New("base/target currency must not be empty")
	}
	if base == target {
		// same currency = rate 1.0
		return 1.0, http.StatusOK, nil
	}

	// 1) /currency/{base}?to={target}
	u1, _ := url.Parse(CURRENCY_BASE + "/" + base)
	q1 := u1.Query()
	q1.Set("to", target)
	u1.RawQuery = q1.Encode()

	if rate, ok, status := fetchRateAndParse(u1.String(), target); ok {
		return rate, status, nil
	}

	// 2) /currency/{base}/{target}
	u2 := CURRENCY_BASE + "/" + base + "/" + target
	if rate, ok, status := fetchRateAndParse(u2, target); ok {
		return rate, status, nil
	}

	// 3) /currency?from={base}&to={target}
	u3, _ := url.Parse(CURRENCY_BASE)
	q3 := u3.Query()
	q3.Set("from", base)
	q3.Set("to", target)
	u3.RawQuery = q3.Encode()

	if rate, ok, status := fetchRateAndParse(u3.String(), target); ok {
		return rate, status, nil
	}

	return 0, http.StatusBadGateway, fmt.Errorf("could not retrieve exchange rate %s -> %s from Currency API", base, target)
}

func fetchRateAndParse(fullURL string, target string) (float64, bool, int) {
	
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return 0, false, http.StatusInternalServerError
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return 0, false, http.StatusBadGateway
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, false, resp.StatusCode
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, false, http.StatusBadGateway
	}

	rate, ok := parseRateFlexible(body, target)
	return rate, ok, http.StatusOK
}

func parseRateFlexible(b []byte, target string) (float64, bool) {
	var anyObj any
	if err := json.Unmarshal(b, &anyObj); err != nil {
		return 0, false
	}

	m, ok := anyObj.(map[string]any)
	if !ok {
		return 0, false
	}

	// direct: { "EUR": 0.086 }
	if v, ok := m[target]; ok {
		if f, ok := toFloat(v); ok {
			return f, true
		}
	}

	// common keys: { "rate": 0.086 } etc.
	for _, key := range []string{"rate", "exchangeRate", "value", "result"} {
		if v, ok := m[key]; ok {
			if f, ok := toFloat(v); ok {
				return f, true
			}
		}
	}

	// nested: { "rates": { "EUR": 0.086 } }
	if v, ok := m["rates"]; ok {
		if mm, ok := v.(map[string]any); ok {
			if vv, ok := mm[target]; ok {
				if f, ok := toFloat(vv); ok {
					return f, true
				}
			}
		}
	}

	// nested: { "data": { "EUR": 0.086 } }
	if v, ok := m["data"]; ok {
		if mm, ok := v.(map[string]any); ok {
			if vv, ok := mm[target]; ok {
				if f, ok := toFloat(vv); ok {
					return f, true
				}
			}
		}
	}

	return 0, false
}

func toFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case string:
		var f float64
		_, err := fmt.Sscanf(x, "%f", &f)
		if err == nil {
			return f, true
		}
	}
	return 0, false
}