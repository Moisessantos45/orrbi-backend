package staff

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/templates"
	"orrbi/internal/shared/utils"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type UseCase struct {
	repo     Repository
	rd       *redis.Client
	mk       *utils.PasetoMaker
	host     string
	embedder EmbeddingEnqueuer
}

func NewUseCase(repo Repository, rd *redis.Client, mk *utils.PasetoMaker, host string, embedder EmbeddingEnqueuer) Service {
	return &UseCase{
		repo:     repo,
		rd:       rd,
		mk:       mk,
		host:     strings.TrimRight(strings.TrimSpace(host), "/"),
		embedder: embedder,
	}
}

func invalidateStaffCache(ctx context.Context, rd *redis.Client, authID uint64) {
	if rd == nil {
		return
	}
	_ = rd.Del(ctx, fmt.Sprintf("%s%d", cacheKeyStaffProfilePrefix, authID)).Err()
}

func revokeUserSessions(ctx context.Context, rd *redis.Client, authID uint64) {
	if rd == nil {
		return
	}
	sessionKeys := []string{
		fmt.Sprintf("user_session:web:%d", authID),
		fmt.Sprintf("user_session:mobile:%d", authID),
		fmt.Sprintf("user_session:%d", authID),
	}
	for _, k := range sessionKeys {
		if sid, err := rd.Get(ctx, k).Result(); err == nil && sid != "" {
			_ = rd.Del(ctx, fmt.Sprintf("session:%s", sid)).Err()
		}
		_ = rd.Del(ctx, k).Err()
	}
	_ = rd.Del(ctx,
		fmt.Sprintf("%s%d", cacheKeyStaffProfilePrefix, authID),
		fmt.Sprintf("candidate_profile_%d", authID),
		fmt.Sprintf("company_profile_%d", authID),
		fmt.Sprintf("auth_role:%d", authID),
	).Err()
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
	if !CanAssignInternalRole(actorRole, targetRole) {
		return nil, errorsx.Forbidden("No tienes nivel de acceso suficiente para registrar un usuario con ese rol")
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

	if existing, err := uc.repo.GetByAuthID(ctx, authID); err != nil {
		return err
	} else if existing != nil && utils.IsDemoEmail(existing.Email) {
		return errorsx.Forbidden("Las cuentas de demostración no pueden modificar sus datos de perfil")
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
	if existing, err := uc.repo.GetByAuthID(ctx, authID); err != nil {
		return err
	} else if existing != nil && utils.IsDemoEmail(existing.Email) {
		return errorsx.Forbidden("Las cuentas de demostración no pueden modificar su avatar")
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

		return txRepo.UpdateAvatarID(ctx, authID, file.ID)
	})
	if err != nil {
		return err
	}

	invalidateStaffCache(ctx, uc.rd, authID)
	return nil
}

func (uc *UseCase) rejectIfDemoStaffActor(ctx context.Context, actorAuthID uint64, actorRole string) error {
	if strings.EqualFold(strings.TrimSpace(actorRole), RoleAdmin) {
		return nil
	}
	actorEmail, err := uc.repo.GetAuthEmailByID(ctx, actorAuthID)
	if err != nil {
		return err
	}
	if utils.IsDemoEmail(actorEmail) {
		return errorsx.Forbidden("Las cuentas de demostración no pueden realizar acciones administrativas")
	}
	return nil
}

func (uc *UseCase) checkDemoCompanyAccess(ctx context.Context, actorAuthID uint64, actorRole string, companyID uint64) error {
	if err := uc.rejectIfDemoStaffActor(ctx, actorAuthID, actorRole); err != nil {
		return err
	}
	if strings.EqualFold(strings.TrimSpace(actorRole), RoleAdmin) {
		return nil
	}
	emails, err := uc.repo.GetCompanyMemberEmails(ctx, companyID)
	if err != nil {
		return err
	}
	for _, email := range emails {
		if utils.IsDemoEmail(email) {
			return errorsx.Forbidden("Solo un administrador puede modificar empresas de demostración")
		}
	}
	return nil
}

func (uc *UseCase) authorizeTargetUserManagement(ctx context.Context, actorAuthID uint64, targetAuthID uint64) error {
	if actorAuthID == 0 || targetAuthID == 0 {
		return errorsx.BadRequest("ID de usuario inválido")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return err
	}
	if !IsAnyStaffRole(actorRole) {
		return errorsx.Forbidden("No tienes permisos para administrar cuentas de usuario")
	}
	if err := uc.rejectIfDemoStaffActor(ctx, actorAuthID, actorRole); err != nil {
		return err
	}

	targetRole, err := uc.repo.GetAuthRoleByID(ctx, targetAuthID)
	if err != nil {
		return err
	}
	if targetRole == "" {
		return errorsx.NotFound("Usuario no encontrado")
	}

	if !CanManageUserAccount(actorRole, targetRole) {
		return errorsx.Forbidden("No tienes nivel de acceso suficiente para modificar esta cuenta")
	}

	if !strings.EqualFold(strings.TrimSpace(actorRole), RoleAdmin) {
		targetEmail, err := uc.repo.GetAuthEmailByID(ctx, targetAuthID)
		if err != nil {
			return err
		}
		if utils.IsDemoEmail(targetEmail) {
			return errorsx.Forbidden("Solo un administrador puede modificar cuentas de demostración")
		}
	}

	return nil
}

func (uc *UseCase) UpdateUserStatus(ctx context.Context, actorAuthID uint64, targetAuthID uint64, statusName string) error {
	if err := uc.authorizeTargetUserManagement(ctx, actorAuthID, targetAuthID); err != nil {
		return err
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

	if normalizedStatus != "habilitado" {
		revokeUserSessions(ctx, uc.rd, targetAuthID)
	} else {
		invalidateStaffCache(ctx, uc.rd, targetAuthID)
		if uc.rd != nil {
			_ = uc.rd.Del(ctx, fmt.Sprintf("auth_role:%d", targetAuthID)).Err()
		}
	}
	return nil
}

func (uc *UseCase) UpdateUserPassword(ctx context.Context, actorAuthID uint64, targetAuthID uint64, input AdminUpdatePasswordInput) error {
	if err := uc.authorizeTargetUserManagement(ctx, actorAuthID, targetAuthID); err != nil {
		return err
	}

	if err := ValidatePassword(input.NewPassword); err != nil {
		return err
	}

	hashed, err := utils.HashPassword(input.NewPassword)
	if err != nil {
		return errorsx.Internal("No se pudo procesar la nueva contraseña", err)
	}

	if err := uc.repo.UpdateUserPassword(ctx, targetAuthID, hashed); err != nil {
		return err
	}

	revokeUserSessions(ctx, uc.rd, targetAuthID)
	return nil
}

func (uc *UseCase) sendAccountConfirmationEmail(ctx context.Context, authID uint64, email string, subject string) error {
	if uc.mk == nil || uc.rd == nil {
		return errorsx.Internal("Servicio de verificación de correo no configurado", nil)
	}

	token, err := uc.mk.NewTokenWithPurpose(fmt.Sprintf("%d", authID), "", utils.TokenPurposeConfirmAccount, confirmEmailTokenTTL)
	if err != nil {
		return errorsx.Internal("No se pudo generar el token de confirmación", err)
	}

	confirmKey := fmt.Sprintf("%s:%d", templates.CONFIRM_ACCOUNT_PATH, authID)
	if err := uc.rd.Set(ctx, confirmKey, token, confirmEmailTokenTTL).Err(); err != nil {
		return errorsx.Internal("No se pudo almacenar el token de confirmación", err)
	}

	renderer, err := templates.NewEmailRenderer()
	if err != nil {
		return errorsx.Internal("No se pudo preparar la plantilla de correo", err)
	}

	host := uc.host
	if host == "" {
		host = "http://localhost:3000"
	}

	htmlContent, err := renderer.RenderConfirmAccount(templates.ConfirmAccountData{
		Name:        email,
		ConfirmLink: fmt.Sprintf("%s/%s/%s", host, templates.CONFIRM_ACCOUNT_PATH, token),
	})
	if err != nil {
		return errorsx.Internal("No se pudo renderizar el correo de confirmación", err)
	}

	if err := utils.EnqueueEmail([]string{email}, subject, htmlContent); err != nil {
		return errorsx.Internal("No se pudo enviar el correo de confirmación", err)
	}

	return nil
}

func (uc *UseCase) UpdateUserEmail(ctx context.Context, actorAuthID uint64, targetAuthID uint64, input AdminUpdateEmailInput) error {
	if err := uc.authorizeTargetUserManagement(ctx, actorAuthID, targetAuthID); err != nil {
		return err
	}

	normalizedEmail, err := ValidateEmail(input.NewEmail)
	if err != nil {
		return err
	}

	exists, err := uc.repo.ExistsByEmail(ctx, normalizedEmail)
	if err != nil {
		return errorsx.Internal("No se pudo validar el correo electrónico", err)
	}
	if exists {
		return errorsx.Conflict("El correo electrónico ya se encuentra registrado")
	}

	if err := uc.repo.UpdateUserEmailUnconfirmed(ctx, targetAuthID, normalizedEmail); err != nil {
		if errors.Is(err, errorsx.ErrAlreadyExists) {
			return errorsx.Conflict("El correo electrónico ya se encuentra registrado")
		}
		return err
	}

	revokeUserSessions(ctx, uc.rd, targetAuthID)
	return uc.sendAccountConfirmationEmail(ctx, targetAuthID, normalizedEmail, "Confirmación de nuevo correo electrónico")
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

	if err := uc.sendAccountConfirmationEmail(ctx, companyAuth.ID, companyAuth.Email, "Confirmación de cuenta de empresa — Orrbi"); err != nil {
		log.Printf("error enviando correo de confirmación a empresa %d: %v", createdCompanyID, err)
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

func (uc *UseCase) UpdateCompany(ctx context.Context, actorAuthID uint64, companyID uint64, input UpdateCompanyByStaffInput) error {
	if actorAuthID == 0 || companyID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return err
	}
	if !IsAnyStaffRole(actorRole) {
		return errorsx.Forbidden("No tienes permisos para actualizar empresas")
	}
	if err := uc.checkDemoCompanyAccess(ctx, actorAuthID, actorRole, companyID); err != nil {
		return err
	}

	data := BuildCompanyUpdateData(input)
	if len(data) == 0 {
		return errorsx.BadRequest("No se enviaron campos para actualizar")
	}

	if err := uc.repo.UpdateCompany(ctx, companyID, data); err != nil {
		return err
	}

	if uc.rd != nil {
		if memberIDs, err := uc.repo.GetCompanyMemberAuthIDs(ctx, companyID); err == nil {
			for _, mid := range memberIDs {
				_ = uc.rd.Del(ctx, fmt.Sprintf("company_profile_%d", mid)).Err()
			}
		}
	}

	return nil
}

func (uc *UseCase) ListCompanies(ctx context.Context, actorAuthID uint64, statusID uint64, search string, page int, pageSize int) (*PaginatedCompanies, error) {
	if actorAuthID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return nil, err
	}
	if !IsAnyStaffRole(actorRole) {
		return nil, errorsx.Forbidden("No tienes permisos para listar empresas")
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	items, total, err := uc.repo.ListCompanies(ctx, statusID, search, offset, pageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	for i := range items {
		if items[i].LogoSlug != "" {
			items[i].LogoURL = utils.BuildEvidenceURL(items[i].LogoSlug)
		}
	}

	return &PaginatedCompanies{
		Data: items,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (uc *UseCase) GetCompanyByID(ctx context.Context, actorAuthID uint64, companyID uint64) (*CompanyDetailResponse, error) {
	if actorAuthID == 0 || companyID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return nil, err
	}
	if !IsAnyStaffRole(actorRole) {
		return nil, errorsx.Forbidden("No tienes permisos para consultar empresas")
	}

	detail, err := uc.repo.GetCompanyByID(ctx, companyID)
	if err != nil {
		return nil, err
	}
	if detail == nil {
		return nil, errorsx.NotFound("Empresa no encontrada")
	}

	if detail.LogoSlug != "" {
		detail.LogoURL = utils.BuildEvidenceURL(detail.LogoSlug)
	}

	return detail, nil
}

func (uc *UseCase) ReviewCompany(ctx context.Context, actorAuthID uint64, companyID uint64, input ReviewCompanyInput) error {
	if actorAuthID == 0 || companyID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return err
	}
	if !IsAnyStaffRole(actorRole) {
		return errorsx.Forbidden("No tienes permisos para revisar empresas")
	}
	if err := uc.checkDemoCompanyAccess(ctx, actorAuthID, actorRole, companyID); err != nil {
		return err
	}

	targetStatus := strings.ToLower(strings.TrimSpace(input.StatusName))
	if !IsReviewableCompanyStatus(targetStatus) {
		return errorsx.BadRequest("Estatus de revisión inválido; permitidos: en_revision, correcciones, aprobada, rechazada, suspendida")
	}

	comment := strings.TrimSpace(input.Comment)
	if RequiresReviewComment(targetStatus) && comment == "" {
		return errorsx.BadRequest("El comentario es obligatorio para correcciones, rechazo o suspensión")
	}

	currentStatusID, err := uc.repo.GetCompanyCurrentStatus(ctx, companyID)
	if err != nil {
		return err
	}
	if currentStatusID == 0 {
		return errorsx.NotFound("Empresa no encontrada")
	}

	toStatusID, err := uc.repo.GetStatusCompanyIDByName(ctx, targetStatus)
	if err != nil || toStatusID == 0 {
		return errorsx.BadRequest("Estatus de empresa no encontrado")
	}

	if currentStatusID == toStatusID {
		return errorsx.BadRequest("La empresa ya se encuentra en el estatus indicado")
	}

	err = uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.UpdateCompanyReview(ctx, companyID, toStatusID, actorAuthID, comment); err != nil {
			return err
		}

		fromID := currentStatusID
		logEntry, err := NewCompanyApprovalLogWithFrom(companyID, &fromID, toStatusID, actorAuthID, comment)
		if err != nil {
			return err
		}

		return txRepo.CreateCompanyApprovalLog(ctx, logEntry)
	})
	if err != nil {
		return err
	}

	if uc.rd != nil {
		memberAuthIDs, err := uc.repo.GetCompanyMemberAuthIDs(ctx, companyID)
		if err == nil {
			for _, memberAuthID := range memberAuthIDs {
				_ = uc.rd.Del(ctx, fmt.Sprintf("company_profile_%d", memberAuthID)).Err()
			}
		}
	}

	if email, name, err := uc.repo.GetCompanyNotificationContact(ctx, companyID); err == nil && email != "" {
		utils.NotifyStatusChange(email, "Actualización de estatus de tu empresa en Orrbi", templates.StatusNotificationData{
			Title:         "Revisión de empresa",
			RecipientName: name,
			Message:       "El equipo universitario ha actualizado el estatus de revisión de tu empresa.",
			StatusLabel:   targetStatus,
			Notes:         comment,
		})
	}

	return nil
}

func (uc *UseCase) ListCompanyApprovalLogs(ctx context.Context, actorAuthID uint64, companyID uint64, page int, pageSize int) (*PaginatedApprovalLogs, error) {
	if actorAuthID == 0 || companyID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return nil, err
	}
	if !IsAnyStaffRole(actorRole) {
		return nil, errorsx.Forbidden("No tienes permisos para ver el historial de aprobaciones")
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	items, total, err := uc.repo.ListCompanyApprovalLogs(ctx, companyID, offset, pageSize)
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

func (uc *UseCase) ListCandidates(ctx context.Context, actorAuthID uint64, candidateType string, statusID uint64, search string, page int, pageSize int) (*PaginatedCandidates, error) {
	if actorAuthID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return nil, err
	}
	if !IsAnyStaffRole(actorRole) {
		return nil, errorsx.Forbidden("No tienes permisos para listar candidatos")
	}

	normalizedType := strings.ToLower(strings.TrimSpace(candidateType))
	if normalizedType != "" && !IsCandidateRole(normalizedType) {
		return nil, errorsx.BadRequest("Tipo de candidato inválido; permitidos: student, graduate, external")
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	items, total, err := uc.repo.ListCandidates(ctx, normalizedType, statusID, search, offset, pageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	for i := range items {
		if items[i].AvatarSlug != "" {
			items[i].AvatarURL = utils.BuildEvidenceURL(items[i].AvatarSlug)
		}
	}

	return &PaginatedCandidates{
		Data: items,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (uc *UseCase) GetCandidateByAuthID(ctx context.Context, actorAuthID uint64, targetAuthID uint64) (*CandidateDetailResponse, error) {
	if actorAuthID == 0 || targetAuthID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return nil, err
	}
	if !IsAnyStaffRole(actorRole) {
		return nil, errorsx.Forbidden("No tienes permisos para ver el detalle de candidatos")
	}

	detail, err := uc.repo.GetCandidateByAuthID(ctx, targetAuthID)
	if err != nil {
		return nil, err
	}
	if detail == nil {
		return nil, errorsx.NotFound("Candidato no encontrado")
	}

	if !strings.EqualFold(strings.TrimSpace(actorRole), RoleAdmin) {
		actorEmail, err := uc.repo.GetAuthEmailByID(ctx, actorAuthID)
		if err != nil {
			return nil, err
		}
		if utils.IsDemoEmail(actorEmail) && !utils.IsDemoEmail(detail.Email) {
			return nil, errorsx.Forbidden("Las cuentas de demostración no pueden consultar datos personales de usuarios reales")
		}
	}

	if detail.AvatarSlug != "" {
		detail.AvatarURL = utils.BuildEvidenceURL(detail.AvatarSlug)
	}
	if detail.CurriculumVitaeSlug != "" {
		detail.CurriculumVitaeURL = utils.BuildPrivateStorageURL(detail.CurriculumVitaeSlug)
	}

	return detail, nil
}

func (uc *UseCase) ChangeCandidateType(ctx context.Context, actorAuthID uint64, targetAuthID uint64, input ChangeCandidateTypeInput) (*CandidateDetailResponse, error) {
	if actorAuthID == 0 || targetAuthID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return nil, err
	}
	if err := uc.rejectIfDemoStaffActor(ctx, actorAuthID, actorRole); err != nil {
		return nil, err
	}

	target, err := uc.repo.GetCandidateTypeTargetInfo(ctx, targetAuthID)
	if err != nil {
		return nil, err
	}
	if target == nil {
		return nil, errorsx.NotFound("Candidato no encontrado")
	}

	if err := CanModifyCandidateType(actorRole, target.RoleName, target.Email); err != nil {
		return nil, err
	}

	if !target.FullProfile || target.CandidateProfileID == 0 {
		return nil, errorsx.BadRequest("El candidato debe completar su perfil antes de cambiar su tipo de usuario")
	}

	targetType, graduationYear, semester, err := ValidateCandidateTypeTransition(target.CandidateType, target.HasAcademicProfile, input)
	if err != nil {
		return nil, err
	}

	targetRoleID, err := uc.repo.GetRoleIDByName(ctx, targetType)
	if err != nil || targetRoleID == 0 {
		return nil, errorsx.Internal("Rol de candidato no configurado", err)
	}

	logEntry, err := NewCandidateTypeLog(target.AuthID, target.CandidateType, targetType, actorAuthID, graduationYear, semester, input.Notes)
	if err != nil {
		return nil, err
	}

	err = uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.UpdateUserRole(ctx, target.AuthID, targetRoleID); err != nil {
			return err
		}

		if err := txRepo.UpdateCandidateType(ctx, target.CandidateProfileID, targetType); err != nil {
			return err
		}

		if targetType == RoleGraduate {
			if !target.HasAcademicProfile {
				academic, err := NewCandidateAcademicProfile(target.CandidateProfileID, input.Academic, graduationYear, nil)
				if err != nil {
					return err
				}
				if err := txRepo.CreateAcademicProfile(ctx, academic); err != nil {
					if errors.Is(err, errorsx.ErrAlreadyExists) {
						return errorsx.Conflict("La clave única académica ya se encuentra registrada")
					}
					return err
				}
			} else {
				academicUpdates := map[string]any{
					"graduation_year": graduationYear,
					"semester":        nil,
				}
				if err := txRepo.UpdateAcademicProfileByCandidateID(ctx, target.CandidateProfileID, academicUpdates); err != nil {
					return err
				}
			}
		} else if targetType == RoleStudent {
			if !target.HasAcademicProfile {
				academic, err := NewCandidateAcademicProfile(target.CandidateProfileID, input.Academic, nil, semester)
				if err != nil {
					return err
				}
				if err := txRepo.CreateAcademicProfile(ctx, academic); err != nil {
					if errors.Is(err, errorsx.ErrAlreadyExists) {
						return errorsx.Conflict("La clave única académica ya se encuentra registrada")
					}
					return err
				}
			} else {
				academicUpdates := map[string]any{
					"graduation_year": nil,
				}
				if semester != nil {
					academicUpdates["semester"] = semester
				}
				if err := txRepo.UpdateAcademicProfileByCandidateID(ctx, target.CandidateProfileID, academicUpdates); err != nil {
					return err
				}
			}
		}

		if err := txRepo.CreateCandidateTypeLog(ctx, logEntry); err != nil {
			return err
		}

		if targetType == RoleGraduate {
			gradFormIDs, err := txRepo.GetActiveGraduationFormIDs(ctx)
			if err != nil {
				return err
			}
			for _, formID := range gradFormIDs {
				exists, err := txRepo.ExistsFormAssignment(ctx, formID, target.AuthID)
				if err != nil {
					return err
				}
				if exists {
					continue
				}
				assignment, err := NewGraduationFormAssignment(formID, target.AuthID, actorAuthID, logEntry.ID)
				if err != nil {
					return err
				}
				if err := txRepo.CreateFormAssignment(ctx, assignment); err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	revokeUserSessions(ctx, uc.rd, target.AuthID)

	if uc.embedder != nil {
		if err := uc.embedder.EnqueueCandidateEmbedding(ctx, target.AuthID); err != nil {
			log.Printf("Error encolando embedding para candidato %d tras cambio de tipo: %v", target.AuthID, err)
		}
	}

	recipientName := strings.TrimSpace(target.FirstName + " " + target.LastName)
	if recipientName == "" {
		recipientName = target.Email
	}

	utils.NotifyStatusChange(target.Email, "Actualización de tipo de perfil en Orrbi", templates.StatusNotificationData{
		Title:         "Cambio de tipo de candidato",
		RecipientName: recipientName,
		Message:       "El equipo universitario ha actualizado tu tipo de perfil en Orrbi. Por seguridad, inicia sesión nuevamente para reflejar los cambios en tu cuenta.",
		StatusLabel:   CandidateTypeLabel(targetType),
		Notes:         strings.TrimSpace(input.Notes),
	})

	return uc.GetCandidateByAuthID(ctx, actorAuthID, targetAuthID)
}

func (uc *UseCase) ListCandidateTypeLogs(ctx context.Context, actorAuthID uint64, targetAuthID uint64, page int, pageSize int) (*PaginatedCandidateTypeLogs, error) {
	if actorAuthID == 0 || targetAuthID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return nil, err
	}
	if !IsStaffManagerRole(actorRole) {
		return nil, errorsx.Forbidden("Solo administradores o managers pueden ver el historial de cambios de candidato")
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	items, total, err := uc.repo.ListCandidateTypeLogs(ctx, targetAuthID, offset, pageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	return &PaginatedCandidateTypeLogs{
		Data: items,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (uc *UseCase) ListLoginLogs(ctx context.Context, actorAuthID uint64, filter LoginLogFilter, page int, pageSize int) (*PaginatedLoginLogs, error) {
	if actorAuthID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return nil, err
	}
	if !IsStaffManagerRole(actorRole) {
		return nil, errorsx.Forbidden("Solo administradores o managers pueden consultar el historial de inicios de sesión")
	}

	validatedFilter, err := ValidateLoginLogFilter(filter)
	if err != nil {
		return nil, err
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	items, total, err := uc.repo.ListLoginLogs(ctx, validatedFilter, offset, pageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	return &PaginatedLoginLogs{
		Data: items,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}
