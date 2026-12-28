package company

import (
	"context"
	"encoding/json"
	"errors"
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

func (r *PostgresRepository) GetAuthEmailByID(ctx context.Context, authID uint64) (string, error) {
	var email string
	err := r.db.WithContext(ctx).
		Model(&models.Auth{}).
		Select("email").
		Where("id = ?", authID).
		Take(&email).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return "", nil
		}
		return "", helper.TranslateDBError(err)
	}
	return email, nil
}

func (r *PostgresRepository) GetStatusIDByName(ctx context.Context, name string) (uint64, error) {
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

func (r *PostgresRepository) GetMemberAccessByAuthID(ctx context.Context, authID uint64) (*MemberAccess, error) {
	var row struct {
		CompanyID uint64 `gorm:"column:company_id"`
		Role      string `gorm:"column:role"`
	}
	err := r.db.WithContext(ctx).
		Table("company_members").
		Select("company_members.company_id, company_members.role").
		Joins("JOIN companies ON companies.id = company_members.company_id AND companies.deleted_at IS NULL").
		Where("company_members.auth_id = ? AND company_members.active = ? AND company_members.deleted_at IS NULL", authID, true).
		Take(&row).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}
	return &MemberAccess{CompanyID: row.CompanyID, Role: row.Role}, nil
}

func (r *PostgresRepository) GetMemberAuthIDByID(ctx context.Context, companyID uint64, memberID uint64) (uint64, error) {
	var authID uint64
	err := r.db.WithContext(ctx).
		Table("company_members").
		Select("auth_id").
		Where("id = ? AND company_id = ? AND deleted_at IS NULL", memberID, companyID).
		Take(&authID).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return 0, nil
		}
		return 0, helper.TranslateDBError(err)
	}
	return authID, nil
}

func (r *PostgresRepository) GetCompanyStatusByID(ctx context.Context, companyID uint64) (uint64, string, error) {
	var row struct {
		StatusID   uint64 `gorm:"column:status_company_id"`
		StatusName string `gorm:"column:status_name"`
	}
	err := r.db.WithContext(ctx).
		Table("companies").
		Select("companies.status_company_id, status_companies.name AS status_name").
		Joins("JOIN status_companies ON status_companies.id = companies.status_company_id").
		Where("companies.id = ? AND companies.deleted_at IS NULL", companyID).
		Take(&row).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return 0, "", nil
		}
		return 0, "", helper.TranslateDBError(err)
	}
	return row.StatusID, row.StatusName, nil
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

func (r *PostgresRepository) getDetailsWhere(ctx context.Context, whereClause string, args ...any) (*CompanyDetailResponse, error) {
	var detail CompanyDetailResponse

	err := r.db.WithContext(ctx).
		Table("companies").
		Select(`
			companies.id,
			companies.created_by_id,
			COALESCE(cm.role, '') AS member_role,
			(
				SELECT jsonb_build_object(
					'id', sc.id,
					'name', sc.name
				)
				FROM status_companies sc
				WHERE sc.id = companies.status_company_id
				LIMIT 1
			) AS status_raw,
			companies.reviewed_at,
			companies.review_notes,
			companies.commercial_name,
			companies.legal_name,
			companies.tax_id,
			companies.description,
			companies.phone,
			companies.email,
			companies.website,
			COALESCE(logo_files.slug, '') AS logo_slug,
			companies.country_id,
			COALESCE(countries.name, '') AS country_name,
			companies.state_id,
			COALESCE(states.name, '') AS state_name,
			companies.city_id,
			COALESCE(cities.name, '') AS city_name,
			companies.street,
			companies.external_number,
			companies.sector,
			companies.type_organization,
			companies.mission,
			companies.vision,
			companies.linkedin_url,
			companies.responsible_first_name,
			companies.responsible_last_name,
			companies.responsible_phone,
			companies.responsible_email,
			companies.responsible_position,
			companies.responsible_linkedin,
			companies.created_at,
			companies.updated_at
		`).
		Joins("JOIN company_members cm ON cm.company_id = companies.id AND cm.active = true AND cm.deleted_at IS NULL").
		Joins("LEFT JOIN files AS logo_files ON logo_files.id = companies.logo_id").
		Joins("LEFT JOIN countries ON countries.id = companies.country_id").
		Joins("LEFT JOIN states ON states.id = companies.state_id").
		Joins("LEFT JOIN cities ON cities.id = companies.city_id").
		Where("companies.deleted_at IS NULL").
		Where(whereClause, args...).
		Find(&detail).Error

	if err != nil {
		return nil, helper.TranslateDBError(err)
	}

	if detail.ID == 0 {
		return nil, nil
	}

	if len(detail.StatusRaw) > 0 && string(detail.StatusRaw) != "null" {
		var status CompanyStatusItem
		if err := json.Unmarshal(detail.StatusRaw, &status); err != nil {
			return nil, err
		}
		detail.Status = &status
	}

	return &detail, nil
}

func (r *PostgresRepository) GetByMemberAuthID(ctx context.Context, authID uint64) (*CompanyDetailResponse, error) {
	return r.getDetailsWhere(ctx, "cm.auth_id = ?", authID)
}

func (r *PostgresRepository) GetMembersByCompanyID(ctx context.Context, companyID uint64) ([]CompanyMemberDetail, error) {
	members := make([]CompanyMemberDetail, 0)
	err := r.db.WithContext(ctx).
		Table("company_members").
		Select(`
			company_members.id,
			company_members.company_id,
			company_members.auth_id,
			auths.email,
			company_members.role,
			company_members.active,
			company_members.created_at
		`).
		Joins("JOIN auths ON auths.id = company_members.auth_id").
		Where("company_members.company_id = ? AND company_members.deleted_at IS NULL", companyID).
		Order("company_members.id ASC").
		Find(&members).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return members, nil
}

func (r *PostgresRepository) CreateCompany(ctx context.Context, company *models.Company) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(company).Error)
}

func (r *PostgresRepository) CreateAuth(ctx context.Context, auth *models.Auth) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(auth).Error)
}

func (r *PostgresRepository) CreateApprovalLog(ctx context.Context, logEntry *models.CompanyApprovalLog) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(logEntry).Error)
}

func (r *PostgresRepository) SetMemberActive(ctx context.Context, companyID uint64, memberID uint64, active bool) error {
	result := r.db.WithContext(ctx).
		Model(&models.CompanyMember{}).
		Where("id = ? AND company_id = ?", memberID, companyID).
		Update("active", active)
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) ListApprovalLogs(ctx context.Context, companyID uint64, offset int, limit int) ([]ApprovalLogItem, int64, error) {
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
		return []ApprovalLogItem{}, 0, nil
	}

	var items []ApprovalLogItem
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

func (r *PostgresRepository) CreateMember(ctx context.Context, member *models.CompanyMember) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(member).Error)
}

func (r *PostgresRepository) UpdateCompany(ctx context.Context, companyID uint64, data map[string]any) error {
	result := r.db.WithContext(ctx).
		Model(&models.Company{}).
		Where("id = ?", companyID).
		Updates(data)

	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}

	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}

	return nil
}

func (r *PostgresRepository) SetFullProfile(ctx context.Context, authID uint64, complete bool) error {
	return helper.TranslateDBError(
		r.db.WithContext(ctx).Model(&models.Auth{}).Where("id = ?", authID).Update("full_profile", complete).Error,
	)
}

func (r *PostgresRepository) CreateFile(ctx context.Context, file *models.File) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(file).Error)
}

func (r *PostgresRepository) UpdateLogoID(ctx context.Context, companyID uint64, fileID uint64) error {
	result := r.db.WithContext(ctx).
		Model(&models.Company{}).
		Where("id = ?", companyID).
		Update("logo_id", fileID)

	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}

	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}

	return nil
}
