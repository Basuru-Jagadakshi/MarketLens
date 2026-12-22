package repositories_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"gorm.io/gorm"

	"marketlens-go-backend/internal/models"
	"marketlens-go-backend/internal/repositories"
	"marketlens-go-backend/internal/testutil"
)

// Every analytics query only reads and counts the jobs its filter selects, so
// the tests below share one data set:
//
//	foreign job, 7 vacancies, posted in August   (August has only a foreign job)
//	local job,   3 vacancies, posted in September
//	foreign job, 5 vacancies, posted in September
//
// All three are in occupation group A, industry subclass A and the Western
// province, and share one value of every lookup (gender, formality, ...).
// Occupation group B and industry subclass B have no jobs. The local job is
// onsite and the foreign ones are remote.

type dateRange struct{ from, to time.Time }

var (
	august    = dateRange{day(8, 1), day(8, 31)}
	september = dateRange{day(9, 1), day(9, 30)}
	augToSep  = dateRange{day(8, 1), day(9, 30)}
)

// The job market a filter selects. A nil market counts local and foreign jobs.
var (
	localMarket   = marketPtr(models.JobMarketLocal)
	foreignMarket = marketPtr(models.JobMarketForeign)
	bothMarkets   *models.JobMarket
)

func marketPtr(m models.JobMarket) *models.JobMarket { return &m }

// with turns a date range and a job market into an analytics filter.
func (r dateRange) with(market *models.JobMarket) models.AnalyticsFilter {
	return models.AnalyticsFilter{From: r.from, To: r.to, JobMarket: market}
}

// filterCase is one filter and the vacancies the shared data set gives it.
type filterCase struct {
	name   string
	filter models.AnalyticsFilter
	want   int64
}

// filterCases covers every job market over a range with local jobs, foreign
// jobs, and only foreign jobs. Each hierarchy level and breakdown holds all of
// the jobs, so the want applies to every one of them.
var filterCases = []filterCase{
	{"local jobs only", september.with(localMarket), 3},
	{"foreign jobs only", september.with(foreignMarket), 5},
	{"both markets", september.with(bothMarkets), 8},
	{"local jobs in a range with only foreign jobs", august.with(localMarket), 0},
	{"foreign jobs in a range with only foreign jobs", august.with(foreignMarket), 7},
	{"both markets over two months", augToSep.with(bothMarkets), 15},
	{"local jobs over two months", augToSep.with(localMarket), 3},
}

func day(month time.Month, d int) time.Time {
	return time.Date(2026, month, d, 0, 0, 0, 0, time.UTC)
}

// analyticsData holds the ids the tests need from the shared data set.
type analyticsData struct {
	occ occupationChain
	ind industryChain
}

func seedAnalyticsData(t *testing.T, db *gorm.DB) analyticsData {
	t.Helper()
	occ := seedOccupationChain(t, db, day(1, 1))
	ind := seedIndustryChain(t, db, day(1, 1))

	province := seedProvince(t, db, "Western")
	// Lookup breakdowns only list rows that existed by the end of their range,
	// so these are backdated like the hierarchies.
	created := day(1, 1)
	gender := models.Gender{GenderType: "Male", CreatedAt: created}
	formality := models.Formality{FormalityType: "Formal", CreatedAt: created}
	education := models.EducationLevel{Level: "Degree", CreatedAt: created}
	experience := models.Experience{Name: "1-3 years", CreatedAt: created}
	sector := models.EmploymentSector{Sector: "Private", CreatedAt: created}
	vocational := models.VocationalEducation{Level: "NVQ 4", CreatedAt: created}
	jobType := models.JobType{Type: "Full Time"}
	employer := models.Employer{Name: "Acme"}
	skill := models.Skill{Skill: "Go"}
	for _, v := range []interface{}{&gender, &formality, &education, &experience, &sector, &vocational, &jobType, &employer, &skill} {
		mustCreate(t, db, v)
	}

	seed := func(role string, vacancies int, market models.JobMarket, mode models.WorkMode, postedAt time.Time) {
		mustCreate(t, db, &models.JobPost{
			JobRole:       role,
			WorkMode:      mode,
			NoOfVacancies: vacancies,
			EmployerID:    &employer.ID,
			JobTypeID:     &jobType.ID,
			Skills:        []models.Skill{skill},
			MetaData: models.JobMetaData{
				OccupationGroupID:     &occ.groupAID,
				IndustrySubclassID:    &ind.subclassAID,
				GeoDataID:             &province,
				GenderID:              &gender.ID,
				FormalityID:           &formality.ID,
				EducationLevelID:      &education.ID,
				ExperienceID:          &experience.ID,
				EmploymentSectorID:    &sector.ID,
				VocationalEducationID: &vocational.ID,
				JobMarket:             market,
				PostedAt:              postedAt,
			},
		})
	}
	seed("august foreign", 7, models.JobMarketForeign, models.WorkModeRemote, day(8, 5).Add(12*time.Hour))
	seed("september local", 3, models.JobMarketLocal, models.WorkModeOnsite, day(9, 10).Add(12*time.Hour))
	seed("september foreign", 5, models.JobMarketForeign, models.WorkModeRemote, day(9, 12).Add(12*time.Hour))

	return analyticsData{occ: occ, ind: ind}
}

