package auth

import (
	"context"
	"errors"
	"fmt"
	"log"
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

func (r *PostgresRepository) GetRoleIDByName(name string) (uint64, error) {
	var id uint64
	err := r.db.Model(&models.Role{}).Select("id").Where("name = ?", name).Take(&id).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return 0, nil
		}
		return 0, helper.TranslateDBError(err)
	}
	return id, nil
}

func (r *PostgresRepository) GetPublicRoles(ctx context.Context) ([]models.Role, error) {
	var roles []models.Role
	err := r.db.WithContext(ctx).
		Where("name IN ?", PublicRoleNames).
		Order("id ASC").
		Find(&roles).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return roles, nil
}

func (r *PostgresRepository) GetInternalRoles(ctx context.Context) ([]models.Role, error) {
	var roles []models.Role
	err := r.db.WithContext(ctx).
		Where("name IN ?", InternalRoleNames).
		Order("id ASC").
		Find(&roles).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return roles, nil
}

func (r *PostgresRepository) GetStatusIDByName(name string) (uint64, error) {
	var id uint64
	err := r.db.Model(&models.StatusUser{}).Select("id").Where("name = ?", name).Take(&id).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return 0, nil
		}
		return 0, helper.TranslateDBError(err)
	}
	return id, nil
}

func (r *PostgresRepository) GetByEmail(email string) (*models.Auth, error) {
	var user models.Auth
	err := r.db.
		Joins("JOIN status_users ON status_users.id = auths.status_user_id").
		Preload("Role").
		Preload("StatusUser").
		Where("auths.email = ? AND auths.email_confirmed = ? AND status_users.name = ?", email, true, StatusEnabled).
		First(&user).Error

	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	return &user, nil
}

func (r *PostgresRepository) GetByEmailAny(email string) (*models.Auth, error) {
	var user models.Auth
	err := r.db.Preload("Role").Preload("StatusUser").Where("email = ?", email).First(&user).Error

	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	return &user, nil
}

func (r *PostgresRepository) GetBasicByID(id uint64) (*UserBasic, error) {
	var user UserBasic
	err := r.db.Model(&models.Auth{}).
		Select("auths.id, auths.email").
		Joins("JOIN status_users ON status_users.id = auths.status_user_id").
		Where("auths.id = ? AND auths.email_confirmed = ? AND status_users.name = ?", id, true, StatusEnabled).
		Take(&user).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	return &user, nil
}

func (r *PostgresRepository) GetBasicByEmail(email string) (*UserBasic, error) {
	var user UserBasic
	err := r.db.Model(&models.Auth{}).
		Select("auths.id, auths.email").
		Joins("JOIN status_users ON status_users.id = auths.status_user_id").
		Where("auths.email = ? AND auths.email_confirmed = ? AND status_users.name = ?", email, true, StatusEnabled).
		Take(&user).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	return &user, nil
}

func (r *PostgresRepository) GetBasicByEmailAny(email string) (*UserBasic, error) {
	var user UserBasic
	err := r.db.Model(&models.Auth{}).Select("id, email").Where("email = ?", email).Take(&user).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	return &user, nil
}

func (r *PostgresRepository) GetPasswordHashByID(id uint64) (string, error) {
	var passwordHash string
	err := r.db.Model(&models.Auth{}).
		Select("auths.password_hash").
		Joins("JOIN status_users ON status_users.id = auths.status_user_id").
		Where("auths.id = ? AND auths.email_confirmed = ? AND status_users.name = ?", id, true, StatusEnabled).
		Take(&passwordHash).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return "", nil
		}
		return "", helper.TranslateDBError(err)
	}

	return passwordHash, nil
}

func (r *PostgresRepository) GetTwoFactorByID(id uint64) (*TwoFactorInfo, error) {
	var info TwoFactorInfo
	err := r.db.Model(&models.Auth{}).
		Select("auths.two_factor_enabled, auths.two_factor_secret").
		Joins("JOIN status_users ON status_users.id = auths.status_user_id").
		Where("auths.id = ? AND auths.email_confirmed = ? AND status_users.name = ?", id, true, StatusEnabled).
		Take(&info).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	return &info, nil
}

func (r *PostgresRepository) ExistsByEmail(email string) (bool, error) {
	var count int64
	err := r.db.Model(&models.Auth{}).Where("email = ?", email).Count(&count).Error
	if err != nil {
		return false, helper.TranslateDBError(err)
	}

	return count > 0, nil
}

func (r *PostgresRepository) GetActiveUserByEmail(ctx context.Context, email string) (*models.Auth, error) {
	var user models.Auth
	err := r.db.
		WithContext(ctx).
		Preload("Role").
		Preload("StatusUser").
		Where("email = ?", email).
		First(&user).Error

	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	if user.StatusUser.Name != StatusEnabled {
		log.Printf("Intento de inicio de sesión con cuenta en estatus %q: %s", user.StatusUser.Name, email)
		return nil, errorsx.ErrCodeAccountInactive
	}

	if !user.EmailConfirmed {
		log.Printf("Intento de inicio de sesión con email no verificado: %s", email)
		return nil, errorsx.ErrCodeEmailNotVerified
	}

	return &user, nil
}

func (r *PostgresRepository) GetByID(userId uint64) (*models.Auth, error) {
	var user models.Auth
	err := r.db.
		Joins("JOIN status_users ON status_users.id = auths.status_user_id").
		Preload("Role").
		Preload("StatusUser").
		Where("auths.id = ? AND auths.email_confirmed = ? AND status_users.name = ?", userId, true, StatusEnabled).
		First(&user).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	return &user, nil
}

func (r *PostgresRepository) Register(user *models.Auth) error {
	return helper.TranslateDBError(r.db.Create(user).Error)
}

func (r *PostgresRepository) UpdateEmailConfirm(userId uint64) error {
	return helper.TranslateDBError(
		r.db.Model(&models.Auth{}).Where("id = ?", userId).Update("email_confirmed", true).Error,
	)
}

func (r *PostgresRepository) UpdatePassword(userId uint64, newPassword string) error {
	return helper.TranslateDBError(
		r.db.Model(&models.Auth{}).Where("id = ?", userId).Update("password_hash", newPassword).Error,
	)
}

func (r *PostgresRepository) SetTwoFactor(userId uint64, enabled bool, secret string) error {
	updates := map[string]any{
		"two_factor_enabled": enabled,
		"two_factor_secret":  "",
	}

	if enabled {
		updates["two_factor_secret"] = secret
	}

	return helper.TranslateDBError(
		r.db.Model(&models.Auth{}).Where("id = ?", userId).Updates(updates).Error,
	)
}

func (r *PostgresRepository) ChangeStatus(id uint64, statusUserID uint64) error {
	return helper.TranslateDBError(
		r.db.Model(&models.Auth{}).Where("id = ?", id).Update("status_user_id", statusUserID).Error,
	)
}

func (r *PostgresRepository) DeleteByID(id uint64) error {
	return helper.TranslateDBError(
		r.db.Where("id = ?", id).Delete(&models.Auth{}).Error,
	)
}

func (r *PostgresRepository) CreateLoginLog(ctx context.Context, entry *models.LoginLog) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(entry).Error)
}

func (r *PostgresRepository) UpdateEmail(id uint64, email string) error {
	result := r.db.Model(&models.Auth{}).Where("id = ?", id).Updates(map[string]any{
		"email":           email,
		"email_confirmed": false,
	})

	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no auth found with id %d", id)
	}

	return nil
}
