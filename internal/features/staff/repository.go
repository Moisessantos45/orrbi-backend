package staff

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

func (r *PostgresRepository) GetAuthEmailByID(ctx context.Context, authID uint64) (string, error) {
	var email string
	err := r.db.WithContext(ctx).
		Model(&models.Auth{}).
		Select("email").
		Where("id = ? AND deleted_at IS NULL", authID).
		Take(&email).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return "", nil
		}
		return "", helper.TranslateDBError(err)
	}
	return email, nil
}

func (r *PostgresRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.Auth{}).
		Where("email = ?", email).
		Count(&count).Error
	if err != nil {
		return false, helper.TranslateDBError(err)
	}
	return count > 0, nil
}

func (r *PostgresRepository) GetRoleIDByName(ctx context.Context, name string) (uint64, error) {
	var id uint64
	err := r.db.WithContext(ctx).
		Model(&models.Role{}).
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

func (r *PostgresRepository) GetStatusUserIDByName(ctx context.Context, name string) (uint64, error) {
	var id uint64
	err := r.db.WithContext(ctx).
		Model(&models.StatusUser{}).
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

func (r *PostgresRepository) GetStatusCompanyIDByName(ctx context.Context, name string) (uint64, error) {
	var id uint64
	err := r.db.WithContext(ctx).
		Model(&models.StatusCompany{}).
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

const staffDetailSelectSQL = `
	staff_profiles.id,
	staff_profiles.auth_id,
	auths.email,
	staff_profiles.first_name,
	staff_profiles.last_name,
	staff_profiles.phone,
	COALESCE(avatar_files.slug, '') AS avatar_slug,
	(
		SELECT jsonb_build_object('id', r.id, 'name', r.name)
		FROM roles r
		WHERE r.id = auths.role_id
		LIMIT 1
	) AS role_raw,
	(
		SELECT jsonb_build_object('id', su.id, 'name', su.name)
		FROM status_users su
		WHERE su.id = auths.status_user_id
		LIMIT 1
	) AS status_raw,
	(
		SELECT jsonb_build_object('id', p.id, 'name', p.name)
		FROM positions p
		WHERE p.id = staff_profiles.position_id
		LIMIT 1
	) AS position_raw,
	(
		SELECT jsonb_build_object('id', c.id, 'name', c.name)
		FROM campus c
		WHERE c.id = staff_profiles.campus_id
		LIMIT 1
	) AS campus_raw,
	staff_profiles.created_at,
	staff_profiles.updated_at
`

func decodeStaffDetailJSON(detail *StaffDetailResponse) error {
	if len(detail.RoleRaw) > 0 && string(detail.RoleRaw) != "null" {
		var role NamedItem
		if err := json.Unmarshal(detail.RoleRaw, &role); err != nil {
			return err
		}
		detail.Role = &role
	}

	if len(detail.StatusRaw) > 0 && string(detail.StatusRaw) != "null" {
		var status NamedItem
		if err := json.Unmarshal(detail.StatusRaw, &status); err != nil {
			return err
		}
		detail.Status = &status
	}

	if len(detail.PositionRaw) > 0 && string(detail.PositionRaw) != "null" {
		var pos NamedItem
		if err := json.Unmarshal(detail.PositionRaw, &pos); err != nil {
			return err
		}
		detail.Position = &pos
	}

	if len(detail.CampusRaw) > 0 && string(detail.CampusRaw) != "null" {
		var campus NamedItem
		if err := json.Unmarshal(detail.CampusRaw, &campus); err != nil {
			return err
		}
		detail.Campus = &campus
	}

	return nil
}

func (r *PostgresRepository) getDetailsWhere(ctx context.Context, whereClause string, args ...any) (*StaffDetailResponse, error) {
	var detail StaffDetailResponse

	err := r.db.WithContext(ctx).
		Table("staff_profiles").
		Select(staffDetailSelectSQL).
		Joins("JOIN auths ON auths.id = staff_profiles.auth_id AND auths.deleted_at IS NULL").
		Joins("LEFT JOIN files AS avatar_files ON avatar_files.id = staff_profiles.avatar_id").
		Where("staff_profiles.deleted_at IS NULL").
		Where(whereClause, args...).
		Find(&detail).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	if detail.ID == 0 {
		return nil, nil
	}

	if err := decodeStaffDetailJSON(&detail); err != nil {
		return nil, err
	}

	return &detail, nil
}

func (r *PostgresRepository) GetByAuthID(ctx context.Context, authID uint64) (*StaffDetailResponse, error) {
	return r.getDetailsWhere(ctx, "staff_profiles.auth_id = ?", authID)
}

func (r *PostgresRepository) ListStaff(ctx context.Context) ([]StaffDetailResponse, error) {
	items := make([]StaffDetailResponse, 0)

	err := r.db.WithContext(ctx).
		Table("staff_profiles").
		Select(staffDetailSelectSQL).
		Joins("JOIN auths ON auths.id = staff_profiles.auth_id AND auths.deleted_at IS NULL").
		Joins("LEFT JOIN files AS avatar_files ON avatar_files.id = staff_profiles.avatar_id").
		Where("staff_profiles.deleted_at IS NULL").
		Order("staff_profiles.id ASC").
		Find(&items).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}

	for i := range items {
		if err := decodeStaffDetailJSON(&items[i]); err != nil {
			return nil, err
		}
	}

	return items, nil
}

func (r *PostgresRepository) CreateAuth(ctx context.Context, auth *models.Auth) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(auth).Error)
}

