package analytics

import (
	"context"
	"orrbi/internal/shared/errorsx"
	"strings"
	"time"
)

const (
	RoleAdmin       = "admin"
	RoleManager     = "manager"
	RoleCoordinator = "coordinator"

	GranularityMonth = "month"
	GranularityWeek  = "week"

	SalaryGroupModality = "modality"
	SalaryGroupJobType  = "job_type"
	SalaryGroupSector   = "sector"

	DefaultSkillsGapLimit = 15
	MaxSkillsGapLimit     = 50
	DefaultGeoPointsLimit = 100
	MaxGeoPointsLimit     = 300
)

type LabelCount struct {
	Label string `json:"label"`
	Count int64  `json:"count"`
}

type PeriodCount struct {
	Period string `json:"period"`
	Count  int64  `json:"count"`
}

type StaffOverview struct {
	TotalCompanies       int64        `json:"total_companies"`
	ApprovedCompanies    int64        `json:"approved_companies"`
	PendingCompanies     int64        `json:"pending_companies"`
	TotalJobOffers       int64        `json:"total_job_offers"`
	PublishedJobOffers   int64        `json:"published_job_offers"`
	PendingJobOffers     int64        `json:"pending_job_offers"`
	TotalCandidates      int64        `json:"total_candidates"`
	StudentsCount        int64        `json:"students_count"`
	GraduatesCount       int64        `json:"graduates_count"`
	ExternalsCount       int64        `json:"externals_count"`
	TotalPostulations    int64        `json:"total_postulations"`
	AcceptedPostulations int64        `json:"accepted_postulations"`
	AcceptanceRate       float64      `json:"acceptance_rate"`
	CompaniesByStatus    []LabelCount `json:"companies_by_status"`
	OffersByStatus       []LabelCount `json:"offers_by_status"`
	PostulationsByStatus []LabelCount `json:"postulations_by_status"`
	CandidatesByType     []LabelCount `json:"candidates_by_type"`
}

type TrendFilter struct {
	From        time.Time
	To          time.Time
	Granularity string
}

type StaffTrends struct {
	Granularity  string        `json:"granularity"`
	From         string        `json:"from"`
	To           string        `json:"to"`
	JobOffers    []PeriodCount `json:"job_offers"`
	Postulations []PeriodCount `json:"postulations"`
	Candidates   []PeriodCount `json:"candidates"`
	Companies    []PeriodCount `json:"companies"`
}

type SkillGapItem struct {
	SkillID     uint64 `json:"skill_id"`
	SkillName   string `json:"skill_name"`
	Category    string `json:"category"`
	DemandCount int64  `json:"demand_count"`
	SupplyCount int64  `json:"supply_count"`
	Gap         int64  `json:"gap"`
}

type SalaryStatItem struct {
	Label      string  `json:"label"`
	OfferCount int64   `json:"offer_count"`
	AvgMin     float64 `json:"avg_min"`
	AvgMax     float64 `json:"avg_max"`
	MinSalary  float64 `json:"min_salary"`
	MaxSalary  float64 `json:"max_salary"`
}

type GeoRegionItem struct {
	StateName  string `json:"state_name"`
	CityName   string `json:"city_name"`
	OfferCount int64  `json:"offer_count"`
}

