package mcpserver

import (
	"testing"

	"marketlens-go-backend/internal/models"
)

func TestAnalyticsFilter(t *testing.T) {
	local, foreign := models.JobMarketLocal, models.JobMarketForeign

	tests := []struct {
		name       string
		from, to   string
		jobMarket  string
		wantMarket *models.JobMarket
		wantErr    bool
	}{
		{"no job market defaults to local", "2026-09-01", "2026-09-30", "", &local, false},
		{"blank job market defaults to local", "2026-09-01", "2026-09-30", "  ", &local, false},
		{"local", "2026-09-01", "2026-09-30", "local", &local, false},
		{"foreign", "2026-09-01", "2026-09-30", "foreign", &foreign, false},
		{"all counts both markets", "2026-09-01", "2026-09-30", "all", nil, false},
		{"unknown job market", "2026-09-01", "2026-09-30", "abroad", nil, true},
		{"missing date", "", "2026-09-30", "local", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := analyticsFilter(tt.from, tt.to, tt.jobMarket)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if (f.JobMarket == nil) != (tt.wantMarket == nil) || (f.JobMarket != nil && *f.JobMarket != *tt.wantMarket) {
				t.Errorf("job market = %v, want %v", f.JobMarket, tt.wantMarket)
			}
			if f.From.Format("2006-01-02") != tt.from || f.To.Format("2006-01-02") != tt.to {
				t.Errorf("dates = %v to %v", f.From, f.To)
			}
		})
	}
}
