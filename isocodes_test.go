package isocodes

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestCountryCode_JSONRoundTrip(t *testing.T) {
	for _, want := range ListCountryCodes() {
		b, err := json.Marshal(want)
		if err != nil {
			t.Fatalf("Marshal(%v): %v", want, err)
		}

		var got CountryCode
		if err := json.Unmarshal(b, &got); err != nil {
			t.Fatalf("Unmarshal(%s): %v", b, err)
		}

		if got != want {
			t.Fatalf("round trip mismatch: got %v, want %v", got, want)
		}
	}
}

func TestCurrencyCode_JSONRoundTrip(t *testing.T) {
	for _, want := range ListCurrencyCodes() {
		b, err := json.Marshal(want)
		if err != nil {
			t.Fatalf("Marshal(%v): %v", want, err)
		}

		var got CurrencyCode
		if err := json.Unmarshal(b, &got); err != nil {
			t.Fatalf("Unmarshal(%s): %v", b, err)
		}

		if got != want {
			t.Fatalf("round trip mismatch: got %v, want %v", got, want)
		}
	}
}

func TestCountryCode_Details(t *testing.T) {
	d := US.Details()
	if d.Alpha2 != "US" || d.Alpha3 != "USA" || d.Number != "840" {
		t.Fatalf("unexpected details: %+v", d)
	}

	if got := CountryCode(0).Details(); got != (CountryCodeDetails{}) {
		t.Fatalf("invalid code should return zero details, got %+v", got)
	}
}

func TestCountryCode_IsValid(t *testing.T) {
	if !US.IsValid() {
		t.Fatal("US should be valid")
	}

	if CountryCode(0).IsValid() {
		t.Fatal("zero code should be invalid")
	}
}

func TestCountryCodeFromAlpha3(t *testing.T) {
	tests := map[string]struct {
		in      string
		want    CountryCode
		wantErr error
	}{
		"USA":     {"USA", US, nil},
		"lower":   {"usa", US, nil},
		"GBR":     {"GBR", GB, nil},
		"tooLong": {"USAA", 0, ErrInvalidStringCode},
		"unknown": {"ZZZ", 0, ErrInvalidStringCode},
		"empty":   {"", 0, ErrInvalidStringCode},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := CountryCodeFromAlpha3(tc.in)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("got = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCountryCodeFromNumber(t *testing.T) {
	got, err := CountryCodeFromNumber("840")
	if err != nil || got != US {
		t.Fatalf("got = %v, err = %v", got, err)
	}

	if _, err := CountryCodeFromNumber("000"); !errors.Is(err, ErrInvalidStringCode) {
		t.Fatalf("expected ErrInvalidStringCode, got %v", err)
	}
}

func TestMustStringToCountryCode(t *testing.T) {
	if got := MustStringToCountryCode("us"); got != US {
		t.Fatalf("got = %v", got)
	}

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on invalid code")
		}
	}()
	MustStringToCountryCode("zz")
}

func TestListCountries(t *testing.T) {
	got := ListCountries()
	if len(got) != len(ListCountryCodes()) {
		t.Fatalf("len = %d, want %d", len(got), len(ListCountryCodes()))
	}

	for i := 1; i < len(got); i++ {
		if got[i-1].Alpha2 > got[i].Alpha2 {
			t.Fatalf("not sorted at %d: %q > %q", i, got[i-1].Alpha2, got[i].Alpha2)
		}
	}
}

func TestCurrencyCode_Decimals(t *testing.T) {
	tests := map[CurrencyCode]int{USD: 2, JPY: 0, BHD: 3}
	for code, want := range tests {
		if got := code.Decimals(); got != want {
			t.Fatalf("%v.Decimals() = %d, want %d", code, got, want)
		}
	}
}

func TestCurrencyCode_IsValid(t *testing.T) {
	if !USD.IsValid() {
		t.Fatal("USD should be valid")
	}

	if CurrencyCode(0).IsValid() {
		t.Fatal("zero code should be invalid")
	}
}

func TestCurrencyCodeFromNumber(t *testing.T) {
	got, err := CurrencyCodeFromNumber("840")
	if err != nil || got != USD {
		t.Fatalf("got = %v, err = %v", got, err)
	}

	if _, err := CurrencyCodeFromNumber("0000"); !errors.Is(err, ErrInvalidStringCode) {
		t.Fatalf("expected ErrInvalidStringCode, got %v", err)
	}
}

func TestMustStringToCurrencyCode(t *testing.T) {
	if got := MustStringToCurrencyCode("usd"); got != USD {
		t.Fatalf("got = %v", got)
	}

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on invalid code")
		}
	}()
	MustStringToCurrencyCode("zzz")
}

func TestListCurrencies(t *testing.T) {
	got := ListCurrencies()
	if len(got) != len(ListCurrencyCodes()) {
		t.Fatalf("len = %d, want %d", len(got), len(ListCurrencyCodes()))
	}

	for i := 1; i < len(got); i++ {
		if got[i-1].Code > got[i].Code {
			t.Fatalf("not sorted at %d: %q > %q", i, got[i-1].Code, got[i].Code)
		}
	}
}

func TestListReturnsCopy(t *testing.T) {
	a := ListCountryCodes()
	if len(a) == 0 {
		t.Fatal("empty list")
	}
	a[0] = CountryCode(0)

	b := ListCountryCodes()
	if b[0] == 0 {
		t.Fatal("ListCountryCodes returned a shared backing array")
	}
}

func BenchmarkCountryCode_String(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = US.String()
	}
}

func BenchmarkStringToCountryCode(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = StringToCountryCode("US")
	}
}

func BenchmarkListCountryCodes(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = ListCountryCodes()
	}
}

func BenchmarkCurrencyCode_String(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = USD.String()
	}
}
