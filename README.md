```markdown
# CountryInfo Service – REST API (Assignment 1)

This project implements a REST web service in Go that aggregates and recombines data from two external services:

- REST Countries API  
  http://129.241.150.113:8080/v3.1/

- Currency API  
  http://129.241.150.113:9090/currency/

The service exposes a simplified client-facing API that combines country information with real-time currency exchange rates of neighbouring countries.

The implementation strictly uses the Go standard library (no third-party libraries).

---

## Architecture

The project follows a layered structure:

main → handler → services → structs

- main  
  Starts the HTTP server and registers routes.

- handler  
  Defines HTTP endpoints and request/response handling.

- services  
  Communicates with third-party APIs and processes data.

- structs  
  Shared data models for JSON encoding/decoding.

Dependencies flow in one direction only to avoid import cycles.

---

## Base Path

/countryinfo/v1/

---

## Endpoints

### 1. Diagnostics Endpoint

GET /countryinfo/v1/status/

Returns the availability of dependent services and uptime.

Example response:

{
  "restcountriesapi": 200,
  "currenciesapi": 200,
  "version": "v1",
  "uptime": 42
}

---

### 2. Country Info Endpoint

GET /countryinfo/v1/info/{two_letter_country_code}

Example:

GET /countryinfo/v1/info/no

Example response:

{
  "name": "Norway",
  "continents": ["Europe"],
  "population": 5379475,
  "area": 386224,
  "languages": {
    "nno": "Norwegian Nynorsk",
    "nob": "Norwegian Bokmål",
    "smi": "Sami"
  },
  "borders": ["FIN", "SWE", "RUS"],
  "flag": "https://flagcdn.com/w320/no.png",
  "capital": "Oslo"
}

---

### 3. Exchange Endpoint

GET /countryinfo/v1/exchange/{two_letter_country_code}

Example:

GET /countryinfo/v1/exchange/no

Example response:

{
  "country": "Norway",
  "base-currency": "NOK",
  "exchange-rates": {
    "EUR": 0.086536,
    "SEK": 0.914075,
    "RUB": 7.711945
  }
}

Exchange rates are dynamically retrieved from the Currency API for all neighbouring countries.

---

## Running Locally

1. Navigate to the project directory:

cd ob1

2. Ensure modules are tidy:

go mod tidy

3. Run the service:

go run .

If the environment variable PORT is not set, the service defaults to:

http://localhost:8080

---

## Testing the Service

Using browser or curl:

http://localhost:8080/countryinfo/v1/status/
http://localhost:8080/countryinfo/v1/info/no
http://localhost:8080/countryinfo/v1/exchange/no

Example with curl:

curl http://localhost:8080/countryinfo/v1/status/

---

## Error Handling

- Invalid country codes return 400 Bad Request.
- Third-party API failures return appropriate 5xx responses.
- All external HTTP requests use timeouts.
- JSON parsing errors are handled gracefully.
- Partial exchange-rate failures do not crash the entire request.

---

## Deployment (Render)

The service is designed for deployment on Render.

The server reads the port from:

os.Getenv("PORT")

Render automatically provides this variable.

Deployment steps:

1. Push the project to a GitHub repository.
2. Create a new Web Service on Render.
3. Build command:
   go build -o app
4. Start command:
   ./app
5. Ensure PORT is used (already implemented).

---

## Design Considerations

- Minimal number of external API calls (batch calls for neighbours).
- No third-party dependencies.
- Clear separation of concerns.
- Dynamic data retrieval (no static datasets embedded).
- Layered architecture prevents circular imports.

---

## Possible Improvements

- Add caching for exchange rates.
- Add structured logging.
- Add middleware.
- Add rate limiting.
- Add automated tests.

---
## AI usage 
AI was used to improve English phrasing 
helping to a better understanding of the assignment 
## Author

Assignment 1 – Ahmad Dabbagh NTNU  
Individual implementation using Go standard library only.
```