// levelCase names one row of a hierarchy: the query arguments that select it.
type levelCase struct {
	name     string
	standard string
	level    string
	id       uint
}

// allLevels lists every level of both hierarchies; each has the jobs above
// somewhere beneath it.
func (d analyticsData) allLevels() []levelCase {
	return []levelCase{
		{"occupation major group", "occupation", "major-group", d.occ.majorID},
		{"occupation sub-major group", "occupation", "sub-major-group", d.occ.subMajorID},
		{"occupation minor group", "occupation", "minor-group", d.occ.minorID},
		{"occupation unit group", "occupation", "unit-group", d.occ.unitID},
		{"occupation group", "occupation", "occupation-group", d.occ.groupAID},
		{"industry sector", "industry", "industry-sector", d.ind.sectorID},
		{"industry division", "industry", "industry-division", d.ind.divisionID},
		{"industry group", "industry", "industry-group", d.ind.groupID},
		{"industry class", "industry", "industry-class", d.ind.classID},
		{"industry subclass", "industry", "industry-subclass", d.ind.subclassAID},
	}
}

// ---------- GetTotalVacancyCount ----------

func TestStore_GetTotalVacancyCount(t *testing.T) {
	db := testutil.SetupTestDB(t)
	store := repositories.NewStore(db)
	seedAnalyticsData(t, db)

	for _, tt := range filterCases {
		t.Run(tt.name, func(t *testing.T) {
			got, err := store.GetTotalVacancyCount(context.Background(), tt.filter)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("expected %d vacancies, got %d", tt.want, got)
			}
		})
	}
}

// ---------- GetTotalJobCountByLevel ----------

func TestStore_GetTotalJobCountByLevel(t *testing.T) {
	db := testutil.SetupTestDB(t)
	store := repositories.NewStore(db)
	data := seedAnalyticsData(t, db)

	// Every level goes through buildJobPostIDsForLevel, which carries the
	// job market filter for all the breakdown queries as well.
	for _, lvl := range data.allLevels() {
		for _, tt := range filterCases {
			t.Run(lvl.name+": "+tt.name, func(t *testing.T) {
				got, err := store.GetTotalJobCountByLevel(context.Background(), lvl.standard, lvl.level, lvl.id, tt.filter)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if got != tt.want {
					t.Errorf("expected %d vacancies, got %d", tt.want, got)
				}
			})
		}
	}
}

