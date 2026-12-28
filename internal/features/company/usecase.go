package company

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"orrbi/internal/models"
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

func (uc *UseCase) invalidateAllCompanyMembersCache(ctx context.Context, companyID uint64) {
	if uc.rd == nil {
		return
	}
	ids, err := uc.repo.GetCompanyMemberAuthIDs(ctx, companyID)
	if err != nil {
		return
	}
	for _, id := range ids {
		invalidateCompanyCache(ctx, uc.rd, id)
	}
}

func (uc *UseCase) requireOwnerAccess(ctx context.Context, authID uint64) (uint64, error) {
	access, err := uc.repo.GetMemberAccessByAuthID(ctx, authID)
	if err != nil {
		return 0, err
	}
	if access == nil {
		return 0, errorsx.NotFound("Perfil de empresa no encontrado")
	}
	if strings.ToLower(strings.TrimSpace(access.Role)) != MemberRoleOwner {
		return 0, errorsx.Forbidden("Solo el propietario de la empresa puede realizar esta acción")
	}
	return access.CompanyID, nil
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

func (uc *UseCase) GetMyApprovalLogs(ctx context.Context, authID uint64, page int, pageSize int) (*PaginatedApprovalLogs, error) {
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

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	items, total, err := uc.repo.ListApprovalLogs(ctx, companyID, offset, pageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	return &PaginatedApprovalLogs{
		Data: items,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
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

	if email, err := uc.repo.GetAuthEmailByID(ctx, authID); err != nil {
		return err
	} else if utils.IsDemoEmail(email) {
		return errorsx.Forbidden("Las cuentas de demostración no pueden modificar los datos de la empresa")
	}

	updateData := BuildCompanyUpdateData(input)
	if len(updateData) == 0 {
		return errorsx.BadRequest("No se enviaron campos para actualizar")
	}

	companyID, err := uc.requireOwnerAccess(ctx, authID)
	if err != nil {
		return err
	}

	if err := uc.repo.UpdateCompany(ctx, companyID, updateData); err != nil {
		return err
	}

	uc.invalidateAllCompanyMembersCache(ctx, companyID)

	return nil
}

func (uc *UseCase) UploadLogo(ctx context.Context, authID uint64, slug string, path string, mimeType string, size int64) error {
	if email, err := uc.repo.GetAuthEmailByID(ctx, authID); err != nil {
		return err
	} else if utils.IsDemoEmail(email) {
		return errorsx.Forbidden("Las cuentas de demostración no pueden modificar el logotipo")
	}

	companyID, err := uc.requireOwnerAccess(ctx, authID)
	if err != nil {
		return err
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

	uc.invalidateAllCompanyMembersCache(ctx, companyID)

	return nil
}

func (uc *UseCase) ResubmitForReview(ctx context.Context, authID uint64, input ResubmitCompanyInput) error {
	if authID == 0 {
		return errorsx.BadRequest("ID de autenticación inválido")
	}

	companyID, err := uc.requireOwnerAccess(ctx, authID)
	if err != nil {
		return err
	}

	currentStatusID, currentStatusName, err := uc.repo.GetCompanyStatusByID(ctx, companyID)
	if err != nil {
		return err
	}
	if currentStatusID == 0 {
		return errorsx.NotFound("Perfil de empresa no encontrado")
	}
	if strings.ToLower(strings.TrimSpace(currentStatusName)) != StatusCompanyCorrections {
		return errorsx.BadRequest("Solo las empresas en estatus de correcciones pueden reenviar a revisión")
	}

	pendingStatusID, err := uc.repo.GetStatusIDByName(ctx, StatusCompanyPending)
	if err != nil || pendingStatusID == 0 {
		return errorsx.Internal("Estatus pendiente de empresa no configurado", err)
	}

	comment := strings.TrimSpace(input.Comment)
	if comment == "" {
		comment = "Correcciones enviadas para nueva revisión"
	}

	err = uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.UpdateCompany(ctx, companyID, map[string]any{
			"status_company_id": pendingStatusID,
		}); err != nil {
			return err
		}

		fromID := currentStatusID
		logEntry, err := NewApprovalLog(companyID, &fromID, pendingStatusID, authID, comment)
		if err != nil {
			return err
		}

		return txRepo.CreateApprovalLog(ctx, logEntry)
	})
	if err != nil {
		return err
	}

	uc.invalidateAllCompanyMembersCache(ctx, companyID)
	return nil
}

func (uc *UseCase) AddRecruiter(ctx context.Context, ownerAuthID uint64, input AddRecruiterInput) (*CompanyMemberDetail, error) {
	if ownerAuthID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	companyID, err := uc.requireOwnerAccess(ctx, ownerAuthID)
	if err != nil {
		return nil, err
	}

	normalizedEmail, err := ValidateRecruiterCredentials(input.Email, input.Password)
	if err != nil {
		return nil, err
	}

	exists, err := uc.repo.ExistsByEmail(ctx, normalizedEmail)
	if err != nil {
		return nil, errorsx.Internal("No se pudo validar el correo electrónico", err)
	}
	if exists {
		return nil, errorsx.Conflict("El correo electrónico ya se encuentra registrado")
	}

	companyRoleID, err := uc.repo.GetRoleIDByName(ctx, CompanyRoleName)
	if err != nil || companyRoleID == 0 {
		return nil, errorsx.Internal("Rol de empresa no configurado", err)
	}

	enabledStatusID, err := uc.repo.GetStatusUserIDByName(ctx, StatusUserEnabled)
	if err != nil || enabledStatusID == 0 {
		return nil, errorsx.Internal("Estatus inicial de usuario no configurado", err)
	}

	hashedPassword, err := utils.HashPassword(input.Password)
	if err != nil {
		return nil, errorsx.Internal("No se pudo procesar la contraseña", err)
	}

	recruiterAuth, err := NewRecruiterAuth(normalizedEmail, hashedPassword, companyRoleID, enabledStatusID)
	if err != nil {
		return nil, err
	}

	var createdMemberID uint64
	var createdAt time.Time

	err = uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.CreateAuth(ctx, recruiterAuth); err != nil {
			if errors.Is(err, errorsx.ErrAlreadyExists) {
				return errorsx.Conflict("El correo electrónico ya se encuentra registrado")
			}
			return err
		}

		member, err := NewCompanyMember(companyID, recruiterAuth.ID, MemberRoleRecruiter)
		if err != nil {
			return err
		}

		if err := txRepo.CreateMember(ctx, member); err != nil {
			return err
		}

		createdMemberID = member.ID
		createdAt = member.CreatedAt
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &CompanyMemberDetail{
		ID:        createdMemberID,
		CompanyID: companyID,
		AuthID:    recruiterAuth.ID,
		Email:     recruiterAuth.Email,
		Role:      MemberRoleRecruiter,
		Active:    true,
		CreatedAt: createdAt,
	}, nil
}

func (uc *UseCase) SetMemberActive(ctx context.Context, ownerAuthID uint64, memberID uint64, active bool) error {
	if ownerAuthID == 0 || memberID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	companyID, err := uc.requireOwnerAccess(ctx, ownerAuthID)
	if err != nil {
		return err
	}

	targetAuthID, err := uc.repo.GetMemberAuthIDByID(ctx, companyID, memberID)
	if err != nil {
		return err
	}
	if targetAuthID == 0 {
		return errorsx.NotFound("Miembro de empresa no encontrado")
	}
	if targetAuthID == ownerAuthID {
		return errorsx.BadRequest("No puedes cambiar el estatus de tu propia cuenta de propietario")
	}

	if err := uc.repo.SetMemberActive(ctx, companyID, memberID, active); err != nil {
		return err
	}

	invalidateCompanyCache(ctx, uc.rd, targetAuthID)
	return nil
}
