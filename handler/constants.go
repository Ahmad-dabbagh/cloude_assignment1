package handler

const (
	VERSION = "v1"

	ROOT_PATH     = "/countryinfo/" + VERSION + "/"
	STATUS_PATH   = ROOT_PATH + "status/"
	INFO_PATH     = ROOT_PATH + "info/"
	EXCHANGE_PATH = ROOT_PATH + "exchange/"

	CONTENT_TYPE_JSON = "application/json"
	CONTENT_TYPE_TEXT = "text/plain; charset=utf-8"

	RESTCOUNTRIES_BASE = "http://129.241.150.113:8080/v3.1"
	CURRENCY_BASE      = "http://129.241.150.113:9090/currency"
)