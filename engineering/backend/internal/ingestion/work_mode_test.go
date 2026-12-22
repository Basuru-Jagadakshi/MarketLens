package ingestion

import (
	"testing"

	"marketlens-go-backend/internal/models"
)

func TestNormalizeWorkMode(t *testing.T) {
	tests := []struct {
		in   string
		want models.WorkMode
	}{
		{"remote", models.WorkModeRemote},
		{"Remote", models.WorkModeRemote},
		{" HYBRID ", models.WorkModeHybrid},
		{"onsite", models.WorkModeOnsite},
		{"on-site", models.WorkModeOnsite},
		{"", models.WorkModeOnsite},
		{"work from home", models.WorkModeOnsite},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := normalizeWorkMode(tt.in); got != tt.want {
				t.Errorf("normalizeWorkMode(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestNormalizeJobMarket(t *testing.T) {
	tests := []struct {
		name        string
		market      string
		countryCode string
		want        models.JobMarket
	}{
		{"local", "local", "LK", models.JobMarketLocal},
		{"foreign", "foreign", "AE", models.JobMarketForeign},
		{"trims and lower-cases foreign", " Foreign ", "", models.JobMarketForeign},
		{"lower-cases local", "LOCAL", "", models.JobMarketLocal},
		{"a valid job market wins over the country", "local", "AE", models.JobMarketLocal},
		{"invalid job market, foreign country", "overseas", "AE", models.JobMarketForeign},
		{"empty job market, foreign country", "", "QA", models.JobMarketForeign},
		{"invalid job market, Sri Lanka", "overseas", "LK", models.JobMarketLocal},
		{"empty job market, Sri Lanka", "", "LK", models.JobMarketLocal},
		{"invalid job market, no country", "overseas", "", models.JobMarketLocal},
		{"empty job market, no country", "", "", models.JobMarketLocal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalizeJobMarket(tt.market, tt.countryCode); got != tt.want {
				t.Errorf("normalizeJobMarket(%q, %q) = %q, want %q", tt.market, tt.countryCode, got, tt.want)
			}
		})
	}
}

func TestNormalizeCountryCode(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"alpha-2 code", "LK", "LK"},
		{"lower case", "ae", "AE"},
		{"mixed case and spaces", "  Qa ", "QA"},
		{"UK is reserved for the United Kingdom, ISO uses GB", "UK", "GB"},
		{"UK in lower case", "uk", "GB"},
		{"alpha-3 code", "GBR", "GB"},
		{"alpha-3 code in lower case", "are", "AE"},
		{"another alpha-3 code", "USA", "US"},
		{"numeric code", "840", "US"},
		{"retired code is replaced", "BU", "MM"},
		{"well-formed code that is not a country is left to the country table", "QQ", "QQ"},
		{"empty", "", ""},
		{"blank", "   ", ""},
		{"made-up three-letter code", "UAE", ""},
		{"another made-up code", "KSA", ""},
		{"country name", "Sri Lanka", ""},
		{"one letter", "L", ""},
		{"letter and digit", "L1", ""},
		{"digit and letter", "1K", ""},
		{"non-ASCII", "Å", ""},
		{"region with no alpha-2 code", "001", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalizeCountryCode(tt.in); got != tt.want {
				t.Errorf("normalizeCountryCode(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
