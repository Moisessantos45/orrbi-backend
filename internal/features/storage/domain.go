package storage

import (
	"context"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
)

var (
	ErrFileNotFound     = errorsx.NotFound("Archivo no encontrado")
	ErrInvalidFile      = errorsx.BadRequest("Archivo inválido")
	ErrFileIsPrivate    = errorsx.Forbidden("El archivo es privado")
	ErrUnauthorizedFile = errorsx.Forbidden("No autorizado para acceder a este archivo")
	ErrFileInUse        = errorsx.Conflict("El archivo no puede eliminarse porque está asociado a una o más postulaciones")
)

type FileInfoBasic struct {
	FileID       string `json:"file_id" gorm:"column:file_id"`
	PermissionID uint64 `json:"permission_id" gorm:"column:permission_id"`
	Url          string `json:"url"`
}

type FileDeleteInfo struct {
	ID       uint64 `gorm:"column:id"`
	AuthorID uint64 `gorm:"column:author_id"`
	Path     string `gorm:"column:path"`
}

type PaginatedFiles struct {
	Data     []models.File     `json:"data"`
	Paginate models.Pagination `json:"paginate"`
}

type Repository interface {
	WithTransaction(fn func(repo *PostgresRepository) error) error
	GetBySlug(ctx context.Context, slug string) (*models.File, error)
	GetDeleteInfoBySlug(ctx context.Context, slug string) (*FileDeleteInfo, error)
	CanAccessPrivateFile(ctx context.Context, authID uint64, fileID uint64, authorID uint64) (bool, error)
	IsFileReferencedInPostulations(ctx context.Context, fileID uint64) (bool, error)
	Delete(ctx context.Context, slug string) error
}

type Service interface {
	GetBySlug(ctx context.Context, slug string) (*models.File, error)
	GetBySlugPublic(ctx context.Context, slug string) (*models.File, error)
	GetBySlugPrivate(ctx context.Context, authID uint64, slug string) (*models.File, error)
	Delete(ctx context.Context, authID uint64, slug string) error
}
