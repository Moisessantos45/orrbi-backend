package staff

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
		FROM campuses c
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
		Scan(&detail).Error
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
		Scan(&items).Error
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

func (r *PostgresRepository) CreateCompanyMember(ctx context.Context, member *models.CompanyMember) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(member).Error)
}

func (r *PostgresRepository) CreateCompanyApprovalLog(ctx context.Context, logEntry *models.CompanyApprovalLog) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(logEntry).Error)
}
