package postulation

import (
	"context"
	"encoding/json"
	"errors"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/helper"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

func (r *PostgresRepository) GetCandidateEligibility(ctx context.Context, authID uint64) (*CandidateEligibility, error) {
	var row struct {
		ProfileID         uint64  `gorm:"column:id"`
		CandidateType     string  `gorm:"column:candidate_type"`
		CurriculumVitaeID *uint64 `gorm:"column:curriculum_vitae_id"`
	}
	err := r.db.WithContext(ctx).
		Table("candidate_profiles").
		Select("id, candidate_type, curriculum_vitae_id").
		Where("auth_id = ? AND deleted_at IS NULL", authID).
		Take(&row).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}
	return &CandidateEligibility{
		ProfileID:         row.ProfileID,
		CandidateType:     row.CandidateType,
		CurriculumVitaeID: row.CurriculumVitaeID,
	}, nil
}

func (r *PostgresRepository) GetOfferForApply(ctx context.Context, offerID uint64) (*OfferApplySnapshot, error) {
	var row struct {
		ID             uint64    `gorm:"column:id"`
		CompanyID      uint64    `gorm:"column:company_id"`
		StatusName     string    `gorm:"column:status_name"`
		ForStudents    bool      `gorm:"column:for_students"`
		ForGraduates   bool      `gorm:"column:for_graduates"`
		ForExternals   bool      `gorm:"column:for_externals"`
		ExpirationDate time.Time `gorm:"column:expiration_date"`
	}
	err := r.db.WithContext(ctx).
		Table("job_offers").
		Select(`
			job_offers.id,
			job_offers.company_id,
			status_job_offers.name AS status_name,
			job_offers.for_students,
			job_offers.for_graduates,
			job_offers.for_externals,
			job_offers.expiration_date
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
	return &OfferApplySnapshot{
		ID:             row.ID,
		CompanyID:      row.CompanyID,
		StatusName:     row.StatusName,
		ForStudents:    row.ForStudents,
		ForGraduates:   row.ForGraduates,
		ForExternals:   row.ForExternals,
		ExpirationDate: row.ExpirationDate,
	}, nil
}

func (r *PostgresRepository) GetCompanyIDByMemberAuthID(ctx context.Context, authID uint64) (uint64, error) {
	var companyID uint64
	err := r.db.WithContext(ctx).
		Table("company_members").
		Select("company_members.company_id").
		Joins("JOIN companies ON companies.id = company_members.company_id AND companies.deleted_at IS NULL").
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

func (r *PostgresRepository) GetOfferCompanyID(ctx context.Context, offerID uint64) (uint64, error) {
	var companyID uint64
	err := r.db.WithContext(ctx).
		Table("job_offers").
		Select("company_id").
		Where("id = ? AND deleted_at IS NULL", offerID).
		Take(&companyID).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return 0, nil
		}
		return 0, helper.TranslateDBError(err)
	}
	return companyID, nil
}

func (r *PostgresRepository) GetStatusIDByName(ctx context.Context, name string) (uint64, error) {
	var id uint64
	err := r.db.WithContext(ctx).
		Model(&models.StatusPostulation{}).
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

func (r *PostgresRepository) ExistsByAuthAndOffer(ctx context.Context, authID uint64, offerID uint64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.Postulation{}).
		Where("auth_id = ? AND job_offer_id = ?", authID, offerID).
		Count(&count).Error
	if err != nil {
		return false, helper.TranslateDBError(err)
	}
	return count > 0, nil
}

func (r *PostgresRepository) GetStateByID(ctx context.Context, postulationID uint64) (*PostulationStateSnapshot, error) {
	var row struct {
		ID         uint64 `gorm:"column:id"`
		AuthID     uint64 `gorm:"column:auth_id"`
		JobOfferID uint64 `gorm:"column:job_offer_id"`
		CompanyID  uint64 `gorm:"column:company_id"`
		StatusID   uint64 `gorm:"column:status_postulation_id"`
		StatusName          string    `gorm:"column:status_name"`
		OfferStatusName     string    `gorm:"column:offer_status_name"`
		OfferExpirationDate time.Time `gorm:"column:offer_expiration_date"`
		CreatedAt           time.Time `gorm:"column:created_at"`
	}
	err := r.db.WithContext(ctx).
		Table("postulations").
		Select(`
			postulations.id,
			postulations.auth_id,
			postulations.job_offer_id,
			job_offers.company_id,
			postulations.status_postulation_id,
			status_postulations.name AS status_name,
			status_job_offers.name AS offer_status_name,
			job_offers.expiration_date AS offer_expiration_date,
			postulations.created_at
		`).
		Joins("JOIN job_offers ON job_offers.id = postulations.job_offer_id").
		Joins("JOIN status_job_offers ON status_job_offers.id = job_offers.status_job_offer_id").
		Joins("JOIN status_postulations ON status_postulations.id = postulations.status_postulation_id").
		Where("postulations.id = ? AND postulations.deleted_at IS NULL", postulationID).
		Take(&row).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}
	return &PostulationStateSnapshot{
		ID:                  row.ID,
		AuthID:              row.AuthID,
		JobOfferID:          row.JobOfferID,
		CompanyID:           row.CompanyID,
		StatusID:            row.StatusID,
		StatusName:          row.StatusName,
		OfferStatusName:     row.OfferStatusName,
		OfferExpirationDate: row.OfferExpirationDate,
		CreatedAt:           row.CreatedAt,
	}, nil
}

func (r *PostgresRepository) GetNotificationContact(ctx context.Context, postulationID uint64) (string, string, string, error) {
	var row struct {
		Email         string `gorm:"column:email"`
		CandidateName string `gorm:"column:candidate_name"`
		OfferTitle    string `gorm:"column:offer_title"`
	}
	err := r.db.WithContext(ctx).
		Table("postulations").
		Select(`
			auths.email,
			TRIM(CONCAT(COALESCE(cp.first_name, ''), ' ', COALESCE(cp.last_name, ''))) AS candidate_name,
			job_offers.title AS offer_title
		`).
		Joins("JOIN auths ON auths.id = postulations.auth_id").
		Joins("LEFT JOIN candidate_profiles cp ON cp.auth_id = postulations.auth_id AND cp.deleted_at IS NULL").
		Joins("JOIN job_offers ON job_offers.id = postulations.job_offer_id").
		Where("postulations.id = ? AND postulations.deleted_at IS NULL", postulationID).
		Take(&row).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return "", "", "", nil
		}
		return "", "", "", helper.TranslateDBError(err)
	}
	return row.Email, row.CandidateName, row.OfferTitle, nil
}

func (r *PostgresRepository) getDetailsWhere(ctx context.Context, whereClause string, args ...any) (*PostulationDetailResponse, error) {
	var detail PostulationDetailResponse

	err := r.db.WithContext(ctx).
		Table("postulations").
		Select(`
			postulations.id,
			postulations.auth_id,
			postulations.job_offer_id,
			(
				SELECT jsonb_build_object('id', sp.id, 'name', sp.name)
				FROM status_postulations sp
				WHERE sp.id = postulations.status_postulation_id
				LIMIT 1
			) AS status_raw,
			(
				SELECT jsonb_build_object(
					'id', jo.id,
					'title', jo.title,
					'company_id', c.id,
					'commercial_name', c.commercial_name,
					'logo_slug', COALESCE(f.slug, '')
				)
				FROM job_offers jo
				JOIN companies c ON c.id = jo.company_id
				LEFT JOIN files f ON f.id = c.logo_id
				WHERE jo.id = postulations.job_offer_id
				LIMIT 1
			) AS offer_raw,
			(
				SELECT jsonb_build_object(
					'auth_id', a.id,
					'email', a.email,
					'first_name', COALESCE(cp.first_name, ''),
					'last_name', COALESCE(cp.last_name, ''),
					'candidate_type', COALESCE(cp.candidate_type, ''),
					'avatar_slug', COALESCE(af.slug, '')
				)
				FROM auths a
				LEFT JOIN candidate_profiles cp ON cp.auth_id = a.id AND cp.deleted_at IS NULL
				LEFT JOIN files af ON af.id = cp.avatar_id
				WHERE a.id = postulations.auth_id
				LIMIT 1
			) AS candidate_raw,
			COALESCE(cv_files.slug, '') AS cv_slug,
			postulations.cover_letter,
			postulations.review_notes,
			postulations.reject_reason,
			postulations.rating,
			postulations.accepted_at,
			postulations.rejected_at,
			postulations.created_at,
			postulations.updated_at
		`).
		Joins("LEFT JOIN files AS cv_files ON cv_files.id = postulations.curriculum_vitae_id").
		Where("postulations.deleted_at IS NULL").
		Where(whereClause, args...).
		Find(&detail).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	if detail.ID == 0 {
		return nil, nil
	}

	if len(detail.StatusRaw) > 0 && string(detail.StatusRaw) != "null" {
		var status NamedItem
		if err := json.Unmarshal(detail.StatusRaw, &status); err != nil {
			return nil, err
		}
		detail.Status = &status
	}
	if len(detail.OfferRaw) > 0 && string(detail.OfferRaw) != "null" {
		var offer OfferSummary
		if err := json.Unmarshal(detail.OfferRaw, &offer); err != nil {
			return nil, err
		}
		detail.Offer = &offer
	}
	if len(detail.CandidateRaw) > 0 && string(detail.CandidateRaw) != "null" {
		var cand CandidateSummary
		if err := json.Unmarshal(detail.CandidateRaw, &cand); err != nil {
			return nil, err
		}
		detail.Candidate = &cand
	}

	return &detail, nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, postulationID uint64) (*PostulationDetailResponse, error) {
	return r.getDetailsWhere(ctx, "postulations.id = ?", postulationID)
}

func (r *PostgresRepository) Create(ctx context.Context, postulation *models.Postulation) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(postulation).Error)
}

func (r *PostgresRepository) UpsertApplyInteraction(ctx context.Context, interaction *models.JobInteraction) error {
	now := time.Now()
	err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "auth_id"}, {Name: "job_offer_id"}},
		DoUpdates: clause.Assignments(map[string]any{
			"action":     interaction.Action,
			"updated_at": now,
		}),
	}).Create(interaction).Error
	return helper.TranslateDBError(err)
}

func (r *PostgresRepository) UpdateStatus(ctx context.Context, postulationID uint64, data map[string]any) error {
	result := r.db.WithContext(ctx).
		Model(&models.Postulation{}).
		Where("id = ?", postulationID).
		Updates(data)
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) CreateStatusLog(ctx context.Context, entry *models.PostulationStatusLog) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(entry).Error)
}

func (r *PostgresRepository) ListStatusLogs(ctx context.Context, postulationID uint64, offset int, limit int) ([]PostulationStatusLogItem, int64, error) {
	baseQuery := r.db.WithContext(ctx).
		Table("postulation_status_logs").
		Where("postulation_status_logs.postulation_id = ?", postulationID)

	var totalCount int64
	countSession := baseQuery.Session(&gorm.Session{})
	dataSession := baseQuery.Session(&gorm.Session{})

	if err := countSession.Count(&totalCount).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	if totalCount == 0 {
		return []PostulationStatusLogItem{}, 0, nil
	}

	var items []PostulationStatusLogItem
	if err := dataSession.Select(`
		postulation_status_logs.id,
		postulation_status_logs.postulation_id,
		COALESCE(from_status.name, '') AS from_status_name,
		to_status.name AS to_status_name,
		reviewer.email AS reviewed_by_email,
		postulation_status_logs.comment,
		postulation_status_logs.created_at
	`).
		Joins("LEFT JOIN status_postulations AS from_status ON from_status.id = postulation_status_logs.from_status_id").
		Joins("JOIN status_postulations AS to_status ON to_status.id = postulation_status_logs.to_status_id").
		Joins("JOIN auths AS reviewer ON reviewer.id = postulation_status_logs.reviewed_by_id").
		Order("postulation_status_logs.created_at DESC, postulation_status_logs.id DESC").
		Offset(offset).
		Limit(limit).
		Find(&items).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	return items, totalCount, nil
}

func (r *PostgresRepository) ListByAuthID(ctx context.Context, authID uint64, statusID uint64, offset int, limit int) ([]MyPostulationItem, int64, error) {
	baseQuery := r.db.WithContext(ctx).
		Table("postulations").
		Where("postulations.deleted_at IS NULL AND postulations.auth_id = ?", authID)

	if statusID > 0 {
		baseQuery = baseQuery.Where("postulations.status_postulation_id = ?", statusID)
	}

	var totalCount int64
	countSession := baseQuery.Session(&gorm.Session{})
	dataSession := baseQuery.Session(&gorm.Session{})

	if err := countSession.Count(&totalCount).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	if totalCount == 0 {
		return []MyPostulationItem{}, 0, nil
	}

	var items []MyPostulationItem
	if err := dataSession.Select(`
		postulations.id,
		postulations.job_offer_id,
		job_offers.title AS job_offer_title,
		companies.id AS company_id,
		companies.commercial_name AS company_name,
		COALESCE(logo_files.slug, '') AS company_logo_slug,
		postulations.status_postulation_id AS status_id,
		status_postulations.name AS status_name,
		postulations.review_notes,
		postulations.reject_reason,
		postulations.rating,
		postulations.accepted_at,
		postulations.rejected_at,
		status_job_offers.name AS offer_status_name,
		job_offers.expiration_date AS offer_expiration_date,
		EXISTS (
			SELECT 1 FROM postulation_reviews pr
			WHERE pr.postulation_id = postulations.id
		) AS has_reviewed,
		postulations.created_at
	`).
		Joins("JOIN job_offers ON job_offers.id = postulations.job_offer_id").
		Joins("JOIN status_job_offers ON status_job_offers.id = job_offers.status_job_offer_id").
		Joins("JOIN companies ON companies.id = job_offers.company_id").
		Joins("LEFT JOIN files AS logo_files ON logo_files.id = companies.logo_id").
		Joins("JOIN status_postulations ON status_postulations.id = postulations.status_postulation_id").
		Order("postulations.created_at DESC, postulations.id DESC").
		Offset(offset).
		Limit(limit).
		Find(&items).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	return items, totalCount, nil
}

func (r *PostgresRepository) ListByOfferID(ctx context.Context, offerID uint64, statusID uint64, search string, sortBy string, offset int, limit int) ([]OfferApplicantItem, int64, error) {
	baseQuery := r.db.WithContext(ctx).
		Table("postulations").
		Joins("JOIN auths ON auths.id = postulations.auth_id").
		Joins("LEFT JOIN candidate_profiles cp ON cp.auth_id = postulations.auth_id AND cp.deleted_at IS NULL").
		Where("postulations.deleted_at IS NULL AND postulations.job_offer_id = ?", offerID)

	if statusID > 0 {
		baseQuery = baseQuery.Where("postulations.status_postulation_id = ?", statusID)
	}
	if q := strings.TrimSpace(search); q != "" {
		like := "%" + q + "%"
		baseQuery = baseQuery.Where("cp.first_name ILIKE ? OR cp.last_name ILIKE ? OR auths.email ILIKE ?", like, like, like)
	}

	var totalCount int64
	countSession := baseQuery.Session(&gorm.Session{})
	dataSession := baseQuery.Session(&gorm.Session{})

	if err := countSession.Count(&totalCount).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	if totalCount == 0 {
		return []OfferApplicantItem{}, 0, nil
	}

	vectorExpr := `
		CASE
			WHEN COALESCE(cm.base_vector, cm.interest_vector) IS NOT NULL AND jov.embedding IS NOT NULL
			THEN GREATEST(0.0, LEAST(1.0, 1.0 - (jov.embedding <=> COALESCE(cm.base_vector, cm.interest_vector))))
			ELSE 0.5
		END
	`

	skillsExpr := `
		COALESCE(
			(
				SELECT CASE
					WHEN SUM(CASE WHEN jos.is_mandatory THEN 2.0 ELSE 1.0 END) = 0 THEN 0.5
					ELSE SUM(CASE WHEN us.id IS NOT NULL THEN (CASE WHEN jos.is_mandatory THEN 2.0 ELSE 1.0 END) ELSE 0.0 END)
						/ SUM(CASE WHEN jos.is_mandatory THEN 2.0 ELSE 1.0 END)
				END
				FROM job_offer_skills jos
				LEFT JOIN user_skills us ON us.skill_id = jos.skill_id AND us.auth_id = postulations.auth_id
				WHERE jos.job_offer_id = postulations.job_offer_id
			),
			0.5
		)
	`

	languageExpr := `
		COALESCE(
			(
				SELECT CASE
					WHEN COUNT(*) = 0 THEN 1.0
					ELSE COUNT(CASE WHEN ul.level_rank >= jol.min_level_rank THEN 1 END)::float / COUNT(*)::float
				END
				FROM job_offer_languages jol
				LEFT JOIN user_languages ul ON ul.language_id = jol.language_id AND ul.auth_id = postulations.auth_id
				WHERE jol.job_offer_id = postulations.job_offer_id
			),
			1.0
		)
	`

	orderClause := "postulations.created_at DESC, postulations.id DESC"
	if sortBy == SortMatch {
		orderClause = "match_score DESC, postulations.created_at DESC, postulations.id DESC"
	}

	var items []OfferApplicantItem
	if err := dataSession.Select(`
		postulations.id,
		postulations.auth_id,
		auths.email,
		COALESCE(cp.first_name, '') AS first_name,
		COALESCE(cp.last_name, '') AS last_name,
		COALESCE(cp.candidate_type, '') AS candidate_type,
		COALESCE(avatar_files.slug, '') AS avatar_slug,
		COALESCE(cv_files.slug, '') AS cv_slug,
		postulations.status_postulation_id AS status_id,
		status_postulations.name AS status_name,
		postulations.cover_letter,
		postulations.review_notes,
		postulations.reject_reason,
		postulations.rating,
		postulations.accepted_at,
		postulations.rejected_at,
		postulations.created_at,
		ROUND((` + vectorExpr + `)::numeric, 4)::float8 AS vector_score,
		ROUND((` + skillsExpr + `)::numeric, 4)::float8 AS skills_score,
		ROUND((` + languageExpr + `)::numeric, 4)::float8 AS language_score,
		ROUND((0.50 * (` + vectorExpr + `) + 0.35 * (` + skillsExpr + `) + 0.15 * (` + languageExpr + `))::numeric, 4)::float8 AS match_score,
		(
			SELECT COUNT(*)
			FROM job_offer_skills jos
			JOIN user_skills us ON us.skill_id = jos.skill_id AND us.auth_id = postulations.auth_id
			WHERE jos.job_offer_id = postulations.job_offer_id AND jos.is_mandatory = true
		) AS mandatory_skills_matched,
		(
			SELECT COUNT(*)
			FROM job_offer_skills jos
			WHERE jos.job_offer_id = postulations.job_offer_id AND jos.is_mandatory = true
		) AS mandatory_skills_total
	`).
		Joins("LEFT JOIN files AS avatar_files ON avatar_files.id = cp.avatar_id").
		Joins("LEFT JOIN files AS cv_files ON cv_files.id = postulations.curriculum_vitae_id").
		Joins("JOIN status_postulations ON status_postulations.id = postulations.status_postulation_id").
		Joins("LEFT JOIN candidate_matches cm ON cm.auth_id = postulations.auth_id").
		Joins("LEFT JOIN job_offer_vectors jov ON jov.job_offer_id = postulations.job_offer_id").
		Order(orderClause).
		Offset(offset).
		Limit(limit).
		Find(&items).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	return items, totalCount, nil
}

func (r *PostgresRepository) ExistsReviewByPostulationID(ctx context.Context, postulationID uint64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.PostulationReview{}).
		Where("postulation_id = ?", postulationID).
		Count(&count).Error
	if err != nil {
		return false, helper.TranslateDBError(err)
	}
	return count > 0, nil
}

func (r *PostgresRepository) CreateReview(ctx context.Context, review *models.PostulationReview) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(review).Error)
}

func (r *PostgresRepository) GetCompanyTransparency(ctx context.Context, companyID uint64) (*CompanyTransparencyResponse, error) {
	var reviewAgg struct {
		TotalReviews    int64
		AvgClarity      *float64
		AvgTransparency *float64
		AvgResponseTime *float64
		AvgFeedback     *float64
		OverallRating   *float64
	}

	if err := r.db.WithContext(ctx).
		Raw(`
			SELECT
				COUNT(*) AS total_reviews,
				ROUND(AVG(clarity_rating)::numeric, 2)::float8 AS avg_clarity,
				ROUND(AVG(transparency_rating)::numeric, 2)::float8 AS avg_transparency,
				ROUND(AVG(response_time_rating)::numeric, 2)::float8 AS avg_response_time,
				ROUND(AVG(feedback_rating)::numeric, 2)::float8 AS avg_feedback,
				ROUND(AVG(overall_score)::numeric, 2)::float8 AS overall_rating
			FROM postulation_reviews
			WHERE company_id = ?
		`, companyID).
		Find(&reviewAgg).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}

	var responseAgg struct {
		TotalPostulations int64
		RespondedCount    int64
		AvgResponseHours  *float64
	}

	if err := r.db.WithContext(ctx).
		Raw(`
			WITH first_response AS (
				SELECT
					p.id AS postulation_id,
					p.created_at AS applied_at,
					sp.name AS current_status,
					MIN(psl.created_at) AS first_log_at
				FROM postulations p
				JOIN job_offers jo ON jo.id = p.job_offer_id AND jo.deleted_at IS NULL
				JOIN status_postulations sp ON sp.id = p.status_postulation_id
				LEFT JOIN postulation_status_logs psl ON psl.postulation_id = p.id
				WHERE p.deleted_at IS NULL
				  AND jo.company_id = ?
				  AND sp.name <> 'retirada'
				GROUP BY p.id, p.created_at, sp.name
			)
			SELECT
				COUNT(*) AS total_postulations,
				COUNT(CASE WHEN current_status <> 'pendiente' OR first_log_at IS NOT NULL THEN 1 END) AS responded_count,
				ROUND(AVG(
					CASE
						WHEN first_log_at IS NOT NULL
						THEN GREATEST(0.0, EXTRACT(EPOCH FROM (first_log_at - applied_at)) / 3600.0)
					END
				)::numeric, 1)::float8 AS avg_response_hours
			FROM first_response
		`, companyID).
		Find(&responseAgg).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}

	out := &CompanyTransparencyResponse{
		CompanyID:                  companyID,
		TotalReviews:               reviewAgg.TotalReviews,
		HasEnoughReviews:           reviewAgg.TotalReviews >= MinReviewsForPublicRating,
		TotalPostulationsEvaluated: responseAgg.TotalPostulations,
		AvgResponseHours:           responseAgg.AvgResponseHours,
	}

	if out.HasEnoughReviews {
		out.AvgClarity = reviewAgg.AvgClarity
		out.AvgTransparency = reviewAgg.AvgTransparency
		out.AvgResponseTime = reviewAgg.AvgResponseTime
		out.AvgFeedback = reviewAgg.AvgFeedback
		out.OverallRating = reviewAgg.OverallRating
	}

	if responseAgg.TotalPostulations > 0 {
		out.ResponseRate = float64(int((float64(responseAgg.RespondedCount)/float64(responseAgg.TotalPostulations))*10000+0.5)) / 100.0
	}

	return out, nil
}
