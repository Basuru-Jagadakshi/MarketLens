package service

import (
	"context"
	"marketlens-go-backend/internal/models"
	"marketlens-go-backend/internal/repositories"
)

// AnalyticsService fronts the Store's read-only aggregation queries,
// validating the standard/level/date-range inputs they all share — the
// one place this is checked, instead of the HTTP handlers and MCP tools
// each keeping their own copy.
type AnalyticsService struct {
	store *repositories.Store
}

func NewAnalyticsService(store *repositories.Store) *AnalyticsService {
	return &AnalyticsService{store: store}
}

// HiringEmployersLimit is the limit GetHiringEmployersByOccupationLevel will
// actually use for a requested one (0 = not given).
func (s *AnalyticsService) HiringEmployersLimit(requested int) int {
	return pageLimit(requested, DefaultHiringEmployersLimit, MaxPageLimit)
}

// SkillsPageLimit is the limit GetAllSkillsByOccupationLevel will actually
// use for a requested one (0 = not given).
func (s *AnalyticsService) SkillsPageLimit(requested int) int {
	return pageLimit(requested, DefaultPageLimit, MaxPageLimit)
}

func (s *AnalyticsService) GetHiringEmployersByOccupationLevel(ctx context.Context, level string, id uint, f models.AnalyticsFilter, limit int) ([]models.EmployerDemand, error) {
	if err := validateStandardAndLevel("occupation", level); err != nil {
		return nil, err
	}
	if err := validateAnalyticsFilter(f); err != nil {
		return nil, err
	}
	return s.store.GetHiringEmployersByOccupationLevel(ctx, level, id, f, s.HiringEmployersLimit(limit))
}

func (s *AnalyticsService) GetAllSkillsByOccupationLevel(ctx context.Context, level string, id uint, f models.AnalyticsFilter, limit, offset int) ([]models.SkillDemand, int64, error) {
	if err := validateStandardAndLevel("occupation", level); err != nil {
		return nil, 0, err
	}
	if err := validateAnalyticsFilter(f); err != nil {
		return nil, 0, err
	}
	return s.store.GetAllSkillsByOccupationLevel(ctx, level, id, f, s.SkillsPageLimit(limit), pageOffset(offset))
}

func (s *AnalyticsService) GetJobTypeByLevel(ctx context.Context, standard, level string, id uint, f models.AnalyticsFilter) ([]models.JobTypeJobCount, error) {
	if err := validateStandardAndLevel(standard, level); err != nil {
		return nil, err
	}
	if err := validateAnalyticsFilter(f); err != nil {
		return nil, err
	}
	return s.store.GetJobTypeByLevel(ctx, standard, level, id, f)
}

func (s *AnalyticsService) GetRemoteOnSiteHybridByLevel(ctx context.Context, standard, level string, id uint, f models.AnalyticsFilter) (models.RemoteOnSiteHybridCount, error) {
	if err := validateStandardAndLevel(standard, level); err != nil {
		return models.RemoteOnSiteHybridCount{}, err
	}
	if err := validateAnalyticsFilter(f); err != nil {
		return models.RemoteOnSiteHybridCount{}, err
	}
	return s.store.GetRemoteOnSiteHybridByLevel(ctx, standard, level, id, f)
}

func (s *AnalyticsService) GetVocationalEducationByLevel(ctx context.Context, standard, level string, id uint, f models.AnalyticsFilter) ([]models.VocationalEducationJobCount, error) {
	if err := validateStandardAndLevel(standard, level); err != nil {
		return nil, err
	}
	if err := validateAnalyticsFilter(f); err != nil {
		return nil, err
	}
	return s.store.GetVocationalEducationByLevel(ctx, standard, level, id, f)
}

func (s *AnalyticsService) GetGenderByLevel(ctx context.Context, standard, level string, id uint, f models.AnalyticsFilter) ([]models.GenderJobCount, error) {
	if err := validateStandardAndLevel(standard, level); err != nil {
		return nil, err
	}
	if err := validateAnalyticsFilter(f); err != nil {
		return nil, err
	}
	return s.store.GetGenderByLevel(ctx, standard, level, id, f)
}

func (s *AnalyticsService) GetFormalityByLevel(ctx context.Context, standard, level string, id uint, f models.AnalyticsFilter) ([]models.FormalityJobCount, error) {
	if err := validateStandardAndLevel(standard, level); err != nil {
		return nil, err
	}
	if err := validateAnalyticsFilter(f); err != nil {
		return nil, err
	}
	return s.store.GetFormalityByLevel(ctx, standard, level, id, f)
}

