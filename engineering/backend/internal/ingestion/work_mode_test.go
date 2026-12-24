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
		name           string
		market         string
		countryCode    string
		want           models.JobMarket
		wantOverridden bool
	}{
		{"local with Sri Lanka", "local", "LK", models.JobMarketLocal, false},
		{"foreign with another country", "foreign", "AE", models.JobMarketForeign, false},
		{"trims and lower-cases foreign", " Foreign ", "AE", models.JobMarketForeign, false},
		{"lower-cases local", "LOCAL", "LK", models.JobMarketLocal, false},
		{"local with another country is foreign", "local", "GB", models.JobMarketForeign, true},
		{"foreign with Sri Lanka is local", "foreign", "LK", models.JobMarketLocal, true},
		{"the contradiction is found whatever the case", " LOCAL ", "AE", models.JobMarketForeign, true},
		{"invalid job market, foreign country", "overseas", "AE", models.JobMarketForeign, false},
		{"empty job market, foreign country", "", "QA", models.JobMarketForeign, false},
		{"invalid job market, Sri Lanka", "overseas", "LK", models.JobMarketLocal, false},
		{"empty job market, Sri Lanka", "", "LK", models.JobMarketLocal, false},
		{"foreign without a country", " Foreign ", "", models.JobMarketForeign, false},
		{"local without a country", "LOCAL", "", models.JobMarketLocal, false},
		{"invalid job market, no country", "overseas", "", models.JobMarketLocal, false},
		{"empty job market, no country", "", "", models.JobMarketLocal, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, overridden := normalizeJobMarket(tt.market, tt.countryCode)
			if got != tt.want {
				t.Errorf("normalizeJobMarket(%q, %q) = %q, want %q", tt.market, tt.countryCode, got, tt.want)
			}
			if overridden != tt.wantOverridden {
				t.Errorf("normalizeJobMarket(%q, %q) overridden = %v, want %v", tt.market, tt.countryCode, overridden, tt.wantOverridden)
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
		{"a placeholder code is not a country", "QQ", ""},
		{"the unknown-region code is not a country", "ZZ", ""},
		{"a private-use code is not a country", "AA", ""},
		{"a group of countries is not a country", "EU", ""},
		{"a placeholder in lower case", "zz", ""},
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

// The schema enum is built from the model constants, so a renamed or added
// market reaches the LLM without a second edit.
func TestSchemaJobMarketEnum(t *testing.T) {
	metaData := Schema["properties"].(map[string]any)["meta_data"].(map[string]any)
	jobMarket := metaData["properties"].(map[string]any)["job_market"].(map[string]any)
	got := jobMarket["enum"].([]string)

	want := []string{string(models.JobMarketLocal), string(models.JobMarketForeign)}
	if len(got) != len(want) {
		t.Fatalf("job_market enum = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("job_market enum = %v, want %v", got, want)
		}
	}
}