func (r *PostgresRepository) CreateStaffProfile(ctx context.Context, profile *models.StaffProfile) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(profile).Error)
}

func (r *PostgresRepository) UpdateStaffProfile(ctx context.Context, authID uint64, data map[string]any) error {
	result := r.db.WithContext(ctx).
		Model(&models.StaffProfile{}).
		Where("auth_id = ?", authID).
		Updates(data)
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) UpdateUserStatus(ctx context.Context, targetAuthID uint64, statusUserID uint64) error {
	result := r.db.WithContext(ctx).
		Model(&models.Auth{}).
		Where("id = ?", targetAuthID).
		Update("status_user_id", statusUserID)
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) UpdateUserPassword(ctx context.Context, targetAuthID uint64, passwordHash string) error {
	result := r.db.WithContext(ctx).
		Model(&models.Auth{}).
		Where("id = ?", targetAuthID).
		Update("password_hash", passwordHash)
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) UpdateUserEmailUnconfirmed(ctx context.Context, targetAuthID uint64, newEmail string) error {
	result := r.db.WithContext(ctx).
		Model(&models.Auth{}).
		Where("id = ?", targetAuthID).
		Updates(map[string]any{
			"email":           newEmail,
			"email_confirmed": false,
		})
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) CreateFile(ctx context.Context, file *models.File) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(file).Error)
}

func (r *PostgresRepository) UpdateAvatarID(ctx context.Context, authID uint64, fileID uint64) error {
	result := r.db.WithContext(ctx).
		Model(&models.StaffProfile{}).
		Where("auth_id = ?", authID).
		Update("avatar_id", fileID)
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) CreateCompany(ctx context.Context, company *models.Company) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(company).Error)
}

func (r *PostgresRepository) UpdateCompany(ctx context.Context, companyID uint64, data map[string]any) error {
	result := r.db.WithContext(ctx).
		Model(&models.Company{}).
		Where("id = ? AND deleted_at IS NULL", companyID).
		Updates(data)
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) CreateCompanyMember(ctx context.Context, member *models.CompanyMember) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(member).Error)
}

func (r *PostgresRepository) CreateCompanyApprovalLog(ctx context.Context, logEntry *models.CompanyApprovalLog) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(logEntry).Error)
}

