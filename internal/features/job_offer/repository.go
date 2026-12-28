package joboffer

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/helper"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PostgresRepository struct {
	db *gorm.DB
}

func NewPostgresRepository(db *gorm.DB) Repository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) WithTransaction(fn func(repo Repository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		txRepo := &PostgresRepository{db: tx}
		return fn(txRepo)
	})
}

func (r *PostgresRepository) GetAuthRoleByID(ctx context.Context, authID uint64) (string, error) {
	var roleName string
	err := r.db.WithContext(ctx).
		Model(&models.Auth{}).
		Select("roles.name").
		Joins("JOIN roles ON roles.id = auths.role_id").
		Where("auths.id = ? AND auths.deleted_at IS NULL", authID).
		Take(&roleName).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return "", nil
		}
		return "", helper.TranslateDBError(err)
	}
	return roleName, nil
}

func (r *PostgresRepository) GetCompanyMembershipByAuthID(ctx context.Context, authID uint64) (*CompanyMembership, error) {
	var row struct {
		CompanyID         uint64 `gorm:"column:company_id"`
		CompanyStatusName string `gorm:"column:status_name"`
	}
	err := r.db.WithContext(ctx).
		Table("company_members").
		Select("company_members.company_id, status_companies.name AS status_name").
		Joins("JOIN companies ON companies.id = company_members.company_id AND companies.deleted_at IS NULL").
		Joins("JOIN status_companies ON status_companies.id = companies.status_company_id").
		Where("company_members.auth_id = ? AND company_members.active = ? AND company_members.deleted_at IS NULL", authID, true).
		Take(&row).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}
	return &CompanyMembership{
		CompanyID:         row.CompanyID,
		CompanyStatusName: row.CompanyStatusName,
	}, nil
}

func (r *PostgresRepository) GetStatusIDByName(ctx context.Context, name string) (uint64, error) {
	var id uint64
	err := r.db.WithContext(ctx).
		Model(&models.StatusJobOffer{}).
		Select("id").
		Where("name = ?", name).
		Take(&id).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return 0, nil
		}
		return 0, helper.TranslateDBError(err)
	}
	return id, nil
}

func (r *PostgresRepository) GetModalityNameByID(ctx context.Context, modalityID uint64) (string, error) {
	var name string
	err := r.db.WithContext(ctx).
		Model(&models.JobModality{}).
		Select("name").
		Where("id = ? AND active = ?", modalityID, true).
		Take(&name).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return "", nil
		}
		return "", helper.TranslateDBError(err)
	}
	return name, nil
}

func (r *PostgresRepository) GetOfferStateByID(ctx context.Context, offerID uint64) (*OfferStateSnapshot, error) {
	var row struct {
		ID            uint64   `gorm:"column:id"`
		CompanyID     uint64   `gorm:"column:company_id"`
		StatusID      uint64   `gorm:"column:status_job_offer_id"`
		StatusName    string   `gorm:"column:status_name"`
		JobModalityID uint64   `gorm:"column:job_modality_id"`
		ForStudents   bool     `gorm:"column:for_students"`
		ForGraduates  bool     `gorm:"column:for_graduates"`
		ForExternals  bool     `gorm:"column:for_externals"`
		Latitude      *float64 `gorm:"column:latitude"`
		Longitude     *float64 `gorm:"column:longitude"`
	}
	err := r.db.WithContext(ctx).
		Table("job_offers").
		Select(`
			job_offers.id,
			job_offers.company_id,
			job_offers.status_job_offer_id,
			status_job_offers.name AS status_name,
			job_offers.job_modality_id,
			job_offers.for_students,
			job_offers.for_graduates,
			job_offers.for_externals,
			job_offers.latitude,
			job_offers.longitude
		`).
		Joins("JOIN status_job_offers ON status_job_offers.id = job_offers.status_job_offer_id").
		Where("job_offers.id = ? AND job_offers.deleted_at IS NULL", offerID).
		Take(&row).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}
	return &OfferStateSnapshot{
		ID:            row.ID,
		CompanyID:     row.CompanyID,
		StatusID:      row.StatusID,
		StatusName:    row.StatusName,
		JobModalityID: row.JobModalityID,
		ForStudents:   row.ForStudents,
		ForGraduates:  row.ForGraduates,
		ForExternals:  row.ForExternals,
		Latitude:      row.Latitude,
		Longitude:     row.Longitude,
	}, nil
}

func (r *PostgresRepository) GetOfferNotificationContact(ctx context.Context, offerID uint64) (string, string, error) {
	var row struct {
		Email string `gorm:"column:email"`
		Title string `gorm:"column:title"`
	}
	err := r.db.WithContext(ctx).
		Table("job_offers").
		Select("auths.email, job_offers.title").
		Joins("JOIN auths ON auths.id = job_offers.auth_id").
		Where("job_offers.id = ? AND job_offers.deleted_at IS NULL", offerID).
		Take(&row).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return "", "", nil
		}
		return "", "", helper.TranslateDBError(err)
	}
	return row.Email, row.Title, nil
}

func (r *PostgresRepository) getDetailsWhere(ctx context.Context, viewerAuthID uint64, whereClause string, args ...any) (*JobOfferDetailResponse, error) {
	var detail JobOfferDetailResponse

	viewerCols := `
			FALSE AS is_saved,
			FALSE AS has_applied,
			'' AS postulation_status,
	`
	selectArgs := make([]any, 0, 3)
	if viewerAuthID > 0 {
		viewerCols = `
			EXISTS (
				SELECT 1 FROM job_interactions ji_s
				WHERE ji_s.auth_id = ?
				  AND ji_s.job_offer_id = job_offers.id
				  AND ji_s.action = 'save'
			) AS is_saved,
			EXISTS (
				SELECT 1 FROM postulations p_v
				WHERE p_v.auth_id = ?
				  AND p_v.job_offer_id = job_offers.id
				  AND p_v.deleted_at IS NULL
			) AS has_applied,
			COALESCE(
				(
					SELECT sp_v.name
					FROM postulations p_v
					JOIN status_postulations sp_v ON sp_v.id = p_v.status_postulation_id
					WHERE p_v.auth_id = ?
					  AND p_v.job_offer_id = job_offers.id
					  AND p_v.deleted_at IS NULL
					LIMIT 1
				),
				''
			) AS postulation_status,
		`
		selectArgs = append(selectArgs, viewerAuthID, viewerAuthID, viewerAuthID)
	}

	err := r.db.WithContext(ctx).
		Table("job_offers").
		Select(`
			job_offers.id,
			job_offers.auth_id,
			job_offers.company_id,
			(
				SELECT jsonb_build_object(
					'id', c.id,
					'commercial_name', c.commercial_name,
					'logo_slug', COALESCE(f.slug, '')
				)
				FROM companies c
				LEFT JOIN files f ON f.id = c.logo_id
				WHERE c.id = job_offers.company_id
				LIMIT 1
			) AS company_raw,
			(
				SELECT jsonb_build_object('id', s.id, 'name', s.name)
				FROM status_job_offers s
				WHERE s.id = job_offers.status_job_offer_id
				LIMIT 1
			) AS status_raw,
			(
				SELECT jsonb_build_object('id', m.id, 'name', m.name)
				FROM job_modalities m
				WHERE m.id = job_offers.job_modality_id
				LIMIT 1
			) AS modality_raw,
			(
				SELECT jsonb_build_object('id', jt.id, 'name', jt.name)
				FROM job_types jt
				WHERE jt.id = job_offers.job_type_id
				LIMIT 1
			) AS job_type_raw,
			job_offers.reviewed_at,
			job_offers.review_notes,
			job_offers.title,
			job_offers.description,
			job_offers.salary_min,
			job_offers.salary_max,
			job_offers.salary_currency,
			job_offers.salary_period,
			job_offers.show_salary,
			job_offers.start_time,
			job_offers.end_time,
			job_offers.vacancies,
			job_offers.for_students,
			job_offers.for_graduates,
			job_offers.for_externals,
			job_offers.latitude,
			job_offers.longitude,
			job_offers.responsibilities,
			job_offers.skills_required,
			job_offers.benefits,
			job_offers.publication_date,
			job_offers.expiration_date,`+viewerCols+`
			job_offers.created_at,
			job_offers.updated_at
		`, selectArgs...).
		Where("job_offers.deleted_at IS NULL").
		Where(whereClause, args...).
		Find(&detail).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	if detail.ID == 0 {
		return nil, nil
	}

	if len(detail.CompanyRaw) > 0 && string(detail.CompanyRaw) != "null" {
		var comp CompanySummary
		if err := json.Unmarshal(detail.CompanyRaw, &comp); err != nil {
			return nil, err
		}
		detail.Company = &comp
	}
	if len(detail.StatusRaw) > 0 && string(detail.StatusRaw) != "null" {
		var item NamedItem
		if err := json.Unmarshal(detail.StatusRaw, &item); err != nil {
			return nil, err
		}
		detail.Status = &item
	}
	if len(detail.ModalityRaw) > 0 && string(detail.ModalityRaw) != "null" {
		var item NamedItem
		if err := json.Unmarshal(detail.ModalityRaw, &item); err != nil {
			return nil, err
		}
		detail.Modality = &item
	}
	if len(detail.JobTypeRaw) > 0 && string(detail.JobTypeRaw) != "null" {
		var item NamedItem
		if err := json.Unmarshal(detail.JobTypeRaw, &item); err != nil {
			return nil, err
		}
		detail.JobType = &item
	}

	return &detail, nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, offerID uint64, viewerAuthID uint64) (*JobOfferDetailResponse, error) {
	return r.getDetailsWhere(ctx, viewerAuthID, "job_offers.id = ?", offerID)
}

