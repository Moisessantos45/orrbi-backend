package storage

import (
	"context"
	"orrbi/internal/models"

	"errors"
	"orrbi/internal/shared/helper"

	"gorm.io/gorm"
)

type PostgresRepository struct {
	db *gorm.DB
}

func NewPostgresRepository(db *gorm.DB) Repository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) WithTransaction(fn func(repo *PostgresRepository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		txRepo := &PostgresRepository{db: tx}
		return fn(txRepo)
	})
}

func (r *PostgresRepository) GetBySlug(ctx context.Context, slug string) (*models.File, error) {
	var file models.File

	err := r.db.WithContext(ctx).
		Where("slug = ?", slug).
		First(&file).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	return &file, nil
}

func (r *PostgresRepository) GetDeleteInfoBySlug(ctx context.Context, slug string) (*FileDeleteInfo, error) {
	var file FileDeleteInfo

	err := r.db.WithContext(ctx).
		Model(&models.File{}).
		Select("id, author_id, path").
		Where("slug = ?", slug).
		Take(&file).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	return &file, nil
}

func (r *PostgresRepository) CanAccessPrivateFile(ctx context.Context, authID uint64, fileID uint64, authorID uint64) (bool, error) {
	if authID == 0 || fileID == 0 {
		return false, nil
	}
	if authID == authorID {
		return true, nil
	}

	var allowed bool
	err := r.db.WithContext(ctx).Raw(`
		SELECT (
			EXISTS (
				SELECT 1
				FROM auths a
				INNER JOIN roles r ON r.id = a.role_id
				INNER JOIN status_users su ON su.id = a.status_user_id
				WHERE a.id = ?
					AND a.deleted_at IS NULL
					AND su.name = 'habilitado'
					AND r.name IN ('admin', 'manager', 'coordinator')
			)
			OR EXISTS (
				SELECT 1
				FROM company_members cm
				INNER JOIN companies c ON c.id = cm.company_id
				INNER JOIN status_companies sc ON sc.id = c.status_company_id
				INNER JOIN job_offers jo ON jo.company_id = c.id
				INNER JOIN postulations p ON p.job_offer_id = jo.id
				WHERE cm.auth_id = ?
					AND cm.active = true
					AND sc.name = 'aprobada'
					AND p.curriculum_vitae_id = ?
			)
		)
	`, authID, authID, fileID).Scan(&allowed).Error
	if err != nil {
		return false, helper.TranslateDBError(err)
	}

	return allowed, nil
}

func (r *PostgresRepository) IsFileReferencedInPostulations(ctx context.Context, fileID uint64) (bool, error) {
	if fileID == 0 {
		return false, nil
	}

	var referenced bool
	err := r.db.WithContext(ctx).Raw(`
		SELECT EXISTS (
			SELECT 1
			FROM postulations
			WHERE curriculum_vitae_id = ?
		)
	`, fileID).Scan(&referenced).Error
	if err != nil {
		return false, helper.TranslateDBError(err)
	}

	return referenced, nil
}

func (r *PostgresRepository) Create(ctx context.Context, file *models.File) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(file).Error)
}

func (r *PostgresRepository) Delete(ctx context.Context, slug string) error {
	result := r.db.WithContext(ctx).Where("slug = ?", slug).Delete(&models.File{})
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrFileNotFound
	}
	return nil
}