func (r *PostgresRepository) ListCompanies(ctx context.Context, statusID uint64, search string, offset int, limit int) ([]CompanyListItem, int64, error) {
	baseQuery := r.db.WithContext(ctx).
		Table("companies").
		Where("companies.deleted_at IS NULL")

	if statusID > 0 {
		baseQuery = baseQuery.Where("companies.status_company_id = ?", statusID)
	}
	if q := strings.TrimSpace(search); q != "" {
		like := "%" + q + "%"
		baseQuery = baseQuery.Where("companies.commercial_name ILIKE ? OR companies.legal_name ILIKE ? OR companies.email ILIKE ?", like, like, like)
	}

	var totalCount int64
	countSession := baseQuery.Session(&gorm.Session{})
	dataSession := baseQuery.Session(&gorm.Session{})

	if err := countSession.Count(&totalCount).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	if totalCount == 0 {
		return []CompanyListItem{}, 0, nil
	}

	var items []CompanyListItem
	if err := dataSession.Select(`
		companies.id,
		companies.commercial_name,
		companies.legal_name,
		companies.tax_id,
		companies.email,
		companies.sector,
		companies.status_company_id AS status_id,
		status_companies.name AS status_name,
		COALESCE(logo_files.slug, '') AS logo_slug,
		companies.reviewed_at,
		companies.created_at
	`).
		Joins("JOIN status_companies ON status_companies.id = companies.status_company_id").
		Joins("LEFT JOIN files AS logo_files ON logo_files.id = companies.logo_id").
		Order("companies.created_at DESC, companies.id DESC").
		Offset(offset).
		Limit(limit).
		Find(&items).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	return items, totalCount, nil
}

func (r *PostgresRepository) GetCompanyByID(ctx context.Context, companyID uint64) (*CompanyDetailResponse, error) {
	var detail CompanyDetailResponse

	err := r.db.WithContext(ctx).
		Table("companies").
		Select(`
			companies.id,
			companies.created_by_id,
			COALESCE(creator_auth.email, '') AS created_by_email,
			(
				SELECT jsonb_build_object('id', sc.id, 'name', sc.name)
				FROM status_companies sc
				WHERE sc.id = companies.status_company_id
				LIMIT 1
			) AS status_raw,
			companies.reviewed_by_id,
			COALESCE(NULLIF(TRIM(CONCAT(COALESCE(reviewer_sp.first_name, ''), ' ', COALESCE(reviewer_sp.last_name, ''))), ''), reviewer_auth.email, '') AS reviewed_by_name,
			companies.reviewed_at,
			COALESCE(companies.review_notes, '') AS review_notes,
			companies.commercial_name,
			companies.legal_name,
			companies.tax_id,
			COALESCE(companies.description, '') AS description,
			COALESCE(companies.phone, '') AS phone,
			COALESCE(companies.email, '') AS email,
			COALESCE(companies.website, '') AS website,
			COALESCE(logo_files.slug, '') AS logo_slug,
			companies.country_id,
			COALESCE(countries.name, '') AS country_name,
			companies.state_id,
			COALESCE(states.name, '') AS state_name,
			companies.city_id,
			COALESCE(cities.name, '') AS city_name,
			COALESCE(companies.street, '') AS street,
			COALESCE(companies.external_number, '') AS external_number,
			COALESCE(companies.sector, '') AS sector,
			COALESCE(companies.type_organization, '') AS type_organization,
			COALESCE(companies.mission, '') AS mission,
			COALESCE(companies.vision, '') AS vision,
			COALESCE(companies.linkedin_url, '') AS linkedin_url,
			COALESCE(companies.responsible_first_name, '') AS responsible_first_name,
			COALESCE(companies.responsible_last_name, '') AS responsible_last_name,
			COALESCE(companies.responsible_phone, '') AS responsible_phone,
			COALESCE(companies.responsible_email, '') AS responsible_email,
			COALESCE(companies.responsible_position, '') AS responsible_position,
			COALESCE(companies.responsible_linkedin, '') AS responsible_linkedin,
			companies.created_at,
			companies.updated_at
		`).
		Joins("LEFT JOIN auths AS creator_auth ON creator_auth.id = companies.created_by_id").
		Joins("LEFT JOIN auths AS reviewer_auth ON reviewer_auth.id = companies.reviewed_by_id").
		Joins("LEFT JOIN staff_profiles AS reviewer_sp ON reviewer_sp.auth_id = companies.reviewed_by_id AND reviewer_sp.deleted_at IS NULL").
		Joins("LEFT JOIN files AS logo_files ON logo_files.id = companies.logo_id").
		Joins("LEFT JOIN countries ON countries.id = companies.country_id").
		Joins("LEFT JOIN states ON states.id = companies.state_id").
		Joins("LEFT JOIN cities ON cities.id = companies.city_id").
		Where("companies.deleted_at IS NULL AND companies.id = ?", companyID).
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

	return &detail, nil
}

func (r *PostgresRepository) GetCompanyCurrentStatus(ctx context.Context, companyID uint64) (uint64, error) {
	var statusID uint64
	err := r.db.WithContext(ctx).
		Model(&models.Company{}).
		Select("status_company_id").
		Where("id = ?", companyID).
		Take(&statusID).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return 0, nil
		}
		return 0, helper.TranslateDBError(err)
	}
	return statusID, nil
}

func (r *PostgresRepository) UpdateCompanyReview(ctx context.Context, companyID uint64, statusCompanyID uint64, reviewedByID uint64, reviewNotes string) error {
	now := time.Now()
	result := r.db.WithContext(ctx).
		Model(&models.Company{}).
		Where("id = ?", companyID).
		Updates(map[string]any{
			"status_company_id": statusCompanyID,
			"reviewed_by_id":    reviewedByID,
			"reviewed_at":       &now,
			"review_notes":      reviewNotes,
		})
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) GetCompanyMemberAuthIDs(ctx context.Context, companyID uint64) ([]uint64, error) {
	ids := make([]uint64, 0)
	err := r.db.WithContext(ctx).
		Table("company_members").
		Select("auth_id").
		Where("company_id = ? AND deleted_at IS NULL", companyID).
		Pluck("auth_id", &ids).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return ids, nil
}

func (r *PostgresRepository) GetCompanyMemberEmails(ctx context.Context, companyID uint64) ([]string, error) {
	emails := make([]string, 0)
	err := r.db.WithContext(ctx).
		Table("company_members").
		Select("auths.email").
		Joins("JOIN auths ON auths.id = company_members.auth_id AND auths.deleted_at IS NULL").
		Where("company_members.company_id = ? AND company_members.deleted_at IS NULL", companyID).
		Pluck("auths.email", &emails).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return emails, nil
}

func (r *PostgresRepository) GetCompanyNotificationContact(ctx context.Context, companyID uint64) (string, string, error) {
	var contact CompanyNotificationContact
	err := r.db.WithContext(ctx).
		Table("companies").
		Select("COALESCE(NULLIF(companies.email, ''), auths.email) AS email, companies.commercial_name").
		Joins("JOIN auths ON auths.id = companies.created_by_id").
		Where("companies.id = ? AND companies.deleted_at IS NULL", companyID).
		Take(&contact).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return "", "", nil
		}
		return "", "", helper.TranslateDBError(err)
	}
	return contact.Email, contact.CommercialName, nil
}