func queryJobOfferList(baseQuery *gorm.DB, viewerAuthID uint64, offset int, limit int) ([]JobOfferListItem, int64, error) {
	var totalCount int64
	countSession := baseQuery.Session(&gorm.Session{})
	dataSession := baseQuery.Session(&gorm.Session{})

	if err := countSession.Count(&totalCount).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	if totalCount == 0 {
		return []JobOfferListItem{}, 0, nil
	}

	viewerCols := `
		FALSE AS is_saved,
		FALSE AS has_applied,
		'' AS postulation_status,
	`
	selectArgs := make([]any, 0, 3)
	if viewerAuthID > 0 {
		viewerCols = `
		EXISTS (
			SELECT 1 FROM job_interactions ji_s
			WHERE ji_s.auth_id = ?
			  AND ji_s.job_offer_id = job_offers.id
			  AND ji_s.action = 'save'
		) AS is_saved,
		EXISTS (
			SELECT 1 FROM postulations p_v
			WHERE p_v.auth_id = ?
			  AND p_v.job_offer_id = job_offers.id
			  AND p_v.deleted_at IS NULL
		) AS has_applied,
		COALESCE(
			(
				SELECT sp_v.name
				FROM postulations p_v
				JOIN status_postulations sp_v ON sp_v.id = p_v.status_postulation_id
				WHERE p_v.auth_id = ?
				  AND p_v.job_offer_id = job_offers.id
				  AND p_v.deleted_at IS NULL
				LIMIT 1
			),
			''
		) AS postulation_status,
		`
		selectArgs = append(selectArgs, viewerAuthID, viewerAuthID, viewerAuthID)
	}

	var items []JobOfferListItem
	if err := dataSession.Select(`
		job_offers.id,
		job_offers.company_id,
		companies.commercial_name AS company_name,
		COALESCE(logo_files.slug, '') AS company_logo_slug,
		job_offers.status_job_offer_id AS status_id,
		status_job_offers.name AS status_name,
		job_offers.job_modality_id AS modality_id,
		job_modalities.name AS modality_name,
		job_offers.job_type_id AS job_type_id,
		job_types.name AS job_type_name,
		job_offers.title,
		job_offers.salary_min,
		job_offers.salary_max,
		job_offers.salary_currency,
		job_offers.salary_period,
		job_offers.show_salary,
		job_offers.vacancies,
		job_offers.for_students,
		job_offers.for_graduates,
		job_offers.for_externals,
		job_offers.latitude,
		job_offers.longitude,
		job_offers.publication_date,
		job_offers.expiration_date,`+viewerCols+`
		job_offers.created_at
	`, selectArgs...).
		Joins("JOIN companies ON companies.id = job_offers.company_id").
		Joins("LEFT JOIN files AS logo_files ON logo_files.id = companies.logo_id").
		Joins("JOIN status_job_offers ON status_job_offers.id = job_offers.status_job_offer_id").
		Joins("JOIN job_modalities ON job_modalities.id = job_offers.job_modality_id").
		Joins("JOIN job_types ON job_types.id = job_offers.job_type_id").
		Order("job_offers.publication_date DESC, job_offers.id DESC").
		Offset(offset).
		Limit(limit).
		Find(&items).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	return items, totalCount, nil
}

