package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"marketlens-go-backend/internal/models"
)

func TestParseAnalyticsQuery(t *testing.T) {
	gin.SetMode(gin.TestMode)
	local, foreign := models.JobMarketLocal, models.JobMarketForeign
	const dates = "from-date=2026-09-01&to-date=2026-09-30"

	tests := []struct {
		name       string
		query      string
		wantStatus int
		wantMarket *models.JobMarket
		wantLabel  string
	}{
		{"no job-market counts both markets", dates, http.StatusOK, nil, "all"},
		{"all counts both markets", dates + "&job-market=all", http.StatusOK, nil, "all"},
		{"local", dates + "&job-market=local", http.StatusOK, &local, "local"},
		{"foreign", dates + "&job-market=foreign", http.StatusOK, &foreign, "foreign"},
		{"case is ignored", dates + "&job-market=Foreign", http.StatusOK, &foreign, "foreign"},
		{"unknown job-market", dates + "&job-market=abroad", http.StatusBadRequest, nil, ""},
		{"missing dates", "job-market=local", http.StatusBadRequest, nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/?"+tt.query, nil)

			q, ok := parseAnalyticsQuery(c)

			if ok != (tt.wantStatus == http.StatusOK) {
				t.Fatalf("ok = %v, want %v", ok, tt.wantStatus == http.StatusOK)
			}
			if !ok {
				if w.Code != tt.wantStatus {
					t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
				}
				return
			}
			switch {
			case tt.wantMarket == nil && q.Filter.JobMarket != nil:
				t.Errorf("job market = %q, want none", *q.Filter.JobMarket)
			case tt.wantMarket != nil && (q.Filter.JobMarket == nil || *q.Filter.JobMarket != *tt.wantMarket):
				t.Errorf("job market = %v, want %q", q.Filter.JobMarket, *tt.wantMarket)
			}
			if q.MarketStr != tt.wantLabel {
				t.Errorf("market label = %q, want %q", q.MarketStr, tt.wantLabel)
			}
			if q.Filter.From.Format("2006-01-02") != "2026-09-01" || q.Filter.To.Format("2006-01-02") != "2026-09-30" {
				t.Errorf("filter dates = %v to %v", q.Filter.From, q.Filter.To)
			}
		})
	}
}

func TestParseJobMarketQuery(t *testing.T) {
	gin.SetMode(gin.TestMode)
	local := models.JobMarketLocal

	tests := []struct {
		name       string
		query      string
		wantOK     bool
		wantMarket *models.JobMarket
	}{
		{"absent counts both markets", "", true, nil},
		{"local", "job-market=local", true, &local},
		{"unknown", "job-market=abroad", false, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/?"+tt.query, nil)

			market, ok := parseJobMarketQuery(c)

			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tt.wantOK)
			}
			if !ok && w.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", w.Code)
			}
			if (market == nil) != (tt.wantMarket == nil) || (market != nil && *market != *tt.wantMarket) {
				t.Errorf("market = %v, want %v", market, tt.wantMarket)
			}
		})
	}
}

// The market label rides along in every analytics response, including the
// dashboard card numbers, which keep their own fields at the top level.
func TestDashboardCardDataResponse_JSON(t *testing.T) {
	body, err := json.Marshal(dashboardCardDataResponse{
		JobMarket:         "local",
		DashboardCardData: models.DashboardCardData{SourceCount: 2, AllTimeVacancyCount: 30, IndustryCount: 4},
	})
	if err != nil {
		t.Fatalf("Marshal() error: %v", err)
	}
	const want = `{"job_market":"local","source_count":2,"all_time_vacancy_count":30,"industry_count":4}`
	if string(body) != want {
		t.Errorf("body = %s, want %s", body, want)
	}
}