func (r *PostgresRepository) ListCompanyApprovalLogs(ctx context.Context, companyID uint64, offset int, limit int) ([]CompanyApprovalLogItem, int64, error) {
	baseQuery := r.db.WithContext(ctx).
		Table("company_approval_logs").
		Where("company_approval_logs.company_id = ?", companyID)

	var totalCount int64
	countSession := baseQuery.Session(&gorm.Session{})
	dataSession := baseQuery.Session(&gorm.Session{})

	if err := countSession.Count(&totalCount).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	if totalCount == 0 {
		return []CompanyApprovalLogItem{}, 0, nil
	}

	var items []CompanyApprovalLogItem
	if err := dataSession.Select(`
		company_approval_logs.id,
		company_approval_logs.company_id,
		COALESCE(from_status.name, '') AS from_status_name,
		to_status.name AS to_status_name,
		reviewer.email AS reviewed_by_email,
		TRIM(CONCAT(COALESCE(sp.first_name, ''), ' ', COALESCE(sp.last_name, ''))) AS reviewed_by_name,
		company_approval_logs.comment,
		company_approval_logs.created_at
	`).
		Joins("LEFT JOIN status_companies AS from_status ON from_status.id = company_approval_logs.from_status_id").
		Joins("JOIN status_companies AS to_status ON to_status.id = company_approval_logs.to_status_id").
		Joins("JOIN auths AS reviewer ON reviewer.id = company_approval_logs.reviewed_by_id").
		Joins("LEFT JOIN staff_profiles AS sp ON sp.auth_id = company_approval_logs.reviewed_by_id").
		Order("company_approval_logs.created_at DESC, company_approval_logs.id DESC").
		Offset(offset).
		Limit(limit).
		Find(&items).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	return items, totalCount, nil
}

func (r *PostgresRepository) ListCandidates(ctx context.Context, candidateType string, statusID uint64, search string, offset int, limit int) ([]CandidateListItem, int64, error) {
	baseQuery := r.db.WithContext(ctx).
		Table("auths").
		Joins("JOIN roles ON roles.id = auths.role_id").
		Joins("JOIN status_users ON status_users.id = auths.status_user_id").
		Joins("LEFT JOIN candidate_profiles cp ON cp.auth_id = auths.id AND cp.deleted_at IS NULL").
		Joins("LEFT JOIN academic_profiles ap ON ap.candidate_profile_id = cp.id AND ap.deleted_at IS NULL").
		Joins("LEFT JOIN careers ON careers.id = ap.career_id").
		Joins("LEFT JOIN files avatar_files ON avatar_files.id = cp.avatar_id").
		Where("auths.deleted_at IS NULL").
		Where("roles.name IN ?", []string{RoleStudent, RoleGraduate, RoleExternal})

	normalizedType := strings.ToLower(strings.TrimSpace(candidateType))
	if normalizedType != "" {
		baseQuery = baseQuery.Where("COALESCE(cp.candidate_type, roles.name) = ?", normalizedType)
	}
	if statusID > 0 {
		baseQuery = baseQuery.Where("auths.status_user_id = ?", statusID)
	}

	trimmed := strings.TrimSpace(search)
	if trimmed != "" {
		like := "%" + trimmed + "%"
		baseQuery = baseQuery.Where(
			"auths.email ILIKE ? OR COALESCE(cp.first_name, '') ILIKE ? OR COALESCE(cp.last_name, '') ILIKE ? OR TRIM(CONCAT(COALESCE(cp.first_name, ''), ' ', COALESCE(cp.last_name, ''))) ILIKE ? OR COALESCE(ap.key_unique, '') ILIKE ?",
			like, like, like, like, like,
		)
	}

	var totalCount int64
	countSession := baseQuery.Session(&gorm.Session{})
	dataSession := baseQuery.Session(&gorm.Session{})

	if err := countSession.Count(&totalCount).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	if totalCount == 0 {
		return []CandidateListItem{}, 0, nil
	}

	items := make([]CandidateListItem, 0)
	if err := dataSession.Select(`
		auths.id AS auth_id,
		COALESCE(cp.id, 0) AS candidate_profile_id,
		auths.email,
		auths.full_profile,
		COALESCE(cp.candidate_type, roles.name) AS candidate_type,
		COALESCE(cp.first_name, '') AS first_name,
		COALESCE(cp.last_name, '') AS last_name,
		COALESCE(ap.key_unique, '') AS key_unique,
		COALESCE(careers.name, '') AS career_name,
		ap.semester,
		ap.graduation_year,
		auths.status_user_id AS status_id,
		status_users.name AS status_name,
		COALESCE(avatar_files.slug, '') AS avatar_slug,
		auths.created_at
	`).
		Order("auths.created_at DESC, auths.id DESC").
		Offset(offset).
		Limit(limit).
		Find(&items).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	return items, totalCount, nil
}

