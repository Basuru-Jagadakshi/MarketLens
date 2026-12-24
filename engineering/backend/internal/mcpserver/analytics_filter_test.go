package mcpserver

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"marketlens-go-backend/internal/models"
	"marketlens-go-backend/internal/repositories"
	"marketlens-go-backend/internal/service"
	"marketlens-go-backend/internal/testutil"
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

func TestWithJobMarket(t *testing.T) {
	local, foreign := models.JobMarketLocal, models.JobMarketForeign
	type row struct {
		Name  string `json:"name"`
		Count int    `json:"count"`
	}

	tests := []struct {
		name       string
		value      any
		market     *models.JobMarket
		wantMarket string
		wantKeys   []string
	}{
		{"a list is wrapped in items", []row{{"a", 1}}, &local, "local", []string{"items"}},
		{"an empty list", []row{}, &foreign, "foreign", []string{"items"}},
		{"a map keeps its fields", map[string]any{"total": 3}, &foreign, "foreign", []string{"total"}},
		{"a struct keeps its fields", &row{"a", 1}, &local, "local", []string{"name", "count"}},
		{"both markets", []row{{"a", 1}}, nil, "all", []string{"items"}},
		{"no value", nil, &local, "local", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := withJobMarket(tt.value, models.AnalyticsFilter{JobMarket: tt.market})
			if err != nil {
				t.Fatalf("withJobMarket() error: %v", err)
			}
			if got["job_market"] != tt.wantMarket {
				t.Errorf("job_market = %v, want %q", got["job_market"], tt.wantMarket)
			}
			for _, key := range tt.wantKeys {
				if _, ok := got[key]; !ok {
					t.Errorf("result lost the %q field: %v", key, got)
				}
			}
			if len(got) != len(tt.wantKeys)+1 {
				t.Errorf("result has %d fields, want %d: %v", len(got), len(tt.wantKeys)+1, got)
			}
		})
	}

	t.Run("the original map is not changed", func(t *testing.T) {
		in := map[string]any{"total": 3}
		if _, err := withJobMarket(in, models.AnalyticsFilter{JobMarket: &local}); err != nil {
			t.Fatalf("withJobMarket() error: %v", err)
		}
		if _, ok := in["job_market"]; ok {
			t.Errorf("input map was changed: %v", in)
		}
	})
}

// Statistics tools report the market they counted, whether they return a list
// or a map. The vacancy trend is not tried here: its queries need Postgres.
func TestStatisticsTools_ReportJobMarket(t *testing.T) {
	svcs := service.NewServices(repositories.NewStore(testutil.SetupTestDB(t)))
	session := connectInMemory(t, New(context.Background(), svcs, nil), nil)

	const dates = `"from_date": "2026-09-01", "to_date": "2026-09-30"`
	tests := []struct {
		name string
		tool string
		args string
		want string
	}{
		{"map result, market omitted", "get_vacancy_total", `{` + dates + `}`, "local"},
		{"map result, foreign", "get_vacancy_total", `{` + dates + `, "job_market": "foreign"}`, "foreign"},
		{"map result, all", "get_vacancy_total", `{` + dates + `, "job_market": "all"}`, "all"},
		{"list result", "get_occupations_by_date_range", `{` + dates + `, "job_market": "foreign"}`, "foreign"},
		{"list result, market omitted", "get_industries_by_date_range", `{` + dates + `}`, "local"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var args map[string]any
			if err := json.Unmarshal([]byte(tt.args), &args); err != nil {
				t.Fatalf("bad test arguments: %v", err)
			}
			res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: tt.tool, Arguments: args})
			if err != nil {
				t.Fatalf("CallTool() error: %v", err)
			}
			if res.IsError {
				t.Fatalf("tool returned an error: %v", res.Content)
			}
			if got := stringField(t, res, "job_market"); got != tt.want {
				t.Errorf("job_market = %q, want %q", got, tt.want)
			}
		})
	}
}
