package api

import (
	"net/http"
	"strconv"
	"time"

	"marketlens-go-backend/internal/models"
	"marketlens-go-backend/internal/service"

	"github.com/gin-gonic/gin"
)

// parseIDParam reads and validates the given path param key, writing the
// 400 response itself on failure.
func parseIDParam(c *gin.Context, key string) (uint, bool) {
	return parseIDParamMsg(c, key, "Invalid id parameter")
}

// parseIDParamMsg is parseIDParam with a caller-chosen error message, for
// the handlers that name the parent entity in their 400 (e.g. "Invalid
// major group id parameter").
func parseIDParamMsg(c *gin.Context, key, message string) (uint, bool) {
	id, err := strconv.ParseUint(c.Param(key), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": message})
		return 0, false
	}
	return uint(id), true
}

// dateRange is the parsed from-date/to-date query pair every analytics
// endpoint requires. Order validation (to >= from) is the service layer's
// job, since it's a business rule shared with the MCP tools, not a parsing
// concern.
type dateRange struct {
	FromStr string
	ToStr   string
	From    time.Time
	To      time.Time
}

// parseDateRangeQuery reads and parses the required "from-date"/"to-date"
// query params (format YYYY-MM-DD), writing the 400 response itself on any
// failure. ok is false iff it already wrote a response. The actual parsing
// lives in service.ParseDateRange, shared with the MCP tools.
func parseDateRangeQuery(c *gin.Context) (dateRange, bool) {
	fromDateStr := c.Query("from-date")
	toDateStr := c.Query("to-date")

	from, to, err := service.ParseDateRange(fromDateStr, toDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return dateRange{}, false
	}

	return dateRange{FromStr: fromDateStr, ToStr: toDateStr, From: from, To: to}, true
}

// analyticsQuery is what every analytics endpoint reads from its query string:
// the date range and job market, echoed back in the response, and the filter
// built from them.
type analyticsQuery struct {
	dateRange
	MarketStr string
	Filter    models.AnalyticsFilter
}

// jobMarketLabel is how a response names the market a query counted: the
// market itself, or "all" when the filter counts both.
func jobMarketLabel(m *models.JobMarket) string {
	if m == nil {
		return "all"
	}
	return string(*m)
}

// parseAnalyticsQuery is parseDateRangeQuery plus the optional "job-market"
// param (local, foreign or all). Leaving it out counts both markets; the
// caller decides what to show. It writes the 400 itself, so ok is false iff
// a response was already written.
func parseAnalyticsQuery(c *gin.Context) (analyticsQuery, bool) {
	dr, ok := parseDateRangeQuery(c)
	if !ok {
		return analyticsQuery{}, false
	}
	market, ok := parseJobMarketQuery(c)
	if !ok {
		return analyticsQuery{}, false
	}
	return analyticsQuery{
		dateRange: dr,
		MarketStr: jobMarketLabel(market),
		Filter:    models.AnalyticsFilter{From: dr.From, To: dr.To, JobMarket: market},
	}, true
}

// parseJobMarketQuery reads the optional "job-market" query param, writing
// the 400 itself on an unknown value.
func parseJobMarketQuery(c *gin.Context) (*models.JobMarket, bool) {
	market, err := service.ParseJobMarket(c.Query("job-market"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return nil, false
	}
	return market, true
}

// parseOptionalDateRangeQuery is parseDateRangeQuery, but treats both
// params being absent as "no date filter" (nil, nil) instead of a 400 —
// for parent-lookup/list endpoints where a date range narrows an
// otherwise-unfiltered result, rather than being mandatory like the
// analytics endpoints.
func parseOptionalDateRangeQuery(c *gin.Context) (fromDate, toDate *time.Time, ok bool) {
	if c.Query("from-date") == "" && c.Query("to-date") == "" {
		return nil, nil, true
	}
	dr, ok := parseDateRangeQuery(c)
	if !ok {
		return nil, nil, false
	}
	return &dr.From, &dr.To, true
}
