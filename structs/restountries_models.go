package structs

type RestCountriesCountry struct {
	Name struct {
		Common string `json:"common"`
	} `json:"name"`

	Continents []string          `json:"continents"`
	Population int               `json:"population"`
	Area       float64           `json:"area"`
	Languages  map[string]string `json:"languages"`
	Borders    []string          `json:"borders"`

	Flags struct {
		PNG string `json:"png"`
	} `json:"flags"`

	Capital []string `json:"capital"`

	// currencies is a map like: {"NOK":{"name":"Norwegian krone","symbol":"kr"}}
	Currencies map[string]any `json:"currencies"`
}

// Internal normalized model for our service logic
type CountryInternal struct {
	Name         string
	Continents   []string
	Population   int
	Area         float64
	Languages    map[string]string
	Borders      []string
	FlagPNG      string
	Capital      string
	BaseCurrency string
}