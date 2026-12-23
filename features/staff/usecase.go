package staff

import (
	"context"
	"encoding/json"
	"errors"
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

func invalidateStaffCache(ctx context.Context, rd *redis.Client, authID uint64) {
	if rd == nil {
		return
	}
	_ = rd.Del(ctx, fmt.Sprintf("%s%d", cacheKeyStaffProfilePrefix, authID)).Err()
}

func (uc *UseCase) RegisterStaff(ctx context.Context, actorAuthID uint64, input RegisterStaffInput) (*StaffDetailResponse, error) {
	if actorAuthID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return nil, err
	}
	if !IsStaffManagerRole(actorRole) {
		return nil, errorsx.Forbidden("Solo administradores o managers pueden registrar personal interno")
	}

	targetRole := strings.ToLower(strings.TrimSpace(input.Role))
	if !IsInternalAssignableRole(targetRole) {
		return nil, errorsx.BadRequest("Rol interno inválido; permitidos: admin, manager, coordinator")
	}

	normalizedEmail, err := ValidateEmailAndPassword(input.Email, input.Password)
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

	roleID, err := uc.repo.GetRoleIDByName(ctx, targetRole)
	if err != nil {
		return nil, errorsx.Internal("No se pudo resolver el rol seleccionado", err)
	}
	if roleID == 0 {
		return nil, errorsx.BadRequest("Rol no encontrado")
	}

	statusID, err := uc.repo.GetStatusUserIDByName(ctx, StatusUserEnabled)
	if err != nil || statusID == 0 {
		return nil, errorsx.Internal("Estatus inicial de usuario no configurado", err)
	}

	hashedPassword, err := utils.HashPassword(input.Password)
	if err != nil {
		return nil, errorsx.Internal("No se pudo procesar la contraseña", err)
	}

	authEntity, err := NewStaffAuth(normalizedEmail, hashedPassword, roleID, statusID)
	if err != nil {
		return nil, err
	}

	err = uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.CreateAuth(ctx, authEntity); err != nil {
			if errors.Is(err, errorsx.ErrAlreadyExists) {
				return errorsx.Conflict("El correo electrónico ya se encuentra registrado")
			}
			return err
		}

		profile, err := NewStaffProfile(authEntity.ID, input)
		if err != nil {
			return err
		}

		return txRepo.CreateStaffProfile(ctx, profile)
	})
	if err != nil {
		return nil, err
	}

	return uc.GetByAuthID(ctx, authEntity.ID)
}

func (uc *UseCase) ListStaff(ctx context.Context, actorAuthID uint64) ([]StaffDetailResponse, error) {
	if actorAuthID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return nil, err
	}
	if !IsStaffManagerRole(actorRole) {
		return nil, errorsx.Forbidden("Solo administradores o managers pueden listar el personal interno")
	}

	items, err := uc.repo.ListStaff(ctx)
	if err != nil {
		return nil, err
	}

	for i := range items {
		if items[i].AvatarSlug != "" {
			items[i].AvatarURL = utils.BuildEvidenceURL(items[i].AvatarSlug)
		}
	}

	return items, nil
}

func (uc *UseCase) GetByAuthID(ctx context.Context, authID uint64) (*StaffDetailResponse, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	cacheKey := fmt.Sprintf("%s%d", cacheKeyStaffProfilePrefix, authID)
	if uc.rd != nil {
		cached, err := uc.rd.Get(ctx, cacheKey).Result()
		if err == nil && cached != "" {
			var detail StaffDetailResponse
			if err := json.Unmarshal([]byte(cached), &detail); err == nil {
				return &detail, nil
			}
		}
	}

	detail, err := uc.repo.GetByAuthID(ctx, authID)
	if err != nil {
		return nil, err
	}
	if detail == nil {
		return nil, errorsx.NotFound("Perfil de staff no encontrado")
	}

	if detail.AvatarSlug != "" {
		detail.AvatarURL = utils.BuildEvidenceURL(detail.AvatarSlug)
	}

	if uc.rd != nil {
		go func(key string, payload *StaffDetailResponse) {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("Recovered in staff cache goroutine: %v", r)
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

func (uc *UseCase) UpdateMyProfile(ctx context.Context, authID uint64, input UpdateStaffProfileInput) error {
	if authID == 0 {
		return errorsx.BadRequest("ID de autenticación inválido")
	}

	updateData := BuildStaffUpdateData(input)
	if len(updateData) == 0 {
		return errorsx.BadRequest("No se enviaron campos para actualizar")
	}

	if err := uc.repo.UpdateStaffProfile(ctx, authID, updateData); err != nil {
		return err
	}

	invalidateStaffCache(ctx, uc.rd, authID)
	return nil
}

func (uc *UseCase) UploadAvatar(ctx context.Context, authID uint64, slug string, path string, mimeType string, size int64) error {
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

		return txRepo.UpdateAvatarID(ctx, authID, file.ID)
	})
	if err != nil {
		return err
	}

	invalidateStaffCache(ctx, uc.rd, authID)
	return nil
}

func (uc *UseCase) UpdateUserStatus(ctx context.Context, actorAuthID uint64, targetAuthID uint64, statusName string) error {
	if actorAuthID == 0 || targetAuthID == 0 {
		return errorsx.BadRequest("ID de usuario inválido")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return err
	}
	if !IsStaffManagerRole(actorRole) {
		return errorsx.Forbidden("Solo administradores o managers pueden cambiar el estatus de usuarios")
	}

	normalizedStatus := strings.ToLower(strings.TrimSpace(statusName))
	statusID, err := uc.repo.GetStatusUserIDByName(ctx, normalizedStatus)
	if err != nil {
		return err
	}
	if statusID == 0 {
		return errorsx.BadRequest("Estatus de usuario inválido")
	}

	if err := uc.repo.UpdateUserStatus(ctx, targetAuthID, statusID); err != nil {
		return err
	}

	invalidateStaffCache(ctx, uc.rd, targetAuthID)
	return nil
}

func (uc *UseCase) RegisterCompany(ctx context.Context, actorAuthID uint64, input RegisterCompanyByStaffInput) (*RegisteredCompanyResponse, error) {
	if actorAuthID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return nil, err
	}
	if !IsAnyStaffRole(actorRole) {
		return nil, errorsx.Forbidden("No tienes permisos para registrar empresas")
	}

	normalizedEmail, err := ValidateEmailAndPassword(input.Email, input.Password)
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

	companyRoleID, err := uc.repo.GetRoleIDByName(ctx, RoleCompany)
	if err != nil || companyRoleID == 0 {
		return nil, errorsx.Internal("Rol de empresa no configurado", err)
	}

	userStatusID, err := uc.repo.GetStatusUserIDByName(ctx, StatusUserEnabled)
	if err != nil || userStatusID == 0 {
		return nil, errorsx.Internal("Estatus inicial de usuario no configurado", err)
	}

	approvedStatusID, err := uc.repo.GetStatusCompanyIDByName(ctx, StatusCompanyApproved)
	if err != nil || approvedStatusID == 0 {
		return nil, errorsx.Internal("Estatus de aprobación de empresa no configurado", err)
	}

	hashedPassword, err := utils.HashPassword(input.Password)
	if err != nil {
		return nil, errorsx.Internal("No se pudo procesar la contraseña", err)
	}

	companyAuth, err := NewCompanyAuth(normalizedEmail, hashedPassword, companyRoleID, userStatusID)
	if err != nil {
		return nil, err
	}

	var createdCompanyID uint64
	var commercialName string
	var legalName string

	err = uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.CreateAuth(ctx, companyAuth); err != nil {
			if errors.Is(err, errorsx.ErrAlreadyExists) {
				return errorsx.Conflict("El correo electrónico ya se encuentra registrado")
			}
			return err
		}

		companyEntity, err := NewAdminCompany(companyAuth.ID, actorAuthID, approvedStatusID, input)
		if err != nil {
			return err
		}

		if err := txRepo.CreateCompany(ctx, companyEntity); err != nil {
			return err
		}

		member, err := NewCompanyMember(companyEntity.ID, companyAuth.ID, MemberRoleOwner)
		if err != nil {
			return err
		}

		if err := txRepo.CreateCompanyMember(ctx, member); err != nil {
			return err
		}

		comment := strings.TrimSpace(input.ApprovalComment)
		if comment == "" {
			comment = "Empresa registrada y aprobada por personal universitario"
		}

		approvalLog, err := NewCompanyApprovalLog(companyEntity.ID, approvedStatusID, actorAuthID, comment)
		if err != nil {
			return err
		}

		if err := txRepo.CreateCompanyApprovalLog(ctx, approvalLog); err != nil {
			return err
		}

		createdCompanyID = companyEntity.ID
		commercialName = companyEntity.CommercialName
		legalName = companyEntity.LegalName

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &RegisteredCompanyResponse{
		CompanyID:      createdCompanyID,
		AuthID:         companyAuth.ID,
		Email:          companyAuth.Email,
		CommercialName: commercialName,
		LegalName:      legalName,
		Status:         StatusCompanyApproved,
	}, nil
}
