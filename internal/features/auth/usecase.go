package auth

import (
	"context"
	"errors"
	"fmt"
	"log"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/templates"
	"orrbi/internal/shared/utils"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	accessTokenTTL  = 15 * time.Minute
	refreshTokenTTL = 10 * time.Hour
	oneTimeTokenTTL = 15 * time.Minute
	pending2FATTL   = 10 * time.Minute
)

type UseCase struct {
	rd   *redis.Client
	repo Repository
	mk   *utils.PasetoMaker
	host string
}

func NewUseCase(repo Repository, rd *redis.Client, mk *utils.PasetoMaker, host string) Service {
	return &UseCase{
		repo: repo,
		rd:   rd,
		mk:   mk,
		host: host,
	}
}

func appIssuerName() string {
	if name := strings.TrimSpace(os.Getenv("APP_NAME")); name != "" {
		return name
	}
	return "Orrbi"
}

func (a *UseCase) createSession(ctx context.Context, user *models.Auth, accessToken, refreshToken, platform string) (string, error) {
	platformPrefix := platform
	if platformPrefix == "" {
		platformPrefix = "web"
	}

	userSessionKey := fmt.Sprintf("user_session:%s:%d", platformPrefix, user.ID)

	oldSessionID, err := a.rd.Get(ctx, userSessionKey).Result()
	if err == nil && oldSessionID != "" {
		_ = a.rd.Del(ctx, fmt.Sprintf("session:%s", oldSessionID)).Err()
	}

	sessionID, err := utils.GenerateSessionID()
	if err != nil {
		return "", err
	}

	sessionData := utils.NewSession(user)
	sessionData["access_token"] = accessToken
	sessionData["refresh_token"] = refreshToken
	sessionData["platform"] = platformPrefix

	key := fmt.Sprintf("session:%s", sessionID)

	if err := a.rd.HSet(ctx, key, sessionData).Err(); err != nil {
		return "", err
	}

	if err := a.rd.Expire(ctx, key, refreshTokenTTL).Err(); err != nil {
		return "", err
	}

	if err := a.rd.Set(ctx, userSessionKey, sessionID, refreshTokenTTL).Err(); err != nil {
		return "", err
	}

	return sessionID, nil
}

func (a *UseCase) GetSessionByUserID(ctx context.Context, userID uint64) (map[string]string, error) {
	keys := []string{
		fmt.Sprintf("user_session:web:%d", userID),
		fmt.Sprintf("user_session:mobile:%d", userID),
		fmt.Sprintf("user_session:%d", userID),
	}

	var sessionID string
	for _, k := range keys {
		val, err := a.rd.Get(ctx, k).Result()
		if err == nil && val != "" {
			sessionID = val
			break
		}
	}

	if sessionID == "" {
		return nil, errorsx.Unauthorized("Sesión no encontrada o expirada")
	}

	sessionKey := fmt.Sprintf("session:%s", sessionID)
	vals, err := a.rd.HGetAll(ctx, sessionKey).Result()
	if err != nil || len(vals) == 0 {
		return nil, errorsx.Unauthorized("Sesión no encontrada o expirada")
	}

	return vals, nil
}

func (a *UseCase) refreshTokensByPlatform(ctx context.Context, token string, defaultPlatform string) (string, string, error) {
	payload, err := a.mk.VerifyToken(token)
	if err != nil || payload == nil {
		return "", "", errorsx.Unauthorized("Token de refresco inválido o expirado")
	}

	if payload.Purpose != utils.TokenPurposeRefresh {
		return "", "", errorsx.Unauthorized("Token de refresco inválido")
	}

	userId := payload.UserID
	uid, parseErr := strconv.ParseUint(userId, 10, 64)
	if parseErr != nil || uid == 0 {
		return "", "", errorsx.Unauthorized("Token de refresco inválido")
	}

	activeUser, err := a.repo.GetByID(uid)
	if err != nil {
		return "", "", err
	}
	if activeUser == nil || activeUser.StatusUser.Name != StatusEnabled {
		a.deleteSessionByUserID(ctx, uid)
		return "", "", errorsx.Unauthorized("Cuenta inhabilitada o sesión revocada")
	}

	platform := payload.Platform
	if platform == "" {
		platform = defaultPlatform
	}

	userSessionKey := fmt.Sprintf("user_session:%s:%s", platform, userId)
	sessionID, err := a.rd.Get(ctx, userSessionKey).Result()
	if err != nil || sessionID == "" {
		legacyKey := fmt.Sprintf("user_session:%s", userId)
		sessionID, _ = a.rd.Get(ctx, legacyKey).Result()
	}

	if sessionID == "" {
		return "", "", errorsx.Unauthorized("Sesión no encontrada o expirada")
	}

	sessionKey := fmt.Sprintf("session:%s", sessionID)
	storedRefreshToken, err := a.rd.HGet(ctx, sessionKey, "refresh_token").Result()
	if err != nil || storedRefreshToken == "" || storedRefreshToken != token {
		return "", "", errorsx.Unauthorized("Token de refresco inválido o expirado")
	}

	newAccessToken, err := a.mk.NewTokenWithPurpose(userId, platform, utils.TokenPurposeAccess, accessTokenTTL)
	if err != nil {
		return "", "", fmt.Errorf("error generating access token: %w", err)
	}

	newRefreshToken, err := a.mk.NewTokenWithPurpose(userId, platform, utils.TokenPurposeRefresh, refreshTokenTTL)
	if err != nil {
		return "", "", fmt.Errorf("error generating refresh token: %w", err)
	}

	if err := a.rd.HSet(ctx, sessionKey, "access_token", newAccessToken, "refresh_token", newRefreshToken).Err(); err != nil {
		return "", "", err
	}
	_ = a.rd.Expire(ctx, sessionKey, refreshTokenTTL).Err()
	_ = a.rd.Expire(ctx, userSessionKey, refreshTokenTTL).Err()

	return newAccessToken, newRefreshToken, nil
}

func (a *UseCase) RefreshToken(ctx context.Context, token string) (string, string, error) {
	return a.refreshTokensByPlatform(ctx, token, "web")
}

func (a *UseCase) RefreshTokenMobile(ctx context.Context, token string) (string, string, error) {
	return a.refreshTokensByPlatform(ctx, token, "mobile")
}

func (a *UseCase) deleteSessionByPlatform(ctx context.Context, platform string, userID uint64) {
	userSessionKey := fmt.Sprintf("user_session:%s:%d", platform, userID)
	sessionID, err := a.rd.Get(ctx, userSessionKey).Result()
	if err == nil && sessionID != "" {
		sessionKey := fmt.Sprintf("session:%s", sessionID)

		vals, err := a.rd.HMGet(ctx, sessionKey, "access_token", "refresh_token").Result()
		if err == nil {
			for _, v := range vals {
				if t, ok := v.(string); ok && t != "" {
					p, err := a.mk.VerifyToken(t)
					if err == nil && p != nil {
						ttl := time.Until(p.Exp)
						if ttl > 0 {
							_ = a.rd.Set(ctx, fmt.Sprintf("blacklist:%s", t), "revoked", ttl).Err()
						}
					}
				}
			}
		}

		_ = a.rd.Del(ctx, sessionKey).Err()
	}
	_ = a.rd.Del(ctx, userSessionKey).Err()
}

func (a *UseCase) deleteSessionByUserID(ctx context.Context, userID uint64) {
	a.deleteSessionByPlatform(ctx, "web", userID)
	a.deleteSessionByPlatform(ctx, "mobile", userID)

	legacyKey := fmt.Sprintf("user_session:%d", userID)
	sessionID, err := a.rd.Get(ctx, legacyKey).Result()
	if err == nil && sessionID != "" {
		_ = a.rd.Del(ctx, fmt.Sprintf("session:%s", sessionID)).Err()
	}
	_ = a.rd.Del(ctx, legacyKey).Err()
}

func (a *UseCase) recordLoginAttempt(ctx context.Context, authID *uint64, email string, roleName string, platform string, meta LoginMetadata, success bool, failureReason string) {
	entry := NewLoginLog(authID, email, roleName, platform, meta, success, failureReason)
	if err := a.repo.CreateLoginLog(ctx, entry); err != nil {
		log.Printf("Error registrando login_log para %s: %v", entry.Email, err)
	}
}

func (a *UseCase) Login(ctx context.Context, email string, password string, meta LoginMetadata) (*models.Auth, string, error) {
	return a.loginWithPlatform(ctx, email, password, LoginPlatformWeb, meta)
}

func (a *UseCase) LoginMobile(ctx context.Context, email string, password string, meta LoginMetadata) (*models.Auth, string, error) {
	return a.loginWithPlatform(ctx, email, password, LoginPlatformMobile, meta)
}

func (a *UseCase) GetSession(userId uint64) (*models.Auth, error) {
	if userId == 0 {
		return nil, errorsx.BadRequest("ID de usuario inválido")
	}

	user, err := a.repo.GetByID(userId)
	if err != nil {
		return nil, fmt.Errorf("error fetching user: %w", err)
	}
	if user == nil {
		return nil, errorsx.ErrNotFound
	}

	user.PasswordHash = ""
	user.IsDemo = utils.IsDemoEmail(user.Email)

	return user, nil
}

func (a *UseCase) GetBasicByID(id uint64) (*UserBasic, error) {
	if id == 0 {
		return nil, errorsx.BadRequest("ID de usuario inválido")
	}

	return a.repo.GetBasicByID(id)
}

func (a *UseCase) GetBasicByEmail(email string) (*UserBasic, error) {
	normalized := NormalizeEmail(email)
	if !IsValidEmail(normalized) {
		return nil, errorsx.BadRequest("Email inválido")
	}

	return a.repo.GetBasicByEmail(normalized)
}

func (a *UseCase) GetPublicRoles(ctx context.Context) ([]models.Role, error) {
	roles, err := a.repo.GetPublicRoles(ctx)
	if err != nil {
		return nil, errorsx.Internal("No se pudieron obtener los roles públicos", err)
	}
	return roles, nil
}

func (a *UseCase) GetInternalRoles(ctx context.Context) ([]models.Role, error) {
	roles, err := a.repo.GetInternalRoles(ctx)
	if err != nil {
		return nil, errorsx.Internal("No se pudieron obtener los roles internos", err)
	}
	return roles, nil
}

func (a *UseCase) loginWithPlatform(ctx context.Context, email string, password string, platform string, meta LoginMetadata) (*models.Auth, string, error) {
	normalized := NormalizeEmail(email)
	if !IsValidEmail(normalized) || password == "" || len(password) < minPasswordLen {
		a.recordLoginAttempt(ctx, nil, normalized, "", platform, meta, false, FailureInvalidCredentials)
		return nil, "", errorsx.ErrInvalidCredentials
	}

	user, err := a.repo.GetActiveUserByEmail(ctx, normalized)
	if err != nil {
		return nil, "", err
	}

	if user == nil {
		utils.BurnPasswordCheck(password)
		a.recordLoginAttempt(ctx, nil, normalized, "", platform, meta, false, FailureInvalidCredentials)
		return nil, "", errorsx.ErrInvalidCredentials
	}

	userIDCopy := user.ID
	roleName := user.Role.Name

	if !utils.CheckPasswordHash(password, user.PasswordHash) {
		a.recordLoginAttempt(ctx, &userIDCopy, normalized, roleName, platform, meta, false, FailureInvalidCredentials)
		return nil, "", errorsx.ErrInvalidCredentials
	}

	if user.StatusUser.Name != StatusEnabled {
		a.recordLoginAttempt(ctx, &userIDCopy, normalized, roleName, platform, meta, false, FailureAccountDisabled)
		return nil, "", errorsx.ErrInvalidCredentials
	}

	if !user.EmailConfirmed {
		a.recordLoginAttempt(ctx, &userIDCopy, normalized, roleName, platform, meta, false, FailureEmailUnconfirmed)
		return nil, "", errorsx.ErrCodeEmailNotVerified
	}

	if user.TwoFactorEnabled {
		sessionID, err := utils.GenerateSessionID()
		if err != nil {
			return nil, "", fmt.Errorf("error generando sesión temporal")
		}

		key := fmt.Sprintf("preauth:%s", sessionID)
		preAuthData := map[string]any{
			"user_id":            fmt.Sprintf("%d", user.ID),
			"two_factor_enabled": true,
			"auth_stage":         "pending_2fa",
			"mfa_verified":       false,
			"platform":           platform,
		}

		if err := a.rd.HSet(ctx, key, preAuthData).Err(); err != nil {
			return nil, "", fmt.Errorf("error guardando sesión temporal: %w", err)
		}

		if err := a.rd.Expire(ctx, key, 5*time.Minute).Err(); err != nil {
			return nil, "", fmt.Errorf("error configurando TTL de sesión temporal: %w", err)
		}

		return nil, sessionID, errorsx.ErrPending2FA
	}

	accessToken, err := a.mk.NewTokenWithPurpose(fmt.Sprintf("%d", user.ID), platform, utils.TokenPurposeAccess, accessTokenTTL)
	if err != nil {
		return nil, "", err
	}

	refreshToken, err := a.mk.NewTokenWithPurpose(fmt.Sprintf("%d", user.ID), platform, utils.TokenPurposeRefresh, refreshTokenTTL)
	if err != nil {
		return nil, "", err
	}

	if _, err = a.createSession(ctx, user, accessToken, refreshToken, platform); err != nil {
		return nil, "", err
	}

	a.recordLoginAttempt(ctx, &userIDCopy, user.Email, roleName, platform, meta, true, "")

	user.Token = accessToken
	user.PasswordHash = ""
	user.IsDemo = utils.IsDemoEmail(user.Email)

	return user, refreshToken, nil
}

