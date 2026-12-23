package company

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/utils"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type UseCase struct {
	repo Repository
	rd   *redis.Client
}

func NewUseCase(repo Repository, rd *redis.Client) Service {
	return &UseCase{
		repo: repo,
		rd:   rd,
	}
}

func invalidateCompanyCache(ctx context.Context, rd *redis.Client, authID uint64) {
	if rd == nil {
		return
	}
	cacheKey := fmt.Sprintf("%s%d", cacheKeyCompanyProfilePrefix, authID)
	_ = rd.Del(ctx, cacheKey).Err()
}

func (uc *UseCase) GetMyCompany(ctx context.Context, authID uint64) (*CompanyDetailResponse, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	cacheKey := fmt.Sprintf("%s%d", cacheKeyCompanyProfilePrefix, authID)
	if uc.rd != nil {
		cached, err := uc.rd.Get(ctx, cacheKey).Result()
		if err == nil && cached != "" {
			var detail CompanyDetailResponse
			if err := json.Unmarshal([]byte(cached), &detail); err == nil {
				return &detail, nil
			}
		}
	}

	detail, err := uc.repo.GetByMemberAuthID(ctx, authID)
	if err != nil {
		return nil, err
	}
	if detail == nil {
		return nil, errorsx.NotFound("Perfil de empresa no encontrado")
	}

	if detail.LogoSlug != "" {
		detail.LogoURL = utils.BuildEvidenceURL(detail.LogoSlug)
	}

	if uc.rd != nil {
		go func(key string, payload *CompanyDetailResponse) {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("Recovered in company cache goroutine: %v", r)
				}
			}()

			ctxTimeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			raw, err := json.Marshal(payload)
			if err == nil {
				_ = uc.rd.Set(ctxTimeout, key, raw, 10*time.Minute).Err()
			}
		}(cacheKey, detail)
	}

	return detail, nil
}

func (uc *UseCase) GetMyMembers(ctx context.Context, authID uint64) ([]CompanyMemberDetail, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	companyID, err := uc.repo.GetCompanyIDByMemberAuthID(ctx, authID)
	if err != nil {
		return nil, err
	}
	if companyID == 0 {
		return nil, errorsx.NotFound("Perfil de empresa no encontrado")
	}

	return uc.repo.GetMembersByCompanyID(ctx, companyID)
}

func (uc *UseCase) CompleteProfile(ctx context.Context, authID uint64, input CompleteCompanyInput) (*CompanyDetailResponse, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	roleName, err := uc.repo.GetAuthRoleByID(ctx, authID)
	if err != nil {
		return nil, err
	}
	if roleName == "" {
		return nil, errorsx.NotFound("Usuario no encontrado")
	}
	if strings.ToLower(strings.TrimSpace(roleName)) != CompanyRoleName {
		return nil, errorsx.Forbidden("El rol de esta cuenta no corresponde a una empresa")
	}

	existingCompanyID, err := uc.repo.GetCompanyIDByMemberAuthID(ctx, authID)
	if err != nil {
		return nil, err
	}
	if existingCompanyID != 0 {
		return nil, errorsx.Conflict("El perfil de empresa ya fue completado")
	}

	pendingStatusID, err := uc.repo.GetStatusIDByName(ctx, StatusCompanyPending)
	if err != nil {
		return nil, errorsx.Internal("No se pudo resolver el estatus inicial de la empresa", err)
	}
	if pendingStatusID == 0 {
		return nil, errorsx.Internal("Estatus inicial de empresa no configurado", nil)
	}

	companyEntity, err := NewCompany(authID, pendingStatusID, input)
	if err != nil {
		return nil, err
	}

	err = uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.CreateCompany(ctx, companyEntity); err != nil {
			return err
		}

		member, err := NewCompanyMember(companyEntity.ID, authID, MemberRoleOwner)
		if err != nil {
			return err
		}

		if err := txRepo.CreateMember(ctx, member); err != nil {
			return err
		}

		if err := txRepo.SetFullProfile(ctx, authID, true); err != nil {
			return errorsx.Internal("Error al marcar el perfil como completado", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	invalidateCompanyCache(ctx, uc.rd, authID)

	return uc.GetMyCompany(ctx, authID)
}

func (uc *UseCase) UpdateProfile(ctx context.Context, authID uint64, input UpdateCompanyInput) error {
	if authID == 0 {
		return errorsx.BadRequest("ID de autenticación inválido")
	}

	updateData := BuildCompanyUpdateData(input)
	if len(updateData) == 0 {
		return errorsx.BadRequest("No se enviaron campos para actualizar")
	}

	companyID, err := uc.repo.GetCompanyIDByMemberAuthID(ctx, authID)
	if err != nil {
		return err
	}
	if companyID == 0 {
		return errorsx.NotFound("Perfil de empresa no encontrado")
	}

	if err := uc.repo.UpdateCompany(ctx, companyID, updateData); err != nil {
		return err
	}

	invalidateCompanyCache(ctx, uc.rd, authID)

	return nil
}

func (uc *UseCase) UploadLogo(ctx context.Context, authID uint64, slug string, path string, mimeType string, size int64) error {
	companyID, err := uc.repo.GetCompanyIDByMemberAuthID(ctx, authID)
	if err != nil {
		return err
	}
	if companyID == 0 {
		return errorsx.NotFound("Perfil de empresa no encontrado")
	}

	optimizedPath, optimizedSize, optErr := utils.OptimizeImage(path)
	if optErr == nil && optimizedPath != "" {
		path = optimizedPath
		size = optimizedSize
		mimeType = "image/jpeg"
	}

	file, err := NewFile(authID, slug, path, mimeType, size)
	if err != nil {
		return err
	}

	err = uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.CreateFile(ctx, file); err != nil {
			return err
		}

		return txRepo.UpdateLogoID(ctx, companyID, file.ID)
	})
	if err != nil {
		return err
	}

	invalidateCompanyCache(ctx, uc.rd, authID)

	return nil
}
