package auth

import (
	"context"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/utils"
	"strings"
)

const (
	StatusEnabled  = "habilitado"
	StatusDisabled = "inhabilitado"
	StatusPending  = "pendiente"
	DefaultRole    = "student"

	LoginPlatformWeb    = "web"
	LoginPlatformMobile = "mobile"

	FailureInvalidCredentials = "invalid_credentials"
	FailureEmailUnconfirmed   = "email_unconfirmed"
	FailureAccountDisabled    = "account_disabled"
	FailureInvalid2FA         = "invalid_2fa"

	minPasswordLen = 6
	maxPasswordLen = 72
	maxUserAgent   = 500
	maxIPAddress   = 64
)

type LoginMetadata struct {
	IPAddress string
	UserAgent string
}

var (
	PublicRoleNames   = []string{"student", "graduate", "external", "company"}
	InternalRoleNames = []string{"admin", "manager", "coordinator"}
)

func IsPublicRole(name string) bool {
	normalized := strings.ToLower(strings.TrimSpace(name))
	for _, r := range PublicRoleNames {
		if r == normalized {
			return true
		}
	}
	return false
}

type UserBasic struct {
	ID    uint64
	Email string
}

type TwoFactorInfo struct {
	TwoFactorEnabled bool
	TwoFactorSecret  string
}

type Repository interface {
	WithTransaction(fn func(repo Repository) error) error
	Register(user *models.Auth) error
	GetRoleIDByName(name string) (uint64, error)
	GetPublicRoles(ctx context.Context) ([]models.Role, error)
	GetInternalRoles(ctx context.Context) ([]models.Role, error)
	GetStatusIDByName(name string) (uint64, error)
	GetByEmail(email string) (*models.Auth, error)
	GetByEmailAny(email string) (*models.Auth, error)
	ExistsByEmail(email string) (bool, error)
	GetActiveUserByEmail(ctx context.Context, email string) (*models.Auth, error)
	GetByID(id uint64) (*models.Auth, error)
	GetBasicByID(id uint64) (*UserBasic, error)
	GetBasicByEmail(email string) (*UserBasic, error)
	GetBasicByEmailAny(email string) (*UserBasic, error)
	GetPasswordHashByID(id uint64) (string, error)
	GetTwoFactorByID(id uint64) (*TwoFactorInfo, error)

	UpdateEmailConfirm(id uint64) error
	UpdateEmail(id uint64, email string) error
	UpdatePassword(id uint64, newPassword string) error
	SetTwoFactor(id uint64, enabled bool, secret string) error
	ChangeStatus(id uint64, statusUserID uint64) error
	DeleteByID(id uint64) error
	CreateLoginLog(ctx context.Context, entry *models.LoginLog) error
}

type Service interface {
	GetSessionByUserID(ctx context.Context, userID uint64) (map[string]string, error)
	GetSession(userId uint64) (*models.Auth, error)
	GetBasicByID(id uint64) (*UserBasic, error)
	GetBasicByEmail(email string) (*UserBasic, error)
	GetPublicRoles(ctx context.Context) ([]models.Role, error)
	GetInternalRoles(ctx context.Context) ([]models.Role, error)
	VerifyEmail(email string) error
	ExistsByEmail(email string) (bool, error)
	Register(ctx context.Context, email string, password string, roleName string) (*models.Auth, error)
	Login(ctx context.Context, email string, password string, meta LoginMetadata) (*models.Auth, string, error)
	LoginMobile(ctx context.Context, email string, password string, meta LoginMetadata) (*models.Auth, string, error)
	RefreshToken(ctx context.Context, token string) (string, string, error)
	RefreshTokenMobile(ctx context.Context, token string) (string, string, error)
	ForwardEmailVerification(ctx context.Context, email string) error
	ConfirmAccount(ctx context.Context, userId uint64, token string) error
	SendPasswordReset(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, userId uint64, token string, newPassword string) error
	UpdatePassword(ctx context.Context, userId uint64, currentPassword string, newPassword string) error
	UpdateEmail(ctx context.Context, authID uint64, newEmail string) error
	Deactivate(ctx context.Context, userId uint64) error
	EnableTWOFA(ctx context.Context, userId uint64) (string, string, error)
	ConfirmTWOFA(ctx context.Context, userId uint64, code string) error
	DisableTWOFA(ctx context.Context, userId uint64, password string, code string) error
	VerifyTOTP(userId uint64, code string) (bool, error)
	Verify2FALogin(ctx context.Context, sessionID string, code string, meta LoginMetadata) (*models.Auth, string, error)
	Logout(ctx context.Context, token string) error
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func IsValidEmail(email string) bool {
	normalized := NormalizeEmail(email)
	return normalized != "" && utils.EmailRegex.MatchString(normalized)
}

func ValidatePassword(password string) error {
	if len(password) < minPasswordLen || len(password) > maxPasswordLen {
		return errorsx.BadRequest("La contraseña debe tener entre 6 y 72 caracteres")
	}
	return nil
}

func NewUser(email string, password string, roleID uint64, statusUserID uint64) (*models.Auth, error) {
	normalized := NormalizeEmail(email)
	if !IsValidEmail(normalized) {
		return nil, errorsx.BadRequest("Correo electrónico inválido")
	}

	if err := ValidatePassword(password); err != nil {
		return nil, err
	}

	if roleID == 0 {
		return nil, errorsx.BadRequest("Rol inválido")
	}

	if statusUserID == 0 {
		return nil, errorsx.BadRequest("Estatus de usuario inválido")
	}

	return &models.Auth{
		Email:        normalized,
		PasswordHash: password,
		RoleID:       roleID,
		StatusUserID: statusUserID,
		FullProfile:  false,
	}, nil
}

func truncateString(value string, maxLen int) string {
	trimmed := strings.TrimSpace(value)
	if len(trimmed) <= maxLen {
		return trimmed
	}
	return trimmed[:maxLen]
}

func NewLoginLog(authID *uint64, email string, roleName string, platform string, meta LoginMetadata, success bool, failureReason string) *models.LoginLog {
	normalizedPlatform := strings.ToLower(strings.TrimSpace(platform))
	if normalizedPlatform != LoginPlatformMobile {
		normalizedPlatform = LoginPlatformWeb
	}

	reason := ""
	if !success {
		reason = strings.TrimSpace(failureReason)
	}

	return &models.LoginLog{
		AuthID:        authID,
		Email:         NormalizeEmail(email),
		RoleName:      strings.ToLower(strings.TrimSpace(roleName)),
		Platform:      normalizedPlatform,
		IPAddress:     truncateString(meta.IPAddress, maxIPAddress),
		UserAgent:     truncateString(meta.UserAgent, maxUserAgent),
		Success:       success,
		FailureReason: reason,
	}
}
