package models

// RestCountry matches only the fields we need from restcountries.com
type RestCountry struct {
	Name struct {
		Common string `json:"common"`
	} `json:"name"`
	Capital    []string                       `json:"capital"`
	Population int64                          `json:"population"`
	Currencies map[string]RestCountryCurrency `json:"currencies"`
}

type RestCountryCurrency struct {
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
}

// Country is the trimmed response served by our API.
type Country struct {
	Name       string `json:"name"`
	Capital    string `json:"capital"`
	Currency   string `json:"currency"`
	Population int64  `json:"population"`
}
