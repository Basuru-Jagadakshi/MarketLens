package api

import (
	"marketlens-go-backend/internal/models"
	"marketlens-go-backend/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type topHiringEmployersResponse struct {
	Level     string                  `json:"level"`
	ID        uint                    `json:"id"`
	FromDate  string                  `json:"from_date"`
	ToDate    string                  `json:"to_date"`
	JobMarket string                  `json:"job_market"`
	Count     int                     `json:"count"`
	Employers []models.EmployerDemand `json:"employers"`
}

// This function returns the top hiring employers for a given occupation hierarchy
// level and id, filtered by date range.
func (h *Handler) GetHiringEmployersByOccupationLevelHandler(c *gin.Context) {
	level := c.Param("level")
	id, ok := parseIDParamMsg(c, "id", "Invalid id parameter, must be a positive integer")
	if !ok {
		return
	}
	q, ok := parseAnalyticsQuery(c)
	if !ok {
		return
	}

	// Parsing only: 0 means "not given". The default and maximum are
	// applied by the service.
	limit := 0
	if l := c.Query("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}

	results, err := h.Analytics.GetHiringEmployersByOccupationLevel(c.Request.Context(), level, id, q.Filter, limit)
	if err != nil {
		respondRepoError(c, "Failed to retrieve hiring employers", err)
		return
	}

	c.JSON(http.StatusOK, topHiringEmployersResponse{Level: level, ID: id, FromDate: q.FromStr, ToDate: q.ToStr, JobMarket: q.MarketStr, Count: len(results), Employers: results})
}

type skillsPaginatedResponse struct {
	Level     string               `json:"level"`
	ID        uint                 `json:"id"`
	FromDate  string               `json:"from_date"`
	ToDate    string               `json:"to_date"`
	JobMarket string               `json:"job_market"`
	Count     int                  `json:"count"`
	Total     int64                `json:"total"`
	Limit     int                  `json:"limit"`
	Offset    int                  `json:"offset"`
	Skills    []models.SkillDemand `json:"skills"`
}

// This function returns all skills (paginated) for a given occupation hierarchy
// level and id, filtered by date range.
func (h *Handler) GetAllSkillsByOccupationLevelHandler(c *gin.Context) {
	level := c.Param("level")
	id, ok := parseIDParamMsg(c, "id", "Invalid id parameter, must be a positive integer")
	if !ok {
		return
	}
	q, ok := parseAnalyticsQuery(c)
	if !ok {
		return
	}

	// Parsing only: 0 means "not given". The default and maximum page size
	// are applied by the service.
	limit, offset := 0, 0
	if l := c.Query("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}
	if o := c.Query("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = v
		}
	}

	results, total, err := h.Analytics.GetAllSkillsByOccupationLevel(c.Request.Context(), level, id, q.Filter, limit, offset)
	if err != nil {
		respondRepoError(c, "Failed to retrieve skills", err)
		return
	}

	c.JSON(http.StatusOK, skillsPaginatedResponse{Level: level, ID: id, FromDate: q.FromStr, ToDate: q.ToStr, JobMarket: q.MarketStr, Count: len(results), Total: total, Limit: h.Analytics.SkillsPageLimit(limit), Offset: offset, Skills: results})
}

type jobTypeByLevelResponse struct {
	Standard  string                   `json:"standard"`
	Level     string                   `json:"level"`
	ID        uint                     `json:"id"`
	FromDate  string                   `json:"from_date"`
	ToDate    string                   `json:"to_date"`
	JobMarket string                   `json:"job_market"`
	Count     int                      `json:"count"`
	JobTypes  []models.JobTypeJobCount `json:"job_types"`
}

// This function returns job type breakdown for a given occupation/industry
// hierarchy level and id, filtered by date range.
func (h *Handler) GetJobTypeByLevelHandler(c *gin.Context) {
	standard := c.Param("standard")
	level := c.Param("level")
	id, ok := parseIDParamMsg(c, "id", "Invalid id parameter, must be a positive integer")
	if !ok {
		return
	}
	q, ok := parseAnalyticsQuery(c)
	if !ok {
		return
	}

	results, err := h.Analytics.GetJobTypeByLevel(c.Request.Context(), standard, level, id, q.Filter)
	if err != nil {
		respondRepoError(c, "Failed to retrieve job type breakdown", err)
		return
	}

	c.JSON(http.StatusOK, jobTypeByLevelResponse{Standard: standard, Level: level, ID: id, FromDate: q.FromStr, ToDate: q.ToStr, JobMarket: q.MarketStr, Count: len(results), JobTypes: results})
}

type remoteOnSiteHybridResponse struct {
	Standard               string                         `json:"standard"`
	Level                  string                         `json:"level"`
	ID                     uint                           `json:"id"`
	FromDate               string                         `json:"from_date"`
	ToDate                 string                         `json:"to_date"`
	JobMarket              string                         `json:"job_market"`
	RemoteVsOnsiteVsHybrid models.RemoteOnSiteHybridCount `json:"remote_vs_onsite_vs_hybrid"`
}

// This function returns remote vs on-site job counts for a given occupation/industry
// hierarchy level and id, filtered by date range.
func (h *Handler) GetRemoteOnSiteHybridByLevelHandler(c *gin.Context) {
	standard := c.Param("standard")
	level := c.Param("level")
	id, ok := parseIDParamMsg(c, "id", "Invalid id parameter, must be a positive integer")
	if !ok {
		return
	}
	q, ok := parseAnalyticsQuery(c)
	if !ok {
		return
	}

	result, err := h.Analytics.GetRemoteOnSiteHybridByLevel(c.Request.Context(), standard, level, id, q.Filter)
	if err != nil {
		respondRepoError(c, "Failed to retrieve remote/on-site breakdown", err)
		return
	}

	c.JSON(http.StatusOK, remoteOnSiteHybridResponse{Standard: standard, Level: level, ID: id, FromDate: q.FromStr, ToDate: q.ToStr, JobMarket: q.MarketStr, RemoteVsOnsiteVsHybrid: result})
}

type vocationalEducationByLevelResponse struct {
	Standard             string                               `json:"standard"`
	Level                string                               `json:"level"`
	ID                   uint                                 `json:"id"`
	FromDate             string                               `json:"from_date"`
	ToDate               string                               `json:"to_date"`
	JobMarket            string                               `json:"job_market"`
	Count                int                                  `json:"count"`
	VocationalEducations []models.VocationalEducationJobCount `json:"vocational_educations"`
}

// This function returns vocational education breakdown for a given occupation/industry
// hierarchy level and id, filtered by date range.
func (h *Handler) GetVocationalEducationByLevelHandler(c *gin.Context) {
	standard := c.Param("standard")
	level := c.Param("level")
	id, ok := parseIDParamMsg(c, "id", "Invalid id parameter, must be a positive integer")
	if !ok {
		return
	}
	q, ok := parseAnalyticsQuery(c)
	if !ok {
		return
	}

	results, err := h.Analytics.GetVocationalEducationByLevel(c.Request.Context(), standard, level, id, q.Filter)
	if err != nil {
		respondRepoError(c, "Failed to retrieve vocational education breakdown", err)
		return
	}

	c.JSON(http.StatusOK, vocationalEducationByLevelResponse{Standard: standard, Level: level, ID: id, FromDate: q.FromStr, ToDate: q.ToStr, JobMarket: q.MarketStr, Count: len(results), VocationalEducations: results})
}

type genderByLevelResponse struct {
	Standard  string                  `json:"standard"`
	Level     string                  `json:"level"`
	ID        uint                    `json:"id"`
	FromDate  string                  `json:"from_date"`
	ToDate    string                  `json:"to_date"`
	JobMarket string                  `json:"job_market"`
	Count     int                     `json:"count"`
	Genders   []models.GenderJobCount `json:"genders"`
}

// This function returns gender breakdown for a given occupation/industry
// hierarchy level and id, filtered by date range.
func (h *Handler) GetGenderByLevelHandler(c *gin.Context) {
	standard := c.Param("standard")
	level := c.Param("level")
	id, ok := parseIDParamMsg(c, "id", "Invalid id parameter, must be a positive integer")
	if !ok {
		return
	}
	q, ok := parseAnalyticsQuery(c)
	if !ok {
		return
	}

	results, err := h.Analytics.GetGenderByLevel(c.Request.Context(), standard, level, id, q.Filter)
	if err != nil {
		respondRepoError(c, "Failed to retrieve gender breakdown", err)
		return
	}

	c.JSON(http.StatusOK, genderByLevelResponse{Standard: standard, Level: level, ID: id, FromDate: q.FromStr, ToDate: q.ToStr, JobMarket: q.MarketStr, Count: len(results), Genders: results})
}

type formalityByLevelResponse struct {
	Standard    string                     `json:"standard"`
	Level       string                     `json:"level"`
	ID          uint                       `json:"id"`
	FromDate    string                     `json:"from_date"`
	ToDate      string                     `json:"to_date"`
	JobMarket   string                     `json:"job_market"`
	Count       int                        `json:"count"`
	Formalities []models.FormalityJobCount `json:"formalities"`
}

// This function returns formality breakdown for a given occupation/industry
// hierarchy level and id, filtered by date range.
func (h *Handler) GetFormalityByLevelHandler(c *gin.Context) {
	standard := c.Param("standard")
	level := c.Param("level")
	id, ok := parseIDParamMsg(c, "id", "Invalid id parameter, must be a positive integer")
	if !ok {
		return
	}
	q, ok := parseAnalyticsQuery(c)
	if !ok {
		return
	}

	results, err := h.Analytics.GetFormalityByLevel(c.Request.Context(), standard, level, id, q.Filter)
	if err != nil {
		respondRepoError(c, "Failed to retrieve formality breakdown", err)
		return
	}

	c.JSON(http.StatusOK, formalityByLevelResponse{Standard: standard, Level: level, ID: id, FromDate: q.FromStr, ToDate: q.ToStr, JobMarket: q.MarketStr, Count: len(results), Formalities: results})
}

type educationLevelByLevelResponse struct {
	Standard        string                          `json:"standard"`
	Level           string                          `json:"level"`
	ID              uint                            `json:"id"`
	FromDate        string                          `json:"from_date"`
	ToDate          string                          `json:"to_date"`
	JobMarket       string                          `json:"job_market"`
	Count           int                             `json:"count"`
	EducationLevels []models.EducationLevelJobCount `json:"education_levels"`
}

// This function returns education level breakdown for a given occupation/industry
// hierarchy level and id, filtered by date range.
func (h *Handler) GetEducationLevelByLevelHandler(c *gin.Context) {
	standard := c.Param("standard")
	level := c.Param("level")
	id, ok := parseIDParamMsg(c, "id", "Invalid id parameter, must be a positive integer")
	if !ok {
		return
	}
	q, ok := parseAnalyticsQuery(c)
	if !ok {
		return
	}

	results, err := h.Analytics.GetEducationLevelByLevel(c.Request.Context(), standard, level, id, q.Filter)
	if err != nil {
		respondRepoError(c, "Failed to retrieve education level breakdown", err)
		return
	}

	c.JSON(http.StatusOK, educationLevelByLevelResponse{Standard: standard, Level: level, ID: id, FromDate: q.FromStr, ToDate: q.ToStr, JobMarket: q.MarketStr, Count: len(results), EducationLevels: results})
}

type provinceByLevelResponse struct {
	Standard  string                    `json:"standard"`
	Level     string                    `json:"level"`
	ID        uint                      `json:"id"`
	FromDate  string                    `json:"from_date"`
	ToDate    string                    `json:"to_date"`
	JobMarket string                    `json:"job_market"`
	Count     int                       `json:"count"`
	Provinces []models.ProvinceJobCount `json:"provinces"`
}

// This function returns province breakdown for a given occupation/industry
// hierarchy level and id, filtered by date range.
func (h *Handler) GetProvinceByLevelHandler(c *gin.Context) {
	standard := c.Param("standard")
	level := c.Param("level")
	id, ok := parseIDParamMsg(c, "id", "Invalid id parameter, must be a positive integer")
	if !ok {
		return
	}
	q, ok := parseAnalyticsQuery(c)
	if !ok {
		return
	}

	results, err := h.Analytics.GetProvinceByLevel(c.Request.Context(), standard, level, id, q.Filter)
	if err != nil {
		respondRepoError(c, "Failed to retrieve province breakdown", err)
		return
	}

	c.JSON(http.StatusOK, provinceByLevelResponse{Standard: standard, Level: level, ID: id, FromDate: q.FromStr, ToDate: q.ToStr, JobMarket: q.MarketStr, Count: len(results), Provinces: results})
}

type experienceByLevelResponse struct {
	Standard    string                      `json:"standard"`
	Level       string                      `json:"level"`
	ID          uint                        `json:"id"`
	FromDate    string                      `json:"from_date"`
	ToDate      string                      `json:"to_date"`
	JobMarket   string                      `json:"job_market"`
	Count       int                         `json:"count"`
	Experiences []models.ExperienceJobCount `json:"experiences"`
}

// This function returns experience-level breakdown for a given occupation/industry
// hierarchy level and id, filtered by date range.
func (h *Handler) GetExperienceByLevelHandler(c *gin.Context) {
	standard := c.Param("standard")
	level := c.Param("level")
	id, ok := parseIDParamMsg(c, "id", "Invalid id parameter, must be a positive integer")
	if !ok {
		return
	}
	q, ok := parseAnalyticsQuery(c)
	if !ok {
		return
	}

	results, err := h.Analytics.GetExperienceByLevel(c.Request.Context(), standard, level, id, q.Filter)
	if err != nil {
		respondRepoError(c, "Failed to retrieve experience breakdown", err)
		return
	}

	c.JSON(http.StatusOK, experienceByLevelResponse{Standard: standard, Level: level, ID: id, FromDate: q.FromStr, ToDate: q.ToStr, JobMarket: q.MarketStr, Count: len(results), Experiences: results})
}

type employmentSectorByLevelResponse struct {
	Standard          string                            `json:"standard"`
	Level             string                            `json:"level"`
	ID                uint                              `json:"id"`
	FromDate          string                            `json:"from_date"`
	ToDate            string                            `json:"to_date"`
	JobMarket         string                            `json:"job_market"`
	Count             int                               `json:"count"`
	EmploymentSectors []models.EmploymentSectorJobCount `json:"employment_sectors"`
}

// This function returns employment sector breakdown for a given occupation/industry
// hierarchy level and id, filtered by date range.
func (h *Handler) GetEmploymentSectorByLevelHandler(c *gin.Context) {
	standard := c.Param("standard")
	level := c.Param("level")
	id, ok := parseIDParamMsg(c, "id", "Invalid id parameter, must be a positive integer")
	if !ok {
		return
	}
	q, ok := parseAnalyticsQuery(c)
	if !ok {
		return
	}

	results, err := h.Analytics.GetEmploymentSectorByLevel(c.Request.Context(), standard, level, id, q.Filter)
	if err != nil {
		respondRepoError(c, "Failed to retrieve employment sector breakdown", err)
		return
	}

	c.JSON(http.StatusOK, employmentSectorByLevelResponse{Standard: standard, Level: level, ID: id, FromDate: q.FromStr, ToDate: q.ToStr, JobMarket: q.MarketStr, Count: len(results), EmploymentSectors: results})
}

type levelChildrenResponse struct {
	Standard   string                      `json:"standard"`
	Level      string                      `json:"level"`
	ID         uint                        `json:"id"`
	ChildLevel string                      `json:"child_level"`
	FromDate   string                      `json:"from_date"`
	ToDate     string                      `json:"to_date"`
	JobMarket  string                      `json:"job_market"`
	Count      int                         `json:"count"`
	Children   []models.LevelChildJobCount `json:"children"`
}

// This function returns the immediate children of a given occupation/industry hierarchy
// level and id, each with its aggregated job count for a given date range.
func (h *Handler) GetLevelChildrenHandler(c *gin.Context) {
	standard := c.Param("standard")
	level := c.Param("level")
	id, ok := parseIDParamMsg(c, "id", "Invalid id parameter, must be a positive integer")
	if !ok {
		return
	}
	q, ok := parseAnalyticsQuery(c)
	if !ok {
		return
	}

	results, childLevel, err := h.Analytics.GetLevelChildren(c.Request.Context(), standard, level, id, q.Filter)
	if err != nil {
		respondRepoError(c, "Failed to retrieve child level data", err)
		return
	}

	c.JSON(http.StatusOK, levelChildrenResponse{Standard: standard, Level: level, ID: id, ChildLevel: childLevel, FromDate: q.FromStr, ToDate: q.ToStr, JobMarket: q.MarketStr, Count: len(results), Children: results})
}

type totalJobCountByLevelResponse struct {
	Standard      string `json:"standard"`
	Level         string `json:"level"`
	ID            uint   `json:"id"`
	FromDate      string `json:"from_date"`
	ToDate        string `json:"to_date"`
	JobMarket     string `json:"job_market"`
	TotalJobCount int64  `json:"total_job_count"`
}

// This function returns the total job count for a given occupation/industry hierarchy level and id,
// filtered by an optional date range.
func (h *Handler) GetTotalJobCountByLevelHandler(c *gin.Context) {
	standard := c.Param("standard")
	level := c.Param("level")
	id, ok := parseIDParamMsg(c, "id", "Invalid id parameter, must be a positive integer")
	if !ok {
		return
	}
	q, ok := parseAnalyticsQuery(c)
	if !ok {
		return
	}

	total, err := h.Analytics.GetTotalJobCountByLevel(c.Request.Context(), standard, level, id, q.Filter)
	if err != nil {
		respondRepoError(c, "Failed to retrieve total job count", err)
		return
	}

	c.JSON(http.StatusOK, totalJobCountByLevelResponse{Standard: standard, Level: level, ID: id, FromDate: q.FromStr, ToDate: q.ToStr, JobMarket: q.MarketStr, TotalJobCount: total})
}

type jobCountByDateRangeResponse struct {
	Standard  string                `json:"standard"`
	FromDate  string                `json:"from_date"`
	ToDate    string                `json:"to_date"`
	JobMarket string                `json:"job_market"`
	Count     int                   `json:"count"`
	Data      []models.RootJobCount `json:"data"`
}

// This function returns vacancy counts grouped by the root level of the given
// hierarchy ("occupation" -> major group, "industry" -> industry sector), for
// a given date range
func (h *Handler) GetJobCountByDateRangeHandler(c *gin.Context) {
	standard := c.Param("standard")
	q, ok := parseAnalyticsQuery(c)
	if !ok {
		return
	}

	results, err := h.Analytics.GetJobCountByDateRange(c.Request.Context(), standard, q.Filter)
	if err != nil {
		respondRepoError(c, "Failed to retrieve job counts", err)
		return
	}

	c.JSON(http.StatusOK, jobCountByDateRangeResponse{Standard: standard, FromDate: q.FromStr, ToDate: q.ToStr, JobMarket: q.MarketStr, Count: len(results), Data: results})
}

type totalVacancyCountResponse struct {
	FromDate       string `json:"from_date"`
	ToDate         string `json:"to_date"`
	JobMarket      string `json:"job_market"`
	TotalVacancies int64  `json:"total_vacancies"`
}

// This function returns the total number of vacancies posted within a given date range
func (h *Handler) GetTotalVacancyCountHandler(c *gin.Context) {
	q, ok := parseAnalyticsQuery(c)
	if !ok {
		return
	}

	total, err := h.Analytics.GetTotalVacancyCount(c.Request.Context(), q.Filter)
	if err != nil {
		respondRepoError(c, "Failed to retrieve total vacancy count", err)
		return
	}

	c.JSON(http.StatusOK, totalVacancyCountResponse{
		FromDate: q.FromStr,
		ToDate:   q.ToStr, JobMarket: q.MarketStr,
		TotalVacancies: total,
	})
}

// dashboardCardDataResponse is the card numbers plus the market they count.
type dashboardCardDataResponse struct {
	JobMarket string `json:"job_market"`
	models.DashboardCardData
}

// This function returns all-time dashboard card numbers (source count, total job
// count, industry sector count), independent of any date range
func (h *Handler) GetDashboardCardDataHandler(c *gin.Context) {
	market, ok := parseJobMarketQuery(c)
	if !ok {
		return
	}
	data, err := h.Analytics.GetDashboardCardData(c.Request.Context(), market)
	if err != nil {
		respondRepoError(c, "Failed to retrieve dashboard card data", err)
		return
	}

	c.JSON(http.StatusOK, dashboardCardDataResponse{JobMarket: service.JobMarketLabel(market), DashboardCardData: data})
}

type vacancyTrendResponse struct {
	FromDate    string                     `json:"from_date"`
	ToDate      string                     `json:"to_date"`
	JobMarket   string                     `json:"job_market"`
	Granularity string                     `json:"granularity"`
	Count       int                        `json:"count"`
	Data        []models.VacancyTrendPoint `json:"data"`
}

// This function returns vacancy counts over a date range with granularity that adapts
// to the range's length: daily under 60 days, monthly otherwise
func (h *Handler) GetVacancyTrendHandler(c *gin.Context) {
	q, ok := parseAnalyticsQuery(c)
	if !ok {
		return
	}

	results, granularity, err := h.Analytics.GetVacancyTrend(c.Request.Context(), q.Filter)
	if err != nil {
		respondRepoError(c, "Failed to retrieve vacancy trend data", err)
		return
	}

	c.JSON(http.StatusOK, vacancyTrendResponse{FromDate: q.FromStr, ToDate: q.ToStr, JobMarket: q.MarketStr, Granularity: granularity, Count: len(results), Data: results})
}
