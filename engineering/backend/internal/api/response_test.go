package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"syscall"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"marketlens-go-backend/internal/models"
	"marketlens-go-backend/internal/service"
)

func TestRespondRepoError_Status(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"missing row", gorm.ErrRecordNotFound, http.StatusNotFound},
		{"validation", service.ValidationErrorf("bad"), http.StatusBadRequest},
		{"unique violation", &pgconn.PgError{Code: "23505"}, http.StatusConflict},
		{"foreign key violation", &pgconn.PgError{Code: "23503"}, http.StatusConflict},
		{"transient db error", &pgconn.PgError{Code: "40001"}, http.StatusServiceUnavailable},
		{"connection reset", fmt.Errorf("query: %w", syscall.ECONNRESET), http.StatusServiceUnavailable},
		{"connection refused", &pgconn.ConnectError{}, http.StatusServiceUnavailable},
		{"dropped connection", fmt.Errorf("query: %w", io.ErrUnexpectedEOF), http.StatusServiceUnavailable},
		{"timeout", fmt.Errorf("query: %w", context.DeadlineExceeded), http.StatusServiceUnavailable},
		{"permanent postgres error", &pgconn.PgError{Code: "42P01"}, http.StatusInternalServerError},
		{"unexpected", errors.New("boom"), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			respondRepoError(c, "Failed", tt.err)
			if w.Code != tt.want {
				t.Errorf("status = %d, want %d", w.Code, tt.want)
			}
		})
	}
}

func TestParseAnalyticsQuery(t *testing.T) {
	gin.SetMode(gin.TestMode)
	local, foreign := models.JobMarketLocal, models.JobMarketForeign
	const dates = "from-date=2026-09-01&to-date=2026-09-30"

	tests := []struct {
		name       string
		query      string
		wantStatus int
		wantMarket *models.JobMarket
	}{
		{"no job-market counts both markets", dates, http.StatusOK, nil},
		{"all counts both markets", dates + "&job-market=all", http.StatusOK, nil},
		{"local", dates + "&job-market=local", http.StatusOK, &local},
		{"foreign", dates + "&job-market=foreign", http.StatusOK, &foreign},
		{"case is ignored", dates + "&job-market=Foreign", http.StatusOK, &foreign},
		{"unknown job-market", dates + "&job-market=abroad", http.StatusBadRequest, nil},
		{"missing dates", "job-market=local", http.StatusBadRequest, nil},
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