func (r *PostgresRepository) GetCandidateByAuthID(ctx context.Context, targetAuthID uint64) (*CandidateDetailResponse, error) {
	var detail CandidateDetailResponse

	err := r.db.WithContext(ctx).
		Table("auths").
		Select(`
			auths.id AS auth_id,
			COALESCE(cp.id, 0) AS candidate_profile_id,
			auths.email,
			auths.full_profile,
			auths.email_confirmed,
			COALESCE(cp.candidate_type, roles.name) AS candidate_type,
			COALESCE(cp.first_name, '') AS first_name,
			COALESCE(cp.last_name, '') AS last_name,
			cp.curp,
			cp.immigration_number,
			COALESCE(cp.phone, '') AS phone,
			COALESCE(cp.cell_phone, '') AS cell_phone,
			COALESCE(cp.sex, '') AS sex,
			cp.birth_date,
			COALESCE(cp.description, '') AS description,
			COALESCE(cp.linkedin_url, '') AS linkedin_url,
			cp.country_id,
			COALESCE(countries.name, '') AS country_name,
			cp.state_id,
			COALESCE(states.name, '') AS state_name,
			cp.city_id,
			COALESCE(cities.name, '') AS city_name,
			COALESCE(avatar_files.slug, '') AS avatar_slug,
			COALESCE(cv_files.slug, '') AS cv_slug,
			(
				SELECT jsonb_build_object('id', su.id, 'name', su.name)
				FROM status_users su
				WHERE su.id = auths.status_user_id
				LIMIT 1
			) AS status_raw,
			(
				SELECT jsonb_build_object(
					'id', ap.id,
					'campus_id', ap.campus_id,
					'campus_name', c.name,
					'faculty_id', ap.faculty_id,
					'faculty_name', f.name,
					'career_id', ap.career_id,
					'career_name', ca.name,
					'key_unique', ap.key_unique,
					'semester', ap.semester,
					'graduation_year', ap.graduation_year
				)
				FROM academic_profiles ap
				JOIN campus c ON c.id = ap.campus_id
				JOIN faculties f ON f.id = ap.faculty_id
				JOIN careers ca ON ca.id = ap.career_id
				WHERE ap.candidate_profile_id = cp.id AND ap.deleted_at IS NULL
				LIMIT 1
			) AS academic_raw,
			auths.created_at,
			auths.updated_at
		`).
		Joins("JOIN roles ON roles.id = auths.role_id").
		Joins("LEFT JOIN candidate_profiles cp ON cp.auth_id = auths.id AND cp.deleted_at IS NULL").
		Joins("LEFT JOIN files avatar_files ON avatar_files.id = cp.avatar_id").
		Joins("LEFT JOIN files cv_files ON cv_files.id = cp.curriculum_vitae_id").
		Joins("LEFT JOIN countries ON countries.id = cp.country_id").
		Joins("LEFT JOIN states ON states.id = cp.state_id").
		Joins("LEFT JOIN cities ON cities.id = cp.city_id").
		Where("auths.id = ? AND auths.deleted_at IS NULL", targetAuthID).
		Where("roles.name IN ?", []string{RoleStudent, RoleGraduate, RoleExternal}).
		Find(&detail).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	if detail.AuthID == 0 {
		return nil, nil
	}

	if len(detail.StatusRaw) > 0 && string(detail.StatusRaw) != "null" {
		var status NamedItem
		if err := json.Unmarshal(detail.StatusRaw, &status); err != nil {
			return nil, err
		}
		detail.Status = &status
	}

	if len(detail.AcademicRaw) > 0 && string(detail.AcademicRaw) != "null" {
		var academic CandidateAcademicDetail
		if err := json.Unmarshal(detail.AcademicRaw, &academic); err != nil {
			return nil, err
		}
		detail.AcademicProfile = &academic
	}

	return &detail, nil
}