func (r *PostgresRepository) ListPublic(ctx context.Context, filter PublicFilter, offset int, limit int) ([]JobOfferListItem, int64, error) {
	baseQuery := r.db.WithContext(ctx).
		Table("job_offers").
		Joins("JOIN status_job_offers AS sjo_filter ON sjo_filter.id = job_offers.status_job_offer_id").
		Where("job_offers.deleted_at IS NULL").
		Where("sjo_filter.name = ?", StatusJobOfferPublished).
		Where("job_offers.expiration_date >= CURRENT_DATE")

	switch strings.ToLower(strings.TrimSpace(filter.Audience)) {
	case "student":
		baseQuery = baseQuery.Where("job_offers.for_students = ?", true)
	case "graduate":
		baseQuery = baseQuery.Where("job_offers.for_graduates = ?", true)
	case "external":
		baseQuery = baseQuery.Where("job_offers.for_externals = ?", true)
	}

	if filter.ModalityID > 0 {
		baseQuery = baseQuery.Where("job_offers.job_modality_id = ?", filter.ModalityID)
	}
	if filter.TypeID > 0 {
		baseQuery = baseQuery.Where("job_offers.job_type_id = ?", filter.TypeID)
	}
	if filter.MinSalary != nil && *filter.MinSalary > 0 {
		baseQuery = baseQuery.Where("COALESCE(job_offers.salary_max, job_offers.salary_min, 0) >= ?", *filter.MinSalary)
	}
	if q := strings.TrimSpace(filter.Search); q != "" {
		like := "%" + q + "%"
		baseQuery = baseQuery.Where("job_offers.title ILIKE ? OR job_offers.description ILIKE ? OR job_offers.skills_required ILIKE ?", like, like, like)
	}
	if filter.Latitude != nil && filter.Longitude != nil {
		radiusMeters := 25000.0
		if filter.RadiusKM != nil && *filter.RadiusKM > 0 {
			radiusMeters = *filter.RadiusKM * 1000.0
		}
		baseQuery = baseQuery.Where(
			"job_offers.location IS NOT NULL AND ST_DWithin(job_offers.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?)",
			*filter.Longitude,
			*filter.Latitude,
			radiusMeters,
		)
	}

	return queryJobOfferList(baseQuery, filter.ViewerAuthID, offset, limit)
}