type GeoOfferPoint struct {
	JobOfferID  uint64  `json:"job_offer_id"`
	Title       string  `json:"title"`
	CompanyName string  `json:"company_name"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
}

type StaffGeoStats struct {
	ByRegion []GeoRegionItem `json:"by_region"`
	Points   []GeoOfferPoint `json:"points"`
}

type CompanyOverview struct {
	CompanyID            uint64       `json:"company_id"`
	TotalOffers          int64        `json:"total_offers"`
	PublishedOffers      int64        `json:"published_offers"`
	PendingOffers        int64        `json:"pending_offers"`
	ClosedOffers         int64        `json:"closed_offers"`
	TotalPostulations    int64        `json:"total_postulations"`
	AcceptedPostulations int64        `json:"accepted_postulations"`
	ConversionRate       float64      `json:"conversion_rate"`
	TotalViews           int64        `json:"total_views"`
	TotalSaves           int64        `json:"total_saves"`
	TotalDismisses       int64        `json:"total_dismisses"`
	OffersByStatus       []LabelCount `json:"offers_by_status"`
}

type CompanyFunnel struct {
	CompanyID  uint64       `json:"company_id"`
	JobOfferID uint64       `json:"job_offer_id,omitempty"`
	Total      int64        `json:"total"`
	Stages     []LabelCount `json:"stages"`
}

type CompanyTrends struct {
	CompanyID    uint64        `json:"company_id"`
	Granularity  string        `json:"granularity"`
	From         string        `json:"from"`
	To           string        `json:"to"`
	Postulations []PeriodCount `json:"postulations"`
	Views        []PeriodCount `json:"views"`
	Saves        []PeriodCount `json:"saves"`
}

type Repository interface {
	GetAuthRoleByID(ctx context.Context, authID uint64) (string, error)
	GetCompanyIDByMemberAuthID(ctx context.Context, authID uint64) (uint64, error)
	OfferBelongsToCompany(ctx context.Context, offerID uint64, companyID uint64) (bool, error)
	GetStaffOverview(ctx context.Context) (*StaffOverview, error)
	GetStaffTrends(ctx context.Context, filter TrendFilter) (*StaffTrends, error)
	GetStaffSkillsGap(ctx context.Context, facultyID uint64, careerID uint64, limit int) ([]SkillGapItem, error)
	GetStaffSalaries(ctx context.Context, groupBy string) ([]SalaryStatItem, error)
	GetStaffGeo(ctx context.Context, pointsLimit int) (*StaffGeoStats, error)
	GetCompanyOverview(ctx context.Context, companyID uint64) (*CompanyOverview, error)
	GetCompanyFunnel(ctx context.Context, companyID uint64, offerID uint64) (*CompanyFunnel, error)
	GetCompanyTrends(ctx context.Context, companyID uint64, filter TrendFilter) (*CompanyTrends, error)
}

type Service interface {
	GetStaffOverview(ctx context.Context, actorAuthID uint64) (*StaffOverview, error)
	GetStaffTrends(ctx context.Context, actorAuthID uint64, fromRaw string, toRaw string, granularity string) (*StaffTrends, error)
	GetStaffSkillsGap(ctx context.Context, actorAuthID uint64, facultyID uint64, careerID uint64, limit int) ([]SkillGapItem, error)
	GetStaffSalaries(ctx context.Context, actorAuthID uint64, groupBy string) ([]SalaryStatItem, error)
	GetStaffGeo(ctx context.Context, actorAuthID uint64, pointsLimit int) (*StaffGeoStats, error)
	GetCompanyOverview(ctx context.Context, authID uint64) (*CompanyOverview, error)
	GetCompanyFunnel(ctx context.Context, authID uint64, offerID uint64) (*CompanyFunnel, error)
	GetCompanyTrends(ctx context.Context, authID uint64, fromRaw string, toRaw string, granularity string) (*CompanyTrends, error)
}

func IsStaffRole(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case RoleAdmin, RoleManager, RoleCoordinator:
		return true
	default:
		return false
	}
}

func ParseTrendFilter(fromRaw string, toRaw string, granularityRaw string) (TrendFilter, error) {
	gran := strings.ToLower(strings.TrimSpace(granularityRaw))
	if gran == "" {
		gran = GranularityMonth
	}
	if gran != GranularityMonth && gran != GranularityWeek {
		return TrendFilter{}, errorsx.BadRequest("Parámetro 'granularity' inválido; permitidos: month, week")
	}

	now := time.Now().UTC()
	to := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, time.UTC)
	from := to.AddDate(0, -6, 0)
	from = time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, time.UTC)

	if s := strings.TrimSpace(fromRaw); s != "" {
		parsed, err := time.Parse("2006-01-02", s)
		if err != nil {
			return TrendFilter{}, errorsx.BadRequest("Parámetro 'from' inválido; usa formato YYYY-MM-DD")
		}
		from = time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, time.UTC)
	}

	if s := strings.TrimSpace(toRaw); s != "" {
		parsed, err := time.Parse("2006-01-02", s)
		if err != nil {
			return TrendFilter{}, errorsx.BadRequest("Parámetro 'to' inválido; usa formato YYYY-MM-DD")
		}
		to = time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 23, 59, 59, 0, time.UTC)
	}

	if from.After(to) {
		return TrendFilter{}, errorsx.BadRequest("La fecha 'from' no puede ser mayor que 'to'")
	}

	return TrendFilter{
		From:        from,
		To:          to,
		Granularity: gran,
	}, nil
}

func NormalizeSalaryGroupBy(raw string) (string, error) {
	g := strings.ToLower(strings.TrimSpace(raw))
	if g == "" {
		return SalaryGroupModality, nil
	}
	switch g {
	case SalaryGroupModality, SalaryGroupJobType, SalaryGroupSector:
		return g, nil
	default:
		return "", errorsx.BadRequest("Parámetro 'group_by' inválido; permitidos: modality, job_type, sector")
	}
}

func ClampLimit(raw int, defaultVal int, maxVal int) int {
	if raw <= 0 {
		return defaultVal
	}
	if raw > maxVal {
		return maxVal
	}
	return raw
}