func (a *UseCase) Verify2FALogin(ctx context.Context, sessionID string, code string, meta LoginMetadata) (*models.Auth, string, error) {
	if sessionID == "" {
		return nil, "", errorsx.Unauthorized("Sesión temporal inválida o expirada")
	}

	key := fmt.Sprintf("preauth:%s", sessionID)

	vals, err := a.rd.HGetAll(ctx, key).Result()
	if err != nil || len(vals) == 0 {
		return nil, "", errorsx.Unauthorized("Sesión temporal inválida o expirada")
	}

	authStage, ok := vals["auth_stage"]
	if !ok || authStage != "pending_2fa" {
		return nil, "", errorsx.Unauthorized("Sesión temporal inválida o expirada")
	}

	userIDStr, ok := vals["user_id"]
	if !ok {
		return nil, "", errorsx.Unauthorized("Sesión temporal inválida o expirada")
	}

	var userID uint64
	if _, err := fmt.Sscanf(userIDStr, "%d", &userID); err != nil {
		return nil, "", errorsx.Unauthorized("Sesión temporal inválida o expirada")
	}

	user, err := a.repo.GetByID(userID)
	if err != nil {
		return nil, "", err
	}
	if user == nil {
		return nil, "", errorsx.Unauthorized("Sesión temporal inválida o expirada")
	}

	platform := vals["platform"]
	if platform == "" {
		platform = LoginPlatformWeb
	}

	userIDCopy := user.ID
	roleName := user.Role.Name

	secret, decErr := utils.DecryptTwoFactorSecret(user.TwoFactorSecret)
	if decErr != nil || !utils.VerifyTOTP(secret, code) || !a.consumeTOTPCode(ctx, user.ID, code) {
		a.recordLoginAttempt(ctx, &userIDCopy, user.Email, roleName, platform, meta, false, FailureInvalid2FA)
		if attempts, incErr := a.rd.HIncrBy(ctx, key, "attempts", 1).Result(); incErr == nil && attempts >= 5 {
			_ = a.rd.Del(ctx, key).Err()
			return nil, "", errorsx.Unauthorized("Demasiados intentos fallidos; inicia sesión nuevamente")
		}
		return nil, "", errorsx.Unauthorized("Código 2FA inválido")
	}

	_ = a.rd.Del(ctx, key).Err()

	accessToken, err := a.mk.NewTokenWithPurpose(fmt.Sprintf("%d", user.ID), platform, utils.TokenPurposeAccess, accessTokenTTL)
	if err != nil {
		return nil, "", fmt.Errorf("error generando access token")
	}

	refreshToken, err := a.mk.NewTokenWithPurpose(fmt.Sprintf("%d", user.ID), platform, utils.TokenPurposeRefresh, refreshTokenTTL)
	if err != nil {
		return nil, "", fmt.Errorf("error generando refresh token")
	}

	if _, err = a.createSession(ctx, user, accessToken, refreshToken, platform); err != nil {
		return nil, "", err
	}

	a.recordLoginAttempt(ctx, &userIDCopy, user.Email, roleName, platform, meta, true, "")

	user.Token = accessToken
	user.PasswordHash = ""
	user.IsDemo = utils.IsDemoEmail(user.Email)

	return user, refreshToken, nil
}

func (a *UseCase) VerifyEmail(email string) error {
	normalized := NormalizeEmail(email)
	if !IsValidEmail(normalized) {
		return errorsx.BadRequest("Email inválido")
	}

	exists, err := a.repo.ExistsByEmail(normalized)
	if err != nil {
		return fmt.Errorf("error verificando email: %w", err)
	}
	if !exists {
		return errorsx.NotFound("No se encontró el correo electrónico")
	}

	return nil
}

func (a *UseCase) ExistsByEmail(email string) (bool, error) {
	normalized := NormalizeEmail(email)
	if !IsValidEmail(normalized) {
		return false, errorsx.BadRequest("Email inválido")
	}

	exists, err := a.repo.ExistsByEmail(normalized)
	if err != nil {
		return false, fmt.Errorf("error checking email existence: %w", err)
	}

	return exists, nil
}