func (r *PostgresRepository) ListByCompanyID(ctx context.Context, companyID uint64, statusID uint64, search string, offset int, limit int) ([]JobOfferListItem, int64, error) {
	baseQuery := r.db.WithContext(ctx).
		Table("job_offers").
		Where("job_offers.deleted_at IS NULL AND job_offers.company_id = ?", companyID)

	if statusID > 0 {
		baseQuery = baseQuery.Where("job_offers.status_job_offer_id = ?", statusID)
	}
	if q := strings.TrimSpace(search); q != "" {
		like := "%" + q + "%"
		baseQuery = baseQuery.Where("job_offers.title ILIKE ? OR job_offers.description ILIKE ?", like, like)
	}

	return queryJobOfferList(baseQuery, 0, offset, limit)
}

func (r *PostgresRepository) ListForStaff(ctx context.Context, statusID uint64, companyID uint64, search string, offset int, limit int) ([]JobOfferListItem, int64, error) {
	baseQuery := r.db.WithContext(ctx).
		Table("job_offers").
		Where("job_offers.deleted_at IS NULL")

	if statusID > 0 {
		baseQuery = baseQuery.Where("job_offers.status_job_offer_id = ?", statusID)
	}
	if companyID > 0 {
		baseQuery = baseQuery.Where("job_offers.company_id = ?", companyID)
	}
	if q := strings.TrimSpace(search); q != "" {
		like := "%" + q + "%"
		baseQuery = baseQuery.Where("job_offers.title ILIKE ? OR job_offers.description ILIKE ?", like, like)
	}

	return queryJobOfferList(baseQuery, 0, offset, limit)
}

func (r *PostgresRepository) Create(ctx context.Context, offer *models.JobOffer) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(offer).Error)
}

func (r *PostgresRepository) Update(ctx context.Context, offerID uint64, data map[string]any) error {
	result := r.db.WithContext(ctx).
		Model(&models.JobOffer{}).
		Where("id = ?", offerID).
		Updates(data)
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) UpdateReview(ctx context.Context, offerID uint64, statusID uint64, reviewedByID uint64, notes string) error {
	now := time.Now()
	result := r.db.WithContext(ctx).
		Model(&models.JobOffer{}).
		Where("id = ?", offerID).
		Updates(map[string]any{
			"status_job_offer_id": statusID,
			"reviewed_by_id":      reviewedByID,
			"reviewed_at":         &now,
			"review_notes":        notes,
		})
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) CreateApprovalLog(ctx context.Context, entry *models.JobOfferApprovalLog) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(entry).Error)
}

func (r *PostgresRepository) ListApprovalLogs(ctx context.Context, offerID uint64, offset int, limit int) ([]ApprovalLogItem, int64, error) {
	baseQuery := r.db.WithContext(ctx).
		Table("job_offer_approval_logs").
		Where("job_offer_approval_logs.job_offer_id = ?", offerID)

	var totalCount int64
	countSession := baseQuery.Session(&gorm.Session{})
	dataSession := baseQuery.Session(&gorm.Session{})

	if err := countSession.Count(&totalCount).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	if totalCount == 0 {
		return []ApprovalLogItem{}, 0, nil
	}

	var items []ApprovalLogItem
	if err := dataSession.Select(`
		job_offer_approval_logs.id,
		job_offer_approval_logs.job_offer_id,
		COALESCE(from_status.name, '') AS from_status_name,
		to_status.name AS to_status_name,
		reviewer.email AS reviewed_by_email,
		TRIM(CONCAT(COALESCE(sp.first_name, ''), ' ', COALESCE(sp.last_name, ''))) AS reviewed_by_name,
		job_offer_approval_logs.comment,
		job_offer_approval_logs.created_at
	`).
		Joins("LEFT JOIN status_job_offers AS from_status ON from_status.id = job_offer_approval_logs.from_status_id").
		Joins("JOIN status_job_offers AS to_status ON to_status.id = job_offer_approval_logs.to_status_id").
		Joins("JOIN auths AS reviewer ON reviewer.id = job_offer_approval_logs.reviewed_by_id").
		Joins("LEFT JOIN staff_profiles AS sp ON sp.auth_id = job_offer_approval_logs.reviewed_by_id").
		Order("job_offer_approval_logs.created_at DESC, job_offer_approval_logs.id DESC").
		Offset(offset).
		Limit(limit).
		Find(&items).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	return items, totalCount, nil
}