func TestStore_GetTotalJobCountByLevel_Errors(t *testing.T) {
	db := testutil.SetupTestDB(t)
	store := repositories.NewStore(db)
	data := seedAnalyticsData(t, db)

	tests := []struct {
		name         string
		standard     string
		level        string
		id           uint
		wantNotFound bool // the error must be gorm.ErrRecordNotFound
	}{
		{"unknown id", "occupation", "major-group", 9999, true},
		{"unknown level", "occupation", "no-such-level", data.occ.majorID, false},
		{"industry level under the occupation standard", "occupation", "industry-sector", data.ind.sectorID, false},
		{"occupation level under the industry standard", "industry", "major-group", data.occ.majorID, false},
		{"unknown standard", "no-such-standard", "major-group", data.occ.majorID, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := store.GetTotalJobCountByLevel(context.Background(), tt.standard, tt.level, tt.id, september.with(localMarket))
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
			if tt.wantNotFound != errors.Is(err, gorm.ErrRecordNotFound) {
				t.Errorf("expected not-found = %v, got error: %v", tt.wantNotFound, err)
			}
		})
	}
}

// ---------- GetJobCountByStandardDateRange ----------

func TestStore_GetJobCountByStandardDateRange(t *testing.T) {
	db := testutil.SetupTestDB(t)
	store := repositories.NewStore(db)
	seedAnalyticsData(t, db)

	// A root without jobs for the filter is still listed, with zero.
	for _, standard := range []string{"occupation", "industry"} {
		for _, tt := range filterCases {
			t.Run(standard+": "+tt.name, func(t *testing.T) {
				got, err := store.GetJobCountByStandardDateRange(context.Background(), standard, tt.filter)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if len(got) != 1 {
					t.Fatalf("expected 1 root level, got %d: %+v", len(got), got)
				}
				if got[0].OpenJobCount != tt.want {
					t.Errorf("expected %d vacancies, got %d", tt.want, got[0].OpenJobCount)
				}
			})
		}
	}

	t.Run("unknown standard", func(t *testing.T) {
		if _, err := store.GetJobCountByStandardDateRange(context.Background(), "no-such-standard", september.with(localMarket)); err == nil {
			t.Error("expected an error, got nil")
		}
	})
}

// ---------- GetLevelChildren ----------

func TestStore_GetLevelChildren(t *testing.T) {
	db := testutil.SetupTestDB(t)
	store := repositories.NewStore(db)
	data := seedAnalyticsData(t, db)

	// The date and job market conditions are part of the LEFT JOIN, so a child
	// without jobs for the filter stays in the result with a zero count. Each parent
	// lists all its children: one, except where the data set has two.
	tests := []struct {
		levelCase
		wantChildLevel string
		wantChildren   int
	}{
		{data.allLevels()[0], "sub-major-group", 1},
		{data.allLevels()[1], "minor-group", 1},
		{data.allLevels()[2], "unit-group", 1},
		{data.allLevels()[3], "occupation-group", 2},
		{data.allLevels()[5], "industry-division", 1},
		{data.allLevels()[6], "industry-group", 1},
		{data.allLevels()[7], "industry-class", 1},
		{data.allLevels()[8], "industry-subclass", 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, r := range filterCases {
				t.Run(r.name, func(t *testing.T) {
					got, childLevel, err := store.GetLevelChildren(context.Background(), tt.standard, tt.level, tt.id, r.filter)
					if err != nil {
						t.Fatalf("unexpected error: %v", err)
					}
					if childLevel != tt.wantChildLevel {
						t.Errorf("expected child level %q, got %q", tt.wantChildLevel, childLevel)
					}
					if len(got) != tt.wantChildren {
						t.Fatalf("expected %d children, got %d: %+v", tt.wantChildren, len(got), got)
					}
					var total int64
					for _, child := range got {
						total += child.OpenJobCount
					}
					if total != r.want {
						t.Errorf("expected %d vacancies across the children, got %d", r.want, total)
					}
				})
			}
		})
	}
}

