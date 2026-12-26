package service

import (
	"errors"
	"testing"
	"time"

	"marketlens-go-backend/internal/models"
)

func TestValidateJobMarket(t *testing.T) {
	local := models.JobMarketLocal
	foreign := models.JobMarketForeign
	unknown := models.JobMarket("remote")
	empty := models.JobMarket("")

	tests := []struct {
		name    string
		market  *models.JobMarket
		wantErr bool
	}{
		{"nil counts both markets", nil, false},
		{"local", &local, false},
		{"foreign", &foreign, false},
		{"unknown market", &unknown, true},
		{"empty market", &empty, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateJobMarket(tt.market)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateJobMarket() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && !errors.Is(err, ErrValidation) {
				t.Errorf("error %v is not a validation error", err)
			}
		})
	}
}

func TestValidateAnalyticsFilter(t *testing.T) {
	from := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 9, 30, 0, 0, 0, 0, time.UTC)
	foreign := models.JobMarketForeign
	unknown := models.JobMarket("remote")

	tests := []struct {
		name    string
		filter  models.AnalyticsFilter
		wantErr bool
	}{
		{"valid range and market", models.AnalyticsFilter{From: from, To: to, JobMarket: &foreign}, false},
		{"valid range, both markets", models.AnalyticsFilter{From: from, To: to}, false},
		{"to before from", models.AnalyticsFilter{From: to, To: from}, true},
		{"unknown market", models.AnalyticsFilter{From: from, To: to, JobMarket: &unknown}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := validateAnalyticsFilter(tt.filter); (err != nil) != tt.wantErr {
				t.Fatalf("validateAnalyticsFilter() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestJobMarketLabel(t *testing.T) {
	local, foreign := models.JobMarketLocal, models.JobMarketForeign
	tests := []struct {
		name   string
		market *models.JobMarket
		want   string
	}{
		{"local", &local, "local"},
		{"foreign", &foreign, "foreign"},
		{"both markets", nil, "all"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := JobMarketLabel(tt.market); got != tt.want {
				t.Errorf("JobMarketLabel() = %q, want %q", got, tt.want)
			}
		})
	}
}