func (r *PostgresRepository) GetSkillsByOfferID(ctx context.Context, offerID uint64) ([]JobOfferSkillDetail, error) {
	items := make([]JobOfferSkillDetail, 0)
	err := r.db.WithContext(ctx).
		Table("job_offer_skills").
		Select(`
			job_offer_skills.id,
			job_offer_skills.skill_id,
			skills.name AS skill_name,
			skills.category,
			job_offer_skills.is_mandatory
		`).
		Joins("JOIN skills ON skills.id = job_offer_skills.skill_id").
		Where("job_offer_skills.job_offer_id = ?", offerID).
		Order("job_offer_skills.is_mandatory DESC, skills.name ASC").
		Find(&items).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return items, nil
}

func (r *PostgresRepository) AddSkill(ctx context.Context, skill *models.JobOfferSkill) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(skill).Error)
}

func (r *PostgresRepository) DeleteSkill(ctx context.Context, offerID uint64, skillID uint64) error {
	result := r.db.WithContext(ctx).
		Where("job_offer_id = ? AND skill_id = ?", offerID, skillID).
		Delete(&models.JobOfferSkill{})
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) GetLanguagesByOfferID(ctx context.Context, offerID uint64) ([]JobOfferLanguageDetail, error) {
	items := make([]JobOfferLanguageDetail, 0)
	err := r.db.WithContext(ctx).
		Table("job_offer_languages").
		Select(`
			job_offer_languages.id,
			job_offer_languages.language_id,
			languages.name AS language_name,
			job_offer_languages.min_level,
			job_offer_languages.min_level_rank
		`).
		Joins("JOIN languages ON languages.id = job_offer_languages.language_id").
		Where("job_offer_languages.job_offer_id = ?", offerID).
		Order("job_offer_languages.min_level_rank DESC, languages.name ASC").
		Find(&items).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return items, nil
}

func (r *PostgresRepository) AddLanguage(ctx context.Context, lang *models.JobOfferLanguage) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(lang).Error)
}

func (r *PostgresRepository) DeleteLanguage(ctx context.Context, offerID uint64, languageID uint64) error {
	result := r.db.WithContext(ctx).
		Where("job_offer_id = ? AND language_id = ?", offerID, languageID).
		Delete(&models.JobOfferLanguage{})
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) ListActiveSkills(ctx context.Context) ([]ActiveSkillItem, error) {
	items := make([]ActiveSkillItem, 0)
	err := r.db.WithContext(ctx).
		Table("skills").
		Select("id, name, COALESCE(category, '') AS category").
		Where("active = ?", true).
		Order("name ASC").
		Find(&items).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return items, nil
}

func (r *PostgresRepository) FindSimilarOffersByCompany(ctx context.Context, offerID uint64, companyID uint64, threshold float64, limit int) ([]SimilarJobOfferItem, error) {
	items := make([]SimilarJobOfferItem, 0)
	err := r.db.WithContext(ctx).
		Raw(`
			SELECT
				jo.id,
				jo.title,
				s.name AS status_name,
				ROUND((1 - (target.embedding <=> other.embedding))::numeric, 4)::float8 AS similarity,
				jo.publication_date,
				jo.expiration_date,
				jo.created_at
			FROM job_offer_vectors target
			JOIN job_offer_vectors other ON other.job_offer_id != target.job_offer_id
			JOIN job_offers jo ON jo.id = other.job_offer_id AND jo.deleted_at IS NULL
			JOIN status_job_offers s ON s.id = jo.status_job_offer_id
			WHERE target.job_offer_id = ?
			  AND target.embedding IS NOT NULL
			  AND other.embedding IS NOT NULL
			  AND jo.company_id = ?
			  AND (1 - (target.embedding <=> other.embedding)) >= ?
			ORDER BY similarity DESC, jo.id DESC
			LIMIT ?
		`, offerID, companyID, threshold, limit).
		Find(&items).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return items, nil
}