func TestStore_GetLevelChildren_SplitsCountsBetweenSiblings(t *testing.T) {
	db := testutil.SetupTestDB(t)
	store := repositories.NewStore(db)
	data := seedAnalyticsData(t, db)

	tests := []struct {
		name   string
		market *models.JobMarket
		want   int64 // group A; group B has no jobs but is listed
	}{
		{"local jobs only", localMarket, 3},
		{"foreign jobs only", foreignMarket, 5},
		{"both markets", bothMarkets, 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _, err := store.GetLevelChildren(context.Background(), "occupation", "unit-group", data.occ.unitID, september.with(tt.market))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			counts := make(map[uint]int64, len(got))
			for _, child := range got {
				counts[child.ID] = child.OpenJobCount
			}
			want := map[uint]int64{data.occ.groupAID: tt.want, data.occ.groupBID: 0}
			if !reflect.DeepEqual(counts, want) {
				t.Errorf("expected counts %v, got %v", want, counts)
			}
		})
	}
}

func TestStore_GetLevelChildren_Errors(t *testing.T) {
	db := testutil.SetupTestDB(t)
	store := repositories.NewStore(db)
	data := seedAnalyticsData(t, db)

	tests := []struct {
		name         string
		standard     string
		level        string
		id           uint
		wantNotFound bool // the error must be gorm.ErrRecordNotFound
	}{
		{"unknown id", "occupation", "major-group", 9999, true},
		{"occupation leaf level has no children", "occupation", "occupation-group", data.occ.groupAID, false},
		{"industry leaf level has no children", "industry", "industry-subclass", data.ind.subclassAID, false},
		{"industry level under the occupation standard", "occupation", "industry-sector", data.ind.sectorID, false},
		{"occupation level under the industry standard", "industry", "major-group", data.occ.majorID, false},
		{"unknown standard", "no-such-standard", "major-group", data.occ.majorID, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := store.GetLevelChildren(context.Background(), tt.standard, tt.level, tt.id, september.with(localMarket))
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
			if tt.wantNotFound != errors.Is(err, gorm.ErrRecordNotFound) {
				t.Errorf("expected not-found = %v, got error: %v", tt.wantNotFound, err)
			}
		})
	}
}

// ---------- Breakdowns by level ----------

// countsByName turns breakdown rows into name -> vacancy count.
func countsByName[T any](rows []T, name func(T) string, count func(T) int64) map[string]int64 {
	out := make(map[string]int64, len(rows))
	for _, r := range rows {
		out[name(r)] = count(r)
	}
	return out
}