func (a *UseCase) Register(ctx context.Context, email string, password string, roleName string) (*models.Auth, error) {
	normalized := NormalizeEmail(email)
	if !IsValidEmail(normalized) {
		return nil, errorsx.BadRequest("Correo electrónico inválido")
	}

	existingUser, err := a.repo.ExistsByEmail(normalized)
	if err != nil {
		return nil, errorsx.Internal("No se pudo completar el registro, intente más tarde", err)
	}

	if existingUser {
		return nil, errorsx.Conflict("El correo electrónico ya se encuentra registrado")
	}

	role := strings.TrimSpace(strings.ToLower(roleName))
	if role == "" {
		role = DefaultRole
	}

	if !IsPublicRole(role) {
		return nil, errorsx.BadRequest("El rol seleccionado no está permitido para registro público")
	}

	roleID, err := a.repo.GetRoleIDByName(role)
	if err != nil {
		return nil, errorsx.Internal("No se pudo resolver el rol del usuario", err)
	}
	if roleID == 0 {
		return nil, errorsx.BadRequest("Rol inválido")
	}

	statusID, err := a.repo.GetStatusIDByName(StatusEnabled)
	if err != nil {
		return nil, errorsx.Internal("No se pudo resolver el estatus inicial", err)
	}
	if statusID == 0 {
		return nil, errorsx.Internal("Estatus inicial de usuario no configurado", nil)
	}

	newUser, err := NewUser(normalized, password, roleID, statusID)
	if err != nil {
		return nil, err
	}

	hashedPassword, err := utils.HashPassword(newUser.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("error hashing password: %w", err)
	}

	newUser.PasswordHash = hashedPassword

	err = a.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.Register(newUser); err != nil {
			if errors.Is(err, errorsx.ErrAlreadyExists) {
				return errorsx.Conflict("El correo electrónico ya se encuentra registrado")
			}
			return errorsx.Internal("No se pudo registrar el usuario", err)
		}

		if newUser.ID == 0 {
			return errorsx.Internal("No se pudo registrar el usuario", err)
		}

		token, err := a.mk.NewTokenWithPurpose(fmt.Sprintf("%d", newUser.ID), "", utils.TokenPurposeConfirmAccount, oneTimeTokenTTL)
		if err != nil {
			return fmt.Errorf("error generating confirmation token: %w", err)
		}

		confirmKey := fmt.Sprintf("%s:%d", templates.CONFIRM_ACCOUNT_PATH, newUser.ID)
		if err := a.rd.Set(ctx, confirmKey, token, oneTimeTokenTTL).Err(); err != nil {
			return fmt.Errorf("error caching token: %w", err)
		}

		renderer, err := templates.NewEmailRenderer()
		if err != nil {
			return err
		}

		data := templates.ConfirmAccountData{
			Name:        newUser.Email,
			ConfirmLink: fmt.Sprintf("%s/%s/%s", a.host, templates.CONFIRM_ACCOUNT_PATH, token),
		}

		htmlContent, err := renderer.RenderConfirmAccount(data)
		if err != nil {
			return err
		}

		if err := utils.EnqueueEmail([]string{newUser.Email}, "Confirmación de cuenta", htmlContent); err != nil {
			return fmt.Errorf("error sending email: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return newUser, nil
}

func (a *UseCase) rejectIfDemoUser(userId uint64) error {
	user, err := a.repo.GetBasicByID(userId)
	if err != nil {
		return err
	}
	if user != nil && utils.IsDemoEmail(user.Email) {
		return errorsx.Forbidden("Las cuentas de demostración no pueden modificar credenciales ni configuración de seguridad")
	}
	return nil
}

func (a *UseCase) ForwardEmailVerification(ctx context.Context, email string) error {
	normalized := NormalizeEmail(email)
	if !IsValidEmail(normalized) {
		return errorsx.BadRequest("Email inválido")
	}
	if utils.IsDemoEmail(normalized) {
		return errorsx.Forbidden("Las cuentas de demostración no requieren confirmación por correo")
	}

	// Responder silenciosamente si no existe para evitar enumeración de correos
	user, err := a.repo.GetBasicByEmailAny(normalized)
	if err != nil {
		log.Printf("Error buscando email para reenviar verificación: %v", err)
		return nil
	}
	if user == nil {
		return nil
	}

	token, err := a.mk.NewTokenWithPurpose(fmt.Sprintf("%d", user.ID), "", utils.TokenPurposeConfirmAccount, oneTimeTokenTTL)
	if err != nil {
		return err
	}

	confirmKey := fmt.Sprintf("%s:%d", templates.CONFIRM_ACCOUNT_PATH, user.ID)
	if err := a.rd.Set(ctx, confirmKey, token, oneTimeTokenTTL).Err(); err != nil {
		return fmt.Errorf("error caching token: %w", err)
	}

	renderer, err := templates.NewEmailRenderer()
	if err != nil {
		return err
	}

	data := templates.ConfirmAccountData{
		Name:        user.Email,
		ConfirmLink: fmt.Sprintf("%s/%s/%s", a.host, templates.CONFIRM_ACCOUNT_PATH, token),
	}

	htmlContent, err := renderer.RenderConfirmAccount(data)
	if err != nil {
		return err
	}

	if err := utils.EnqueueEmail([]string{normalized}, "Confirmación de cuenta", htmlContent); err != nil {
		return errorsx.Internal("No se pudo enviar el correo electrónico de confirmación", err)
	}

	return nil
}

func (a *UseCase) ConfirmAccount(ctx context.Context, userId uint64, token string) error {
	if userId == 0 {
		return errorsx.BadRequest("ID de usuario inválido")
	}

	if token == "" {
		return errorsx.BadRequest("Token inválido o expirado")
	}

	confirmKey := fmt.Sprintf("%s:%d", templates.CONFIRM_ACCOUNT_PATH, userId)

	storedToken, err := a.rd.Get(ctx, confirmKey).Result()
	if err != nil || storedToken != token {
		return errorsx.BadRequest("Token inválido o expirado")
	}

	if err := a.repo.UpdateEmailConfirm(userId); err != nil {
		return errorsx.Internal("No se pudo confirmar el correo electrónico", err)
	}

	_ = a.rd.Del(ctx, confirmKey).Err()

	return nil
}

func (a *UseCase) SendPasswordReset(ctx context.Context, email string) error {
	normalized := NormalizeEmail(email)
	if !IsValidEmail(normalized) {
		return errorsx.BadRequest("Email inválido")
	}
	if utils.IsDemoEmail(normalized) {
		return errorsx.Forbidden("Las cuentas de demostración no pueden restablecer su contraseña")
	}

	user, err := a.repo.GetBasicByEmail(normalized)
	if err != nil {
		log.Printf("Error buscando email para restablecer contraseña: %v", err)
		return nil
	}
	if user == nil {
		log.Printf("Password reset requested for non-existent email")
		return nil
	}

	token, err := a.mk.NewTokenWithPurpose(fmt.Sprintf("%d", user.ID), "", utils.TokenPurposeResetPassword, oneTimeTokenTTL)
	if err != nil {
		return err
	}

	resetKey := fmt.Sprintf("reset:%d", user.ID)
	if err := a.rd.Set(ctx, resetKey, token, oneTimeTokenTTL).Err(); err != nil {
		return fmt.Errorf("error caching reset token: %w", err)
	}

	renderer, err := templates.NewEmailRenderer()
	if err != nil {
		return err
	}

	data := templates.PasswordResetData{
		Name:      user.Email,
		ResetLink: fmt.Sprintf("%s/%s/%s", a.host, templates.FORGOT_PASSWORD_PATH, token),
	}

	htmlContent, err := renderer.RenderPasswordReset(data)
	if err != nil {
		return err
	}

	if err := utils.EnqueueEmail([]string{normalized}, "Restablece tu contraseña", htmlContent); err != nil {
		return errorsx.Internal("No se pudo enviar el correo electrónico de restablecimiento de contraseña", err)
	}

	return nil
}

func (a *UseCase) ResetPassword(ctx context.Context, userId uint64, token string, newPassword string) error {
	if userId == 0 {
		return errorsx.BadRequest("ID de usuario inválido")
	}
	if err := a.rejectIfDemoUser(userId); err != nil {
		return err
	}

	if token == "" {
		return errorsx.BadRequest("Token inválido o expirado")
	}

	if err := ValidatePassword(newPassword); err != nil {
		return err
	}

	resetKey := fmt.Sprintf("reset:%d", userId)
	storedToken, err := a.rd.Get(ctx, resetKey).Result()
	if err != nil || storedToken == "" || storedToken != token {
		return errorsx.Unauthorized("Token de restablecimiento inválido o expirado")
	}

	hashedPassword, err := utils.HashPassword(newPassword)
	if err != nil {
		return errorsx.Internal("No se pudo restablecer la contraseña", err)
	}

	if err := a.repo.UpdatePassword(userId, hashedPassword); err != nil {
		return errorsx.Internal("No se pudo restablecer la contraseña", err)
	}

	_ = a.rd.Del(ctx, resetKey).Err()
	a.deleteSessionByUserID(ctx, userId)

	return nil
}

func (a *UseCase) UpdatePassword(ctx context.Context, userId uint64, currentPassword string, newPassword string) error {
	if userId == 0 {
		return errorsx.BadRequest("ID de usuario inválido")
	}
	if err := a.rejectIfDemoUser(userId); err != nil {
		return err
	}

	if err := ValidatePassword(newPassword); err != nil {
		return err
	}

	passwordHash, err := a.repo.GetPasswordHashByID(userId)
	if err != nil {
		return err
	}
	if passwordHash == "" {
		return errorsx.ErrNotFound
	}

	if !utils.CheckPasswordHash(currentPassword, passwordHash) {
		return errorsx.BadRequest("Contraseña actual incorrecta")
	}

	hashedPassword, err := utils.HashPassword(newPassword)
	if err != nil {
		return errorsx.Internal("No se pudo actualizar la contraseña", err)
	}

	if err := a.repo.UpdatePassword(userId, hashedPassword); err != nil {
		return errorsx.Internal("No se pudo actualizar la contraseña", err)
	}

	a.deleteSessionByUserID(ctx, userId)

	return nil
}

func (a *UseCase) Deactivate(ctx context.Context, userId uint64) error {
	if userId == 0 {
		return errorsx.BadRequest("ID de usuario inválido")
	}
	if err := a.rejectIfDemoUser(userId); err != nil {
		return err
	}

	disabledStatusID, err := a.repo.GetStatusIDByName(StatusDisabled)
	if err != nil || disabledStatusID == 0 {
		return errorsx.Internal("No se pudo resolver el estatus de desactivación", err)
	}

	if err := a.repo.ChangeStatus(userId, disabledStatusID); err != nil {
		return errorsx.Internal("No se pudo desactivar el usuario", err)
	}

	a.deleteSessionByUserID(ctx, userId)

	return nil
}

// EnableTWOFA genera un secreto TOTP y lo guarda temporalmente en Redis hasta que el usuario lo confirme con ConfirmTWOFA.
func (a *UseCase) EnableTWOFA(ctx context.Context, userId uint64) (string, string, error) {
	if userId == 0 {
		return "", "", errorsx.BadRequest("ID de usuario inválido")
	}

	user, err := a.repo.GetBasicByID(userId)
	if err != nil {
		return "", "", err
	}
	if user == nil {
		return "", "", errorsx.ErrNotFound
	}
	if utils.IsDemoEmail(user.Email) {
		return "", "", errorsx.Forbidden("Las cuentas de demostración no pueden activar 2FA")
	}

	uri, secret, err := utils.GenerateTOTP(user.Email, appIssuerName())
	if err != nil {
		return "", "", errorsx.Internal("No se pudo generar el secreto de 2FA", err)
	}

	pendingKey := fmt.Sprintf("pending_2fa:%d", userId)
	if err := a.rd.Set(ctx, pendingKey, secret, pending2FATTL).Err(); err != nil {
		return "", "", errorsx.Internal("No se pudo preparar la configuración de 2FA", err)
	}

	return uri, secret, nil
}

func (a *UseCase) consumeTOTPCode(ctx context.Context, userID uint64, code string) bool {
	if a.rd == nil {
		return true
	}
	trimmed := strings.TrimSpace(code)
	if trimmed == "" {
		return false
	}
	replayKey := fmt.Sprintf("totp_used:%d:%s", userID, trimmed)
	ok, err := a.rd.SetNX(ctx, replayKey, "1", 60*time.Second).Result()
	if err != nil {
		return true
	}
	return ok
}

func (a *UseCase) ConfirmTWOFA(ctx context.Context, userId uint64, code string) error {
	if userId == 0 {
		return errorsx.BadRequest("ID de usuario inválido")
	}

	pendingKey := fmt.Sprintf("pending_2fa:%d", userId)
	secret, err := a.rd.Get(ctx, pendingKey).Result()
	if err != nil || secret == "" {
		return errorsx.BadRequest("No hay una configuración de 2FA pendiente o ha expirado")
	}

	if !utils.VerifyTOTP(secret, code) || !a.consumeTOTPCode(ctx, userId, code) {
		return errorsx.BadRequest("Código 2FA inválido")
	}

	encryptedSecret, err := utils.EncryptTwoFactorSecret(secret)
	if err != nil {
		return errorsx.Internal("No se pudo proteger el secreto de 2FA", err)
	}

	if err := a.repo.SetTwoFactor(userId, true, encryptedSecret); err != nil {
		return errorsx.Internal("No se pudo activar la autenticación de dos factores", err)
	}

	_ = a.rd.Del(ctx, pendingKey).Err()
	return nil
}

func (a *UseCase) VerifyTOTP(userId uint64, code string) (bool, error) {
	if userId == 0 {
		return false, errorsx.BadRequest("ID de usuario inválido")
	}

	info, err := a.repo.GetTwoFactorByID(userId)
	if err != nil {
		return false, err
	}
	if info == nil {
		return false, errorsx.ErrNotFound
	}

	if !info.TwoFactorEnabled {
		return false, errorsx.BadRequest("La autenticación de dos factores no está habilitada para este usuario")
	}

	secret, err := utils.DecryptTwoFactorSecret(info.TwoFactorSecret)
	if err != nil {
		return false, err
	}

	return utils.VerifyTOTP(secret, code), nil
}

func (a *UseCase) DisableTWOFA(ctx context.Context, userId uint64, password string, code string) error {
	if userId == 0 {
		return errorsx.BadRequest("ID de usuario inválido")
	}
	if err := a.rejectIfDemoUser(userId); err != nil {
		return err
	}

	passwordHash, err := a.repo.GetPasswordHashByID(userId)
	if err != nil {
		return err
	}
	if passwordHash == "" {
		return errorsx.ErrNotFound
	}
	if !utils.CheckPasswordHash(password, passwordHash) {
		return errorsx.Unauthorized("Contraseña incorrecta")
	}

	info, err := a.repo.GetTwoFactorByID(userId)
	if err != nil {
		return err
	}
	if info == nil {
		return errorsx.ErrNotFound
	}
	if !info.TwoFactorEnabled {
		return errorsx.BadRequest("La autenticación de dos factores no está habilitada")
	}

	secret, err := utils.DecryptTwoFactorSecret(info.TwoFactorSecret)
	if err != nil || !utils.VerifyTOTP(secret, code) || !a.consumeTOTPCode(ctx, userId, code) {
		return errorsx.Unauthorized("Código 2FA inválido")
	}

	if err := a.repo.SetTwoFactor(userId, false, ""); err != nil {
		return errorsx.Internal("No se pudo deshabilitar la autenticación de dos factores", err)
	}

	return nil
}

func (a *UseCase) Logout(ctx context.Context, token string) error {
	if token == "" || len(token) < 7 {
		return nil
	}

	ctxTimeout, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	payload, err := a.mk.VerifyToken(token)
	if err == nil && payload != nil {
		var userID uint64
		fmt.Sscanf(payload.UserID, "%d", &userID)
		if userID > 0 {
			if payload.Platform != "" {
				a.deleteSessionByPlatform(ctxTimeout, payload.Platform, userID)
			} else {
				a.deleteSessionByUserID(ctxTimeout, userID)
			}
		}

		ttl := time.Until(payload.Exp)
		if ttl > 0 {
			blacklistKey := fmt.Sprintf("blacklist:%s", token)
			_ = a.rd.Set(ctxTimeout, blacklistKey, "revoked", ttl).Err()
		}
	}

	return nil
}

func (a *UseCase) UpdateEmail(ctx context.Context, authID uint64, newEmail string) error {
	if authID == 0 {
		return errorsx.BadRequest("ID de usuario inválido")
	}
	if err := a.rejectIfDemoUser(authID); err != nil {
		return err
	}

	normalized := NormalizeEmail(newEmail)
	if !IsValidEmail(normalized) {
		return errorsx.BadRequest("Email inválido")
	}
	if utils.IsDemoEmail(normalized) {
		return errorsx.Forbidden("No puedes cambiar tu correo a un dominio de demostración")
	}

	exists, err := a.repo.ExistsByEmail(normalized)
	if err != nil {
		return fmt.Errorf("error checking email: %w", err)
	}

	if exists {
		return errorsx.Conflict("El correo electrónico ya se encuentra registrado")
	}

	if err := a.repo.UpdateEmail(authID, normalized); err != nil {
		return errorsx.Internal("No se pudo actualizar el correo electrónico", err)
	}

	a.deleteSessionByUserID(ctx, authID)

	if err := a.ForwardEmailVerification(ctx, normalized); err != nil {
		return fmt.Errorf("se actualizó el email pero no se pudo enviar el correo de verificación: %w", err)
	}

	return nil
}