func (r *PostgresRepository) EvaluateOfferVectorBenchmark(ctx context.Context, offerID uint64) (VectorBenchmarkResult, error) {
	var row struct {
		GoodCount int64
		BadCount  int64
		SimGood   *float64
		SimBad    *float64
	}

	sql := `
		WITH offer_ratings AS (
			SELECT
				pr.job_offer_id,
				COUNT(*) AS review_count,
				AVG(pr.overall_score) AS avg_score
			FROM postulation_reviews pr
			GROUP BY pr.job_offer_id
			HAVING COUNT(*) >= ?
		),
		good_top AS (
			SELECT jov.embedding
			FROM offer_ratings r
			JOIN job_offer_vectors jov ON jov.job_offer_id = r.job_offer_id
			WHERE r.avg_score >= 3.8
			  AND jov.embedding IS NOT NULL
			  AND r.job_offer_id <> ?
			ORDER BY r.avg_score DESC, r.review_count DESC
			LIMIT 20
		),
		bad_bottom AS (
			SELECT jov.embedding
			FROM offer_ratings r
			JOIN job_offer_vectors jov ON jov.job_offer_id = r.job_offer_id
			WHERE r.avg_score <= 2.5
			  AND jov.embedding IS NOT NULL
			  AND r.job_offer_id <> ?
			ORDER BY r.avg_score ASC, r.review_count DESC
			LIMIT 20
		),
		good_centroid AS (
			SELECT COUNT(*) AS cnt, AVG(embedding) AS vec FROM good_top
		),
		bad_centroid AS (
			SELECT COUNT(*) AS cnt, AVG(embedding) AS vec FROM bad_bottom
		),
		target AS (
			SELECT embedding FROM job_offer_vectors WHERE job_offer_id = ?
		)
		SELECT
			COALESCE(gc.cnt, 0) AS good_count,
			COALESCE(bc.cnt, 0) AS bad_count,
			CASE
				WHEN t.embedding IS NOT NULL AND gc.vec IS NOT NULL
				THEN ROUND((1.0 - (t.embedding <=> gc.vec))::numeric, 4)::float8
			END AS sim_good,
			CASE
				WHEN t.embedding IS NOT NULL AND bc.vec IS NOT NULL
				THEN ROUND((1.0 - (t.embedding <=> bc.vec))::numeric, 4)::float8
			END AS sim_bad
		FROM good_centroid gc
		CROSS JOIN bad_centroid bc
		LEFT JOIN target t ON TRUE
	`

	if err := r.db.WithContext(ctx).Raw(sql, MinReviewsPerBenchmarkOffer, offerID, offerID, offerID).Find(&row).Error; err != nil {
		return VectorBenchmarkResult{}, helper.TranslateDBError(err)
	}

	res := VectorBenchmarkResult{
		GoodSampleCount:   row.GoodCount,
		BadSampleCount:    row.BadCount,
		SimilarityToBest:  row.SimGood,
		SimilarityToWorst: row.SimBad,
	}

	if row.GoodCount >= MinBenchmarkOffersPerGroup && row.BadCount >= MinBenchmarkOffersPerGroup && row.SimGood != nil && row.SimBad != nil {
		res.BenchmarkActive = true
		rawScore := 50.0 + (*row.SimGood-*row.SimBad)*250.0
		clamped := math.Max(0.0, math.Min(100.0, rawScore))
		rounded := math.Round(clamped*100) / 100
		res.VectorScore = &rounded
	}

	return res, nil
}