func TestStore_BreakdownsByLevel(t *testing.T) {
	db := testutil.SetupTestDB(t)
	store := repositories.NewStore(db)
	data := seedAnalyticsData(t, db)
	majorID := data.occ.majorID

	type fetch func(ctx context.Context, f models.AnalyticsFilter) (map[string]int64, error)

	// A lookup breakdown lists every lookup row, so its shared value stays in
	// the result with a zero. Skills and employers list only what the selected
	// jobs use, so they are empty when no job is selected.
	tests := []struct {
		name      string
		fetch     fetch
		key       string // the one row every breakdown has: the shared value
		omitsZero bool
	}{
		{
			name: "job type",
			fetch: func(ctx context.Context, f models.AnalyticsFilter) (map[string]int64, error) {
				rows, err := store.GetJobTypeByLevel(ctx, "occupation", "major-group", majorID, f)
				return countsByName(rows, func(x models.JobTypeJobCount) string { return x.Type }, func(x models.JobTypeJobCount) int64 { return x.OpenJobCount }), err
			},
			key: "Full Time",
		},
		{
			name: "vocational education",
			fetch: func(ctx context.Context, f models.AnalyticsFilter) (map[string]int64, error) {
				rows, err := store.GetVocationalEducationByLevel(ctx, "occupation", "major-group", majorID, f)
				return countsByName(rows, func(x models.VocationalEducationJobCount) string { return x.Level }, func(x models.VocationalEducationJobCount) int64 { return x.OpenJobCount }), err
			},
			key: "NVQ 4",
		},
		{
			name: "gender",
			fetch: func(ctx context.Context, f models.AnalyticsFilter) (map[string]int64, error) {
				rows, err := store.GetGenderByLevel(ctx, "occupation", "major-group", majorID, f)
				return countsByName(rows, func(x models.GenderJobCount) string { return x.GenderType }, func(x models.GenderJobCount) int64 { return x.OpenJobCount }), err
			},
			key: "Male",
		},
		{
			name: "formality",
			fetch: func(ctx context.Context, f models.AnalyticsFilter) (map[string]int64, error) {
				rows, err := store.GetFormalityByLevel(ctx, "occupation", "major-group", majorID, f)
				return countsByName(rows, func(x models.FormalityJobCount) string { return x.FormalityType }, func(x models.FormalityJobCount) int64 { return x.OpenJobCount }), err
			},
			key: "Formal",
		},
		{
			name: "education level",
			fetch: func(ctx context.Context, f models.AnalyticsFilter) (map[string]int64, error) {
				rows, err := store.GetEducationLevelByLevel(ctx, "occupation", "major-group", majorID, f)
				return countsByName(rows, func(x models.EducationLevelJobCount) string { return x.Level }, func(x models.EducationLevelJobCount) int64 { return x.OpenJobCount }), err
			},
			key: "Degree",
		},
		{
			name: "experience",
			fetch: func(ctx context.Context, f models.AnalyticsFilter) (map[string]int64, error) {
				rows, err := store.GetExperienceByLevel(ctx, "occupation", "major-group", majorID, f)
				return countsByName(rows, func(x models.ExperienceJobCount) string { return x.Name }, func(x models.ExperienceJobCount) int64 { return x.OpenJobCount }), err
			},
			key: "1-3 years",
		},
		{
			name: "employment sector",
			fetch: func(ctx context.Context, f models.AnalyticsFilter) (map[string]int64, error) {
				rows, err := store.GetEmploymentSectorByLevel(ctx, "occupation", "major-group", majorID, f)
				return countsByName(rows, func(x models.EmploymentSectorJobCount) string { return x.Sector }, func(x models.EmploymentSectorJobCount) int64 { return x.OpenJobCount }), err
			},
			key: "Private",
		},
		{
			name: "province",
			fetch: func(ctx context.Context, f models.AnalyticsFilter) (map[string]int64, error) {
				rows, err := store.GetProvinceByLevel(ctx, "occupation", "major-group", majorID, f)
				return countsByName(rows, func(x models.ProvinceJobCount) string { return x.Province }, func(x models.ProvinceJobCount) int64 { return x.OpenJobCount }), err
			},
			key: "Western",
		},
		{
			name: "skills",
			fetch: func(ctx context.Context, f models.AnalyticsFilter) (map[string]int64, error) {
				rows, _, err := store.GetAllSkillsByOccupationLevel(ctx, "major-group", majorID, f, 0, 0)
				return countsByName(rows, func(x models.SkillDemand) string { return x.Skill }, func(x models.SkillDemand) int64 { return x.OpenJobCount }), err
			},
			key:       "Go",
			omitsZero: true,
		},
		{
			name: "hiring employers",
			fetch: func(ctx context.Context, f models.AnalyticsFilter) (map[string]int64, error) {
				rows, err := store.GetHiringEmployersByOccupationLevel(ctx, "major-group", majorID, f, 10)
				return countsByName(rows, func(x models.EmployerDemand) string { return x.Name }, func(x models.EmployerDemand) int64 { return x.OpenJobCount }), err
			},
			key:       "Acme",
			omitsZero: true,
		},
	}

	for _, tt := range tests {
		for _, fc := range filterCases {
			t.Run(tt.name+": "+fc.name, func(t *testing.T) {
				got, err := tt.fetch(context.Background(), fc.filter)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				want := map[string]int64{tt.key: fc.want}
				if fc.want == 0 && tt.omitsZero {
					want = map[string]int64{}
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("expected %v, got %v", want, got)
				}
			})
		}
	}
}

// ---------- GetRemoteOnSiteHybridByLevel ----------