func (r *PostgresRepository) GetCandidateTypeTargetInfo(ctx context.Context, targetAuthID uint64) (*CandidateTypeTargetInfo, error) {
	var target CandidateTypeTargetInfo

	err := r.db.WithContext(ctx).
		Table("auths").
		Select(`
			auths.id AS auth_id,
			auths.email,
			roles.name AS role_name,
			auths.full_profile,
			COALESCE(cp.id, 0) AS candidate_profile_id,
			COALESCE(cp.candidate_type, roles.name) AS candidate_type,
			COALESCE(cp.first_name, '') AS first_name,
			COALESCE(cp.last_name, '') AS last_name,
			(ap.id IS NOT NULL) AS has_academic_profile
		`).
		Joins("JOIN roles ON roles.id = auths.role_id").
		Joins("LEFT JOIN candidate_profiles cp ON cp.auth_id = auths.id AND cp.deleted_at IS NULL").
		Joins("LEFT JOIN academic_profiles ap ON ap.candidate_profile_id = cp.id AND ap.deleted_at IS NULL").
		Where("auths.id = ? AND auths.deleted_at IS NULL", targetAuthID).
		Find(&target).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	if target.AuthID == 0 {
		return nil, nil
	}

	return &target, nil
}

func (r *PostgresRepository) UpdateUserRole(ctx context.Context, targetAuthID uint64, roleID uint64) error {
	result := r.db.WithContext(ctx).
		Model(&models.Auth{}).
		Where("id = ? AND deleted_at IS NULL", targetAuthID).
		Update("role_id", roleID)
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) UpdateCandidateType(ctx context.Context, candidateProfileID uint64, candidateType string) error {
	result := r.db.WithContext(ctx).
		Model(&models.CandidateProfile{}).
		Where("id = ? AND deleted_at IS NULL", candidateProfileID).
		Update("candidate_type", candidateType)
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) CreateAcademicProfile(ctx context.Context, academic *models.AcademicProfile) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(academic).Error)
}

func (r *PostgresRepository) UpdateAcademicProfileByCandidateID(ctx context.Context, candidateProfileID uint64, data map[string]any) error {
	result := r.db.WithContext(ctx).
		Model(&models.AcademicProfile{}).
		Where("candidate_profile_id = ? AND deleted_at IS NULL", candidateProfileID).
		Updates(data)
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) CreateCandidateTypeLog(ctx context.Context, logEntry *models.CandidateTypeLog) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(logEntry).Error)
}

func (r *PostgresRepository) ListCandidateTypeLogs(ctx context.Context, targetAuthID uint64, offset int, limit int) ([]CandidateTypeLogItem, int64, error) {
	baseQuery := r.db.WithContext(ctx).
		Table("candidate_type_logs").
		Where("candidate_type_logs.auth_id = ?", targetAuthID)

	var totalCount int64
	countSession := baseQuery.Session(&gorm.Session{})
	dataSession := baseQuery.Session(&gorm.Session{})

	if err := countSession.Count(&totalCount).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	if totalCount == 0 {
		return []CandidateTypeLogItem{}, 0, nil
	}

	items := make([]CandidateTypeLogItem, 0)
	if err := dataSession.Select(`
		candidate_type_logs.id,
		candidate_type_logs.auth_id,
		candidate_type_logs.from_type,
		candidate_type_logs.to_type,
		candidate_type_logs.changed_by_id,
		actor.email AS changed_by_email,
		TRIM(CONCAT(COALESCE(sp.first_name, ''), ' ', COALESCE(sp.last_name, ''))) AS changed_by_name,
		candidate_type_logs.graduation_year,
		candidate_type_logs.semester,
		candidate_type_logs.notes,
		candidate_type_logs.created_at
	`).
		Joins("JOIN auths AS actor ON actor.id = candidate_type_logs.changed_by_id").
		Joins("LEFT JOIN staff_profiles AS sp ON sp.auth_id = candidate_type_logs.changed_by_id AND sp.deleted_at IS NULL").
		Order("candidate_type_logs.created_at DESC, candidate_type_logs.id DESC").
		Offset(offset).
		Limit(limit).
		Find(&items).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	return items, totalCount, nil
}

