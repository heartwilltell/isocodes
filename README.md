# isocodes

Fast, zero-dependency ISO country and currency codes as Go constants.

[![Go Report Card](https://goreportcard.com/badge/github.com/heartwilltell/isocodes)](https://goreportcard.com/report/github.com/heartwilltell/isocodes)
[![Go Reference](https://pkg.go.dev/badge/github.com/heartwilltell/isocodes.svg)](https://pkg.go.dev/github.com/heartwilltell/isocodes)
[![Build](https://github.com/heartwilltell/isocodes/actions/workflows/pr.yml/badge.svg)](https://github.com/heartwilltell/isocodes/actions/workflows/pr.yml)
[![codecov](https://codecov.io/gh/heartwilltell/isocodes/branch/main/graph/badge.svg?token=JFY9EQ4F2A)](https://codecov.io/gh/heartwilltell/isocodes)

`isocodes` provides every [ISO 3166-1](https://en.wikipedia.org/wiki/ISO_3166-1)
country code and every [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217)
currency code as typed Go constants, together with their alphabetic, numeric,
name and emoji-flag representations.

Codes are backed by a single `byte`, lookups are served from fixed-size arrays
(no map hashing on the hot path), and the package has **no third-party
dependencies**.

## Features

- ISO 3166-1 country codes (Alpha-2, Alpha-3, numeric, name, emoji flag).
- ISO 4217 currency codes (alphabetic, numeric, name, emoji flag, minor-unit decimals).
- Allocation-free `String`, `Name`, `Number`, `Alpha3`, `Flag` and `Decimals` accessors.
- Round-trippable `encoding/json` (`Marshaler`/`Unmarshaler`) and
  `encoding/text` (`TextMarshaler`/`TextUnmarshaler`) support.
- Reverse lookups by Alpha-3 and numeric code.
- `IsValid`, `Details`, and sorted `List*` helpers.

## Install

```sh
go get github.com/heartwilltell/isocodes
```

Requires Go 1.23 or newer.

## Usage

### Countries

```go
package main

import (
	"fmt"

	"github.com/heartwilltell/isocodes"
)

func main() {
	c := isocodes.US

	fmt.Println(c.String()) // US
	fmt.Println(c.Alpha3()) // USA
	fmt.Println(c.Number()) // 840
	fmt.Println(c.Name())   // United States of America
	fmt.Println(c.Flag())   // 🇺🇸

	// Parse from any representation.
	byAlpha2, _ := isocodes.StringToCountryCode("gb")    // case-insensitive
	byAlpha3, _ := isocodes.CountryCodeFromAlpha3("GBR")
	byNumber, _ := isocodes.CountryCodeFromNumber("826")
	fmt.Println(byAlpha2 == byAlpha3 && byAlpha3 == byNumber) // true

	// MustStringToCountryCode panics on invalid input — handy for package-level vars.
	var home = isocodes.MustStringToCountryCode("UA")
	fmt.Println(home.Name()) // Ukraine
}
```

### Currencies

```go
usd := isocodes.USD

fmt.Println(usd.String())   // USD
fmt.Println(usd.Number())   // 840
fmt.Println(usd.Name())     // United States dollar
fmt.Println(usd.Decimals()) // 2

fmt.Println(isocodes.JPY.Decimals()) // 0
fmt.Println(isocodes.BHD.Decimals()) // 3

byNumber, _ := isocodes.CurrencyCodeFromNumber("978")
fmt.Println(byNumber) // EUR
```

### JSON

```go
type Account struct {
	Country  isocodes.CountryCode  `json:"country"`
	Currency isocodes.CurrencyCode `json:"currency"`
}

b, _ := json.Marshal(Account{Country: isocodes.DE, Currency: isocodes.EUR})
fmt.Println(string(b)) // {"country":"DE","currency":"EUR"}

var a Account
_ = json.Unmarshal(b, &a) // round-trips back to DE / EUR
```

### Enumerating and validating

```go
for _, c := range isocodes.ListCountryCodes() {
	fmt.Println(c, c.Name())
}

// Details for every country / currency, sorted by code.
details := isocodes.ListCountries()
currencies := isocodes.ListCurrencies()

fmt.Println(isocodes.US.IsValid())          // true
fmt.Println(isocodes.CountryCode(0).IsValid()) // false
```

## Performance

Accessors index into a pre-built array keyed by the code's `byte` value, so the
common path is hash-free and allocation-free:

```
BenchmarkCountryCode_String-4    1000000000    0.31 ns/op    0 B/op    0 allocs/op
BenchmarkStringToCountryCode-4     91476438   13.28 ns/op    0 B/op    0 allocs/op
```

## License

[MIT License](LICENSE).