func (s *AnalyticsService) GetEducationLevelByLevel(ctx context.Context, standard, level string, id uint, f models.AnalyticsFilter) ([]models.EducationLevelJobCount, error) {
	if err := validateStandardAndLevel(standard, level); err != nil {
		return nil, err
	}
	if err := validateAnalyticsFilter(f); err != nil {
		return nil, err
	}
	return s.store.GetEducationLevelByLevel(ctx, standard, level, id, f)
}

func (s *AnalyticsService) GetProvinceByLevel(ctx context.Context, standard, level string, id uint, f models.AnalyticsFilter) ([]models.ProvinceJobCount, error) {
	if err := validateStandardAndLevel(standard, level); err != nil {
		return nil, err
	}
	if err := validateAnalyticsFilter(f); err != nil {
		return nil, err
	}
	return s.store.GetProvinceByLevel(ctx, standard, level, id, f)
}

func (s *AnalyticsService) GetExperienceByLevel(ctx context.Context, standard, level string, id uint, f models.AnalyticsFilter) ([]models.ExperienceJobCount, error) {
	if err := validateStandardAndLevel(standard, level); err != nil {
		return nil, err
	}
	if err := validateAnalyticsFilter(f); err != nil {
		return nil, err
	}
	return s.store.GetExperienceByLevel(ctx, standard, level, id, f)
}

func (s *AnalyticsService) GetEmploymentSectorByLevel(ctx context.Context, standard, level string, id uint, f models.AnalyticsFilter) ([]models.EmploymentSectorJobCount, error) {
	if err := validateStandardAndLevel(standard, level); err != nil {
		return nil, err
	}
	if err := validateAnalyticsFilter(f); err != nil {
		return nil, err
	}
	return s.store.GetEmploymentSectorByLevel(ctx, standard, level, id, f)
}

func (s *AnalyticsService) GetLevelChildren(ctx context.Context, standard, level string, id uint, f models.AnalyticsFilter) ([]models.LevelChildJobCount, string, error) {
	if err := validateStandardAndLevel(standard, level); err != nil {
		return nil, "", err
	}
	if models.IsLeafLevel(level) {
		return nil, "", ValidationErrorf("'%s' is a leaf level and has no children", level)
	}
	if err := validateAnalyticsFilter(f); err != nil {
		return nil, "", err
	}
	return s.store.GetLevelChildren(ctx, standard, level, id, f)
}

func (s *AnalyticsService) GetTotalJobCountByLevel(ctx context.Context, standard, level string, id uint, f models.AnalyticsFilter) (int64, error) {
	if err := validateStandardAndLevel(standard, level); err != nil {
		return 0, err
	}
	if err := validateAnalyticsFilter(f); err != nil {
		return 0, err
	}
	return s.store.GetTotalJobCountByLevel(ctx, standard, level, id, f)
}

func (s *AnalyticsService) GetJobCountByDateRange(ctx context.Context, standard string, f models.AnalyticsFilter) ([]models.RootJobCount, error) {
	if err := validateStandard(standard); err != nil {
		return nil, err
	}
	if err := validateAnalyticsFilter(f); err != nil {
		return nil, err
	}
	return s.store.GetJobCountByStandardDateRange(ctx, standard, f)
}

func (s *AnalyticsService) GetTotalVacancyCount(ctx context.Context, f models.AnalyticsFilter) (int64, error) {
	if err := validateAnalyticsFilter(f); err != nil {
		return 0, err
	}
	return s.store.GetTotalVacancyCount(ctx, f)
}

func (s *AnalyticsService) GetDashboardCardData(ctx context.Context, jobMarket *models.JobMarket) (models.DashboardCardData, error) {
	if err := validateJobMarket(jobMarket); err != nil {
		return models.DashboardCardData{}, err
	}
	return s.store.GetDashboardCardData(ctx, jobMarket)
}

const vacancyTrendDailyThresholdDays = 60

func (s *AnalyticsService) GetVacancyTrend(ctx context.Context, f models.AnalyticsFilter) ([]models.VacancyTrendPoint, string, error) {
	if err := validateAnalyticsFilter(f); err != nil {
		return nil, "", err
	}
	diffDays := int(f.To.Sub(f.From).Hours() / 24)
	if diffDays < vacancyTrendDailyThresholdDays {
		points, err := s.store.GetVacancyTrendDaily(ctx, f)
		return points, "daily", err
	}
	points, err := s.store.GetVacancyTrendMonthly(ctx, f)
	return points, "monthly", err
}