func (r *PostgresRepository) GetActiveGraduationFormIDs(ctx context.Context) ([]uint64, error) {
	ids := make([]uint64, 0)
	now := time.Now()
	err := r.db.WithContext(ctx).
		Table("forms").
		Select("forms.id").
		Joins("JOIN status_forms sf ON sf.id = forms.status_form_id").
		Joins("JOIN form_types ft ON ft.id = forms.form_type_id").
		Where("forms.deleted_at IS NULL").
		Where("sf.name = ?", StatusFormActive).
		Where("ft.code = ? AND ft.active = ?", FormTypeGraduation, true).
		Where("(forms.starts_at IS NULL OR forms.starts_at <= ?)", now).
		Where("(forms.ends_at IS NULL OR forms.ends_at >= ?)", now).
		Order("forms.id ASC").
		Pluck("forms.id", &ids).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return ids, nil
}

func (r *PostgresRepository) ExistsFormAssignment(ctx context.Context, formID uint64, authID uint64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.FormAssignment{}).
		Where("form_id = ? AND auth_id = ?", formID, authID).
		Count(&count).Error
	if err != nil {
		return false, helper.TranslateDBError(err)
	}
	return count > 0, nil
}

func (r *PostgresRepository) CreateFormAssignment(ctx context.Context, assignment *models.FormAssignment) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(assignment).Error)
}

func (r *PostgresRepository) ListLoginLogs(ctx context.Context, filter LoginLogFilter, offset int, limit int) ([]LoginLogItem, int64, error) {
	baseQuery := r.db.WithContext(ctx).Table("login_logs")

	if filter.Role != "" {
		baseQuery = baseQuery.Where("login_logs.role_name = ?", filter.Role)
	}
	if filter.Platform != "" {
		baseQuery = baseQuery.Where("login_logs.platform = ?", filter.Platform)
	}
	if filter.Success != nil {
		baseQuery = baseQuery.Where("login_logs.success = ?", *filter.Success)
	}
	if filter.AuthID > 0 {
		baseQuery = baseQuery.Where("login_logs.auth_id = ?", filter.AuthID)
	}
	if filter.From != nil {
		baseQuery = baseQuery.Where("login_logs.created_at >= ?", *filter.From)
	}
	if filter.To != nil {
		baseQuery = baseQuery.Where("login_logs.created_at <= ?", *filter.To)
	}
	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		baseQuery = baseQuery.Where("login_logs.email ILIKE ? OR login_logs.ip_address ILIKE ?", like, like)
	}

	var totalCount int64
	countSession := baseQuery.Session(&gorm.Session{})
	dataSession := baseQuery.Session(&gorm.Session{})

	if err := countSession.Count(&totalCount).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	if totalCount == 0 {
		return []LoginLogItem{}, 0, nil
	}

	items := make([]LoginLogItem, 0)
	if err := dataSession.Select(`
		login_logs.id,
		login_logs.auth_id,
		login_logs.email,
		login_logs.role_name,
		login_logs.platform,
		login_logs.ip_address,
		login_logs.user_agent,
		login_logs.success,
		login_logs.failure_reason,
		login_logs.created_at
	`).
		Order("login_logs.created_at DESC, login_logs.id DESC").
		Offset(offset).
		Limit(limit).
		Find(&items).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	return items, totalCount, nil
}
