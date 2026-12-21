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

func TestNormalizeJobScope(t *testing.T) {
	tests := []struct {
		name        string
		scope       string
		countryCode string
		want        models.JobScope
	}{
		{"local", "local", "LK", models.JobScopeLocal},
		{"foreign", "foreign", "AE", models.JobScopeForeign},
		{"trims and lower-cases foreign", " Foreign ", "", models.JobScopeForeign},
		{"lower-cases local", "LOCAL", "", models.JobScopeLocal},
		{"a valid scope wins over the country", "local", "AE", models.JobScopeLocal},
		{"invalid scope, foreign country", "overseas", "AE", models.JobScopeForeign},
		{"empty scope, foreign country", "", "QA", models.JobScopeForeign},
		{"invalid scope, Sri Lanka", "overseas", "LK", models.JobScopeLocal},
		{"empty scope, Sri Lanka", "", "LK", models.JobScopeLocal},
		{"invalid scope, no country", "overseas", "", models.JobScopeLocal},
		{"empty scope, no country", "", "", models.JobScopeLocal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalizeJobScope(tt.scope, tt.countryCode); got != tt.want {
				t.Errorf("normalizeJobScope(%q, %q) = %q, want %q", tt.scope, tt.countryCode, got, tt.want)
			}
		})
	}
}

func TestNormalizeCountryCode(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"LK", "LK"},
		{"ae", "AE"},
		{"  Qa ", "QA"},
		{"UK", "GB"},
		{"uk", "GB"},
		{"", ""},
		{"   ", ""},
		{"UAE", ""},
		{"Sri Lanka", ""},
		{"L", ""},
		{"L1", ""},
		{"1K", ""},
		{"Å", ""},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := normalizeCountryCode(tt.in); got != tt.want {
				t.Errorf("normalizeCountryCode(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