func TestStore_GetRemoteOnSiteHybridByLevel(t *testing.T) {
	db := testutil.SetupTestDB(t)
	store := repositories.NewStore(db)
	data := seedAnalyticsData(t, db)

	// The local job is onsite and the foreign ones are remote, so each market
	// shows up in its own count.
	tests := []struct {
		name   string
		filter models.AnalyticsFilter
		want   models.RemoteOnSiteHybridCount
	}{
		{"local jobs only", september.with(localMarket), models.RemoteOnSiteHybridCount{OnSiteCount: 3}},
		{"foreign jobs only", september.with(foreignMarket), models.RemoteOnSiteHybridCount{RemoteCount: 5}},
		{"both markets", september.with(bothMarkets), models.RemoteOnSiteHybridCount{OnSiteCount: 3, RemoteCount: 5}},
		{"local jobs in a range with only foreign jobs", august.with(localMarket), models.RemoteOnSiteHybridCount{}},
		{"foreign jobs in a range with only foreign jobs", august.with(foreignMarket), models.RemoteOnSiteHybridCount{RemoteCount: 7}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := store.GetRemoteOnSiteHybridByLevel(context.Background(), "occupation", "major-group", data.occ.majorID, tt.filter)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("expected %+v, got %+v", tt.want, got)
			}
		})
	}
}

// ---------- GetDashboardCardData ----------

func TestStore_GetDashboardCardData(t *testing.T) {
	db := testutil.SetupTestDB(t)
	store := repositories.NewStore(db)
	seedAnalyticsData(t, db)

	// The all-time count has no date range: it adds up the August foreign job
	// (7), the September local job (3) and the September foreign job (5).
	tests := []struct {
		name   string
		market *models.JobMarket
		want   int64
	}{
		{"local jobs only", localMarket, 3},
		{"foreign jobs only", foreignMarket, 12},
		{"both markets", bothMarkets, 15},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := store.GetDashboardCardData(context.Background(), tt.market)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.AllTimeVacancyCount != tt.want {
				t.Errorf("expected %d all-time vacancies, got %d", tt.want, got.AllTimeVacancyCount)
			}
		})
	}
}

// ---------- GetAllSkillsByOccupationLevel pagination ----------

func TestStore_GetAllSkillsByOccupationLevel_Pagination(t *testing.T) {
	db := testutil.SetupTestDB(t)
	store := repositories.NewStore(db)
	data := seedAnalyticsData(t, db)

	// The data set uses one skill. The total counts skills, not pages.
	tests := []struct {
		name      string
		limit     int
		offset    int
		wantSkill []string
	}{
		{"first page", 1, 0, []string{"Go"}},
		{"page past the last skill is empty", 1, 1, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, total, err := store.GetAllSkillsByOccupationLevel(context.Background(), "major-group", data.occ.majorID, september.with(localMarket), tt.limit, tt.offset)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if total != 1 {
				t.Errorf("expected a total of 1 skill, got %d", total)
			}
			var names []string
			for _, s := range got {
				names = append(names, s.Skill)
			}
			if !reflect.DeepEqual(names, tt.wantSkill) {
				t.Errorf("expected skills %v, got %v", tt.wantSkill, names)
			}
		})
	}
}

// ---------- Database failures ----------

func TestStore_Analytics_DatabaseFailure(t *testing.T) {
	db := testutil.SetupTestDB(t)
	store := repositories.NewStore(db)
	data := seedAnalyticsData(t, db)

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("failed to get generic sql.DB: %v", err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatalf("failed to close the database: %v", err)
	}

	ctx := context.Background()
	tests := []struct {
		name string
		call func() error
	}{
		{"GetTotalVacancyCount", func() error {
			_, err := store.GetTotalVacancyCount(ctx, september.with(localMarket))
			return err
		}},
		{"GetDashboardCardData", func() error {
			_, err := store.GetDashboardCardData(ctx, localMarket)
			return err
		}},
		{"GetJobCountByStandardDateRange", func() error {
			_, err := store.GetJobCountByStandardDateRange(ctx, "occupation", september.with(localMarket))
			return err
		}},
		{"GetTotalJobCountByLevel", func() error {
			_, err := store.GetTotalJobCountByLevel(ctx, "occupation", "major-group", data.occ.majorID, september.with(localMarket))
			return err
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); err == nil {
				t.Error("expected an error from the closed database, got nil")
			}
		})
	}
}
