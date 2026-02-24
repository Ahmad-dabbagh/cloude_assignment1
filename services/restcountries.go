package services

import (
	"assignment1/structs"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// IMPORTANT: لا تعتمد على handler هنا
const RESTCOUNTRIES_BASE = "http://129.241.150.113:8080/v3.1"

func CheckRestCountriesStatus() int {
	url := RESTCOUNTRIES_BASE + "/alpha/no"

	req, _ := http.NewRequest(http.MethodGet, url, nil)
	resp, err := httpClient.Do(req)
	if err != nil {
		return http.StatusServiceUnavailable
	}
	defer resp.Body.Close()

	return resp.StatusCode
}

func GetCountryInfoByAlpha2(alpha2 string) (structs.CountryInternal, int, error) {
	url := RESTCOUNTRIES_BASE + "/alpha/" + strings.ToLower(alpha2)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return structs.CountryInternal{}, http.StatusInternalServerError, err
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return structs.CountryInternal{}, http.StatusBadGateway, errors.New("failed to call RestCountries API")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return structs.CountryInternal{}, resp.StatusCode, fmt.Errorf("RestCountries API returned status %d", resp.StatusCode)
	}

	var arr []structs.RestCountriesCountry
	if err := json.NewDecoder(resp.Body).Decode(&arr); err != nil {
		return structs.CountryInternal{}, http.StatusBadGateway, errors.New("invalid JSON from RestCountries API")
	}
	if len(arr) == 0 {
		return structs.CountryInternal{}, http.StatusBadGateway, errors.New("empty response from RestCountries API")
	}

	c := arr[0]
	out := structs.CountryInternal{
		Name:       c.Name.Common,
		Continents: c.Continents,
		Population: c.Population,
		Area:       c.Area,
		Languages:  c.Languages,
		Borders:    c.Borders,
		FlagPNG:    c.Flags.PNG,
		Capital:    firstOrEmpty(c.Capital),
	}

	// base currency = first key in currencies map
	for k := range c.Currencies {
		out.BaseCurrency = k
		break
	}

	return out, http.StatusOK, nil
}

func GetNeighborCurrenciesByAlpha3Codes(alpha3Codes []string) ([]string, int, error) {
	if len(alpha3Codes) == 0 {
		return []string{}, http.StatusOK, nil
	}

	codes := strings.Join(alpha3Codes, ",")
	url := RESTCOUNTRIES_BASE + "/alpha?codes=" + codes

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, http.StatusBadGateway, errors.New("failed to call RestCountries API (neighbors)")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, resp.StatusCode, fmt.Errorf("RestCountries API returned status %d (neighbors)", resp.StatusCode)
	}

	var arr []structs.RestCountriesCountry
	if err := json.NewDecoder(resp.Body).Decode(&arr); err != nil {
		return nil, http.StatusBadGateway, errors.New("invalid JSON from RestCountries API (neighbors)")
	}

	seen := map[string]bool{}
	var currencies []string

	for _, c := range arr {
		cur := ""
		for k := range c.Currencies {
			cur = k
			break
		}
		if cur != "" && !seen[cur] {
			seen[cur] = true
			currencies = append(currencies, cur)
		}
	}

	return currencies, http.StatusOK, nil
}

func firstOrEmpty(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}