package analytics

import (
	"context"
	"errors"
	"math"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/helper"

	"gorm.io/gorm"
)

type PostgresRepository struct {
	db *gorm.DB
}

func NewPostgresRepository(db *gorm.DB) Repository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) GetAuthRoleByID(ctx context.Context, authID uint64) (string, error) {
	var roleName string
	err := r.db.WithContext(ctx).
		Model(&models.Auth{}).
		Select("roles.name").
		Joins("JOIN roles ON roles.id = auths.role_id").
		Where("auths.id = ?", authID).
		Take(&roleName).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return "", nil
		}
		return "", helper.TranslateDBError(err)
	}
	return roleName, nil
}

func (r *PostgresRepository) GetCompanyIDByMemberAuthID(ctx context.Context, authID uint64) (uint64, error) {
	var companyID uint64
	err := r.db.WithContext(ctx).
		Table("company_members").
		Select("company_members.company_id").
		Joins("JOIN companies ON companies.id = company_members.company_id AND companies.deleted_at IS NULL").
		Joins("JOIN status_companies ON status_companies.id = companies.status_company_id AND status_companies.name = 'aprobada'").
		Where("company_members.auth_id = ? AND company_members.active = ? AND company_members.deleted_at IS NULL", authID, true).
		Take(&companyID).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return 0, nil
		}
		return 0, helper.TranslateDBError(err)
	}
	return companyID, nil
}

func (r *PostgresRepository) OfferBelongsToCompany(ctx context.Context, offerID uint64, companyID uint64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.JobOffer{}).
		Where("id = ? AND company_id = ?", offerID, companyID).
		Count(&count).Error
	if err != nil {
		return false, helper.TranslateDBError(err)
	}
	return count > 0, nil
}

func (r *PostgresRepository) GetStaffOverview(ctx context.Context) (*StaffOverview, error) {
	out := &StaffOverview{
		CompaniesByStatus:    make([]LabelCount, 0),
		OffersByStatus:       make([]LabelCount, 0),
		PostulationsByStatus: make([]LabelCount, 0),
		CandidatesByType:     make([]LabelCount, 0),
	}

	if err := r.db.WithContext(ctx).
		Table("companies").
		Select("sc.name AS label, COUNT(*) AS count").
		Joins("JOIN status_companies sc ON sc.id = companies.status_company_id").
		Where("companies.deleted_at IS NULL").
		Group("sc.name").
		Order("count DESC, sc.name ASC").
		Find(&out.CompaniesByStatus).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	for _, item := range out.CompaniesByStatus {
		out.TotalCompanies += item.Count
		switch item.Label {
		case "aprobada":
			out.ApprovedCompanies = item.Count
		case "pendiente":
			out.PendingCompanies = item.Count
		}
	}

	if err := r.db.WithContext(ctx).
		Table("job_offers").
		Select("sjo.name AS label, COUNT(*) AS count").
		Joins("JOIN status_job_offers sjo ON sjo.id = job_offers.status_job_offer_id").
		Where("job_offers.deleted_at IS NULL").
		Group("sjo.name").
		Order("count DESC, sjo.name ASC").
		Find(&out.OffersByStatus).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	for _, item := range out.OffersByStatus {
		out.TotalJobOffers += item.Count
		switch item.Label {
		case "publicada":
			out.PublishedJobOffers = item.Count
		case "pendiente":
			out.PendingJobOffers = item.Count
		}
	}

	if err := r.db.WithContext(ctx).
		Table("candidate_profiles").
		Select("candidate_type AS label, COUNT(*) AS count").
		Where("deleted_at IS NULL").
		Group("candidate_type").
		Order("count DESC, candidate_type ASC").
		Find(&out.CandidatesByType).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	for _, item := range out.CandidatesByType {
		out.TotalCandidates += item.Count
		switch item.Label {
		case "student":
			out.StudentsCount = item.Count
		case "graduate":
			out.GraduatesCount = item.Count
		case "external":
			out.ExternalsCount = item.Count
		}
	}

	if err := r.db.WithContext(ctx).
		Table("postulations").
		Select("sp.name AS label, COUNT(*) AS count").
		Joins("JOIN status_postulations sp ON sp.id = postulations.status_postulation_id").
		Where("postulations.deleted_at IS NULL").
		Group("sp.name").
		Order("count DESC, sp.name ASC").
		Find(&out.PostulationsByStatus).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	for _, item := range out.PostulationsByStatus {
		out.TotalPostulations += item.Count
		if item.Label == "aceptada" {
			out.AcceptedPostulations = item.Count
		}
	}
	if out.TotalPostulations > 0 {
		out.AcceptanceRate = math.Round((float64(out.AcceptedPostulations)/float64(out.TotalPostulations))*10000) / 100
	}

	return out, nil
}

func periodFormat(granularity string) (string, string) {
	if granularity == GranularityWeek {
		return "week", "YYYY-MM-DD"
	}
	return "month", "YYYY-MM"
}

func (r *PostgresRepository) queryPeriodSeries(ctx context.Context, table string, dateCol string, filter TrendFilter, extraWhere string, extraArgs ...any) ([]PeriodCount, error) {
	truncUnit, fmtMask := periodFormat(filter.Granularity)
	items := make([]PeriodCount, 0)

	q := r.db.WithContext(ctx).
		Table(table).
		Select("TO_CHAR(DATE_TRUNC('"+truncUnit+"', "+dateCol+"), '"+fmtMask+"') AS period, COUNT(*) AS count").
		Where(dateCol+" >= ? AND "+dateCol+" <= ?", filter.From, filter.To)

	if extraWhere != "" {
		q = q.Where(extraWhere, extraArgs...)
	}

	if err := q.Group("period").Order("period ASC").Find(&items).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return items, nil
}

func (r *PostgresRepository) GetStaffTrends(ctx context.Context, filter TrendFilter) (*StaffTrends, error) {
	offers, err := r.queryPeriodSeries(ctx, "job_offers", "created_at", filter, "deleted_at IS NULL")
	if err != nil {
		return nil, err
	}
	postulations, err := r.queryPeriodSeries(ctx, "postulations", "created_at", filter, "deleted_at IS NULL")
	if err != nil {
		return nil, err
	}
	candidates, err := r.queryPeriodSeries(ctx, "candidate_profiles", "created_at", filter, "deleted_at IS NULL")
	if err != nil {
		return nil, err
	}
	companies, err := r.queryPeriodSeries(ctx, "companies", "created_at", filter, "deleted_at IS NULL")
	if err != nil {
		return nil, err
	}

	return &StaffTrends{
		Granularity:  filter.Granularity,
		From:         filter.From.Format("2006-01-02"),
		To:           filter.To.Format("2006-01-02"),
		JobOffers:    offers,
		Postulations: postulations,
		Candidates:   candidates,
		Companies:    companies,
	}, nil
}

func (r *PostgresRepository) GetStaffSkillsGap(ctx context.Context, facultyID uint64, careerID uint64, limit int) ([]SkillGapItem, error) {
	items := make([]SkillGapItem, 0)

	supplyFilter := ""
	args := make([]any, 0, 3)

	if facultyID > 0 || careerID > 0 {
		supplyFilter = `
			JOIN candidate_profiles cp ON cp.auth_id = us.auth_id AND cp.deleted_at IS NULL
			JOIN academic_profiles ap ON ap.candidate_profile_id = cp.id AND ap.deleted_at IS NULL
		`
		whereParts := "WHERE 1=1"
		if facultyID > 0 {
			whereParts += " AND ap.faculty_id = ?"
			args = append(args, facultyID)
		}
		if careerID > 0 {
			whereParts += " AND ap.career_id = ?"
			args = append(args, careerID)
		}
		supplyFilter += " " + whereParts
	}

	args = append(args, limit)

	sql := `
		WITH demand AS (
			SELECT jos.skill_id, COUNT(DISTINCT jos.job_offer_id) AS demand_count
			FROM job_offer_skills jos
			JOIN job_offers jo ON jo.id = jos.job_offer_id AND jo.deleted_at IS NULL
			JOIN status_job_offers sjo ON sjo.id = jo.status_job_offer_id AND sjo.name = 'publicada'
			GROUP BY jos.skill_id
		),
		supply AS (
			SELECT us.skill_id, COUNT(DISTINCT us.auth_id) AS supply_count
			FROM user_skills us
			` + supplyFilter + `
			GROUP BY us.skill_id
		)
		SELECT
			s.id AS skill_id,
			s.name AS skill_name,
			COALESCE(s.category, '') AS category,
			d.demand_count,
			COALESCE(sup.supply_count, 0) AS supply_count,
			(d.demand_count - COALESCE(sup.supply_count, 0)) AS gap
		FROM demand d
		JOIN skills s ON s.id = d.skill_id
		LEFT JOIN supply sup ON sup.skill_id = d.skill_id
		ORDER BY d.demand_count DESC, gap DESC, s.name ASC
		LIMIT ?
	`

	if err := r.db.WithContext(ctx).Raw(sql, args...).Find(&items).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return items, nil
}

func (r *PostgresRepository) GetStaffSalaries(ctx context.Context, groupBy string) ([]SalaryStatItem, error) {
	items := make([]SalaryStatItem, 0)

	var labelExpr string
	var joinClause string
	switch groupBy {
	case SalaryGroupJobType:
		labelExpr = "jt.name"
		joinClause = "JOIN job_types jt ON jt.id = jo.job_type_id"
	case SalaryGroupSector:
		labelExpr = "COALESCE(NULLIF(TRIM(c.sector), ''), 'Sin especificar')"
		joinClause = "JOIN companies c ON c.id = jo.company_id"
	default:
		labelExpr = "jm.name"
		joinClause = "JOIN job_modalities jm ON jm.id = jo.job_modality_id"
	}

	sql := `
		SELECT
			` + labelExpr + ` AS label,
			COUNT(*) AS offer_count,
			ROUND(COALESCE(AVG(jo.salary_min), 0)::numeric, 2)::float8 AS avg_min,
			ROUND(COALESCE(AVG(COALESCE(jo.salary_max, jo.salary_min)), 0)::numeric, 2)::float8 AS avg_max,
			ROUND(COALESCE(MIN(jo.salary_min), 0)::numeric, 2)::float8 AS min_salary,
			ROUND(COALESCE(MAX(COALESCE(jo.salary_max, jo.salary_min)), 0)::numeric, 2)::float8 AS max_salary
		FROM job_offers jo
		JOIN status_job_offers sjo ON sjo.id = jo.status_job_offer_id
		` + joinClause + `
		WHERE jo.deleted_at IS NULL
		  AND sjo.name = 'publicada'
		  AND (jo.salary_min IS NOT NULL OR jo.salary_max IS NOT NULL)
		GROUP BY ` + labelExpr + `
		ORDER BY offer_count DESC, avg_max DESC
	`

	if err := r.db.WithContext(ctx).Raw(sql).Find(&items).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return items, nil
}

func (r *PostgresRepository) GetStaffGeo(ctx context.Context, pointsLimit int) (*StaffGeoStats, error) {
	out := &StaffGeoStats{
		ByRegion: make([]GeoRegionItem, 0),
		Points:   make([]GeoOfferPoint, 0),
	}

	regionSQL := `
		SELECT
			COALESCE(st.name, 'Sin estado') AS state_name,
			COALESCE(ci.name, 'Sin ciudad') AS city_name,
			COUNT(*) AS offer_count
		FROM job_offers jo
		JOIN status_job_offers sjo ON sjo.id = jo.status_job_offer_id
		JOIN companies c ON c.id = jo.company_id
		LEFT JOIN states st ON st.id = c.state_id
		LEFT JOIN cities ci ON ci.id = c.city_id
		WHERE jo.deleted_at IS NULL
		  AND sjo.name = 'publicada'
		GROUP BY st.name, ci.name
		ORDER BY offer_count DESC, state_name ASC, city_name ASC
		LIMIT 50
	`
	if err := r.db.WithContext(ctx).Raw(regionSQL).Find(&out.ByRegion).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}

	pointsSQL := `
		SELECT
			jo.id AS job_offer_id,
			jo.title,
			c.commercial_name AS company_name,
			jo.latitude::float8 AS latitude,
			jo.longitude::float8 AS longitude
		FROM job_offers jo
		JOIN status_job_offers sjo ON sjo.id = jo.status_job_offer_id
		JOIN companies c ON c.id = jo.company_id
		WHERE jo.deleted_at IS NULL
		  AND sjo.name = 'publicada'
		  AND jo.latitude IS NOT NULL
		  AND jo.longitude IS NOT NULL
		ORDER BY jo.created_at DESC
		LIMIT ?
	`
	if err := r.db.WithContext(ctx).Raw(pointsSQL, pointsLimit).Find(&out.Points).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}

	return out, nil
}

func (r *PostgresRepository) GetCompanyOverview(ctx context.Context, companyID uint64) (*CompanyOverview, error) {
	out := &CompanyOverview{
		CompanyID:      companyID,
		OffersByStatus: make([]LabelCount, 0),
	}

	if err := r.db.WithContext(ctx).
		Table("job_offers").
		Select("sjo.name AS label, COUNT(*) AS count").
		Joins("JOIN status_job_offers sjo ON sjo.id = job_offers.status_job_offer_id").
		Where("job_offers.deleted_at IS NULL AND job_offers.company_id = ?", companyID).
		Group("sjo.name").
		Order("count DESC, sjo.name ASC").
		Find(&out.OffersByStatus).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	for _, item := range out.OffersByStatus {
		out.TotalOffers += item.Count
		switch item.Label {
		case "publicada":
			out.PublishedOffers = item.Count
		case "pendiente":
			out.PendingOffers = item.Count
		case "cerrada":
			out.ClosedOffers = item.Count
		}
	}

	var postCounts []LabelCount
	if err := r.db.WithContext(ctx).
		Table("postulations p").
		Select("sp.name AS label, COUNT(*) AS count").
		Joins("JOIN job_offers jo ON jo.id = p.job_offer_id AND jo.deleted_at IS NULL").
		Joins("JOIN status_postulations sp ON sp.id = p.status_postulation_id").
		Where("p.deleted_at IS NULL AND jo.company_id = ?", companyID).
		Group("sp.name").
		Find(&postCounts).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	for _, item := range postCounts {
		out.TotalPostulations += item.Count
		if item.Label == "aceptada" {
			out.AcceptedPostulations = item.Count
		}
	}
	if out.TotalPostulations > 0 {
		out.ConversionRate = math.Round((float64(out.AcceptedPostulations)/float64(out.TotalPostulations))*10000) / 100
	}

	var interCounts []LabelCount
	if err := r.db.WithContext(ctx).
		Table("job_interactions ji").
		Select("ji.action AS label, COUNT(*) AS count").
		Joins("JOIN job_offers jo ON jo.id = ji.job_offer_id AND jo.deleted_at IS NULL").
		Where("jo.company_id = ?", companyID).
		Group("ji.action").
		Find(&interCounts).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	for _, item := range interCounts {
		switch item.Label {
		case "view":
			out.TotalViews = item.Count
		case "save":
			out.TotalSaves = item.Count
		case "dismiss":
			out.TotalDismisses = item.Count
		}
	}

	return out, nil
}

func (r *PostgresRepository) GetCompanyFunnel(ctx context.Context, companyID uint64, offerID uint64) (*CompanyFunnel, error) {
	out := &CompanyFunnel{
		CompanyID:  companyID,
		JobOfferID: offerID,
		Stages:     make([]LabelCount, 0),
	}

	q := r.db.WithContext(ctx).
		Table("postulations p").
		Select("sp.name AS label, COUNT(*) AS count").
		Joins("JOIN job_offers jo ON jo.id = p.job_offer_id AND jo.deleted_at IS NULL").
		Joins("JOIN status_postulations sp ON sp.id = p.status_postulation_id").
		Where("p.deleted_at IS NULL AND jo.company_id = ?", companyID)

	if offerID > 0 {
		q = q.Where("p.job_offer_id = ?", offerID)
	}

	if err := q.Group("sp.name").Order("count DESC, sp.name ASC").Find(&out.Stages).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	for _, s := range out.Stages {
		out.Total += s.Count
	}

	return out, nil
}

func (r *PostgresRepository) GetCompanyTrends(ctx context.Context, companyID uint64, filter TrendFilter) (*CompanyTrends, error) {
	truncUnit, fmtMask := periodFormat(filter.Granularity)

	postulations := make([]PeriodCount, 0)
	if err := r.db.WithContext(ctx).
		Table("postulations p").
		Select("TO_CHAR(DATE_TRUNC('"+truncUnit+"', p.created_at), '"+fmtMask+"') AS period, COUNT(*) AS count").
		Joins("JOIN job_offers jo ON jo.id = p.job_offer_id AND jo.deleted_at IS NULL").
		Where("p.deleted_at IS NULL AND jo.company_id = ? AND p.created_at >= ? AND p.created_at <= ?", companyID, filter.From, filter.To).
		Group("period").
		Order("period ASC").
		Find(&postulations).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}

	views := make([]PeriodCount, 0)
	if err := r.db.WithContext(ctx).
		Table("job_interactions ji").
		Select("TO_CHAR(DATE_TRUNC('"+truncUnit+"', ji.created_at), '"+fmtMask+"') AS period, COUNT(*) AS count").
		Joins("JOIN job_offers jo ON jo.id = ji.job_offer_id AND jo.deleted_at IS NULL").
		Where("jo.company_id = ? AND ji.action = 'view' AND ji.created_at >= ? AND ji.created_at <= ?", companyID, filter.From, filter.To).
		Group("period").
		Order("period ASC").
		Find(&views).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}

	saves := make([]PeriodCount, 0)
	if err := r.db.WithContext(ctx).
		Table("job_interactions ji").
		Select("TO_CHAR(DATE_TRUNC('"+truncUnit+"', ji.created_at), '"+fmtMask+"') AS period, COUNT(*) AS count").
		Joins("JOIN job_offers jo ON jo.id = ji.job_offer_id AND jo.deleted_at IS NULL").
		Where("jo.company_id = ? AND ji.action = 'save' AND ji.created_at >= ? AND ji.created_at <= ?", companyID, filter.From, filter.To).
		Group("period").
		Order("period ASC").
		Find(&saves).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}

	return &CompanyTrends{
		CompanyID:    companyID,
		Granularity:  filter.Granularity,
		From:         filter.From.Format("2006-01-02"),
		To:           filter.To.Format("2006-01-02"),
		Postulations: postulations,
		Views:        views,
		Saves:        saves,
	}, nil
}
