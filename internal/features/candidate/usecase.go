package candidate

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
	repo     Repository
	rd       *redis.Client
	enqueuer EmbeddingEnqueuer
}

func NewUseCase(repo Repository, rd *redis.Client, enqueuer EmbeddingEnqueuer) Service {
	return &UseCase{
		repo:     repo,
		rd:       rd,
		enqueuer: enqueuer,
	}
}

func invalidateProfileCache(ctx context.Context, rd *redis.Client, authID uint64) {
	if rd == nil {
		return
	}
	cacheKey := fmt.Sprintf("%s%d", cacheKeyCandidateProfilePrefix, authID)
	_ = rd.Del(ctx, cacheKey).Err()
}

func (uc *UseCase) enqueueEmbedding(ctx context.Context, authID uint64) {
	if uc.enqueuer == nil {
		return
	}
	if err := uc.enqueuer.EnqueueCandidateEmbedding(ctx, authID); err != nil {
		log.Printf("error encolando embedding para candidato %d: %v", authID, err)
	}
}

func (uc *UseCase) GetByAuthID(ctx context.Context, authID uint64) (*CandidateProfileDetail, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	cacheKey := fmt.Sprintf("%s%d", cacheKeyCandidateProfilePrefix, authID)
	if uc.rd != nil {
		cached, err := uc.rd.Get(ctx, cacheKey).Result()
		if err == nil && cached != "" {
			var detail CandidateProfileDetail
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
		return nil, errorsx.NotFound("Perfil de candidato no encontrado")
	}

	if detail.AvatarSlug != "" {
		detail.AvatarURL = utils.BuildEvidenceURL(detail.AvatarSlug)
	}
	if detail.CurriculumVitaeSlug != "" {
		detail.CurriculumVitaeURL = utils.BuildPrivateStorageURL(detail.CurriculumVitaeSlug)
	}

	if uc.rd != nil {
		go func(key string, payload *CandidateProfileDetail) {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("Recovered in candidate cache goroutine: %v", r)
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

func (uc *UseCase) GetSkillsByAuthID(ctx context.Context, authID uint64) ([]CandidateSkillDetail, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}
	return uc.repo.GetSkillsByAuthID(ctx, authID)
}

func (uc *UseCase) GetLanguagesByAuthID(ctx context.Context, authID uint64) ([]CandidateLanguageDetail, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}
	return uc.repo.GetLanguagesByAuthID(ctx, authID)
}

func (uc *UseCase) GetTrajectoriesByAuthID(ctx context.Context, authID uint64) ([]TrajectoryDetail, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}
	return uc.repo.GetTrajectoriesByAuthID(ctx, authID)
}

func (uc *UseCase) rejectIfDemoUser(ctx context.Context, authID uint64) error {
	existing, err := uc.repo.GetByAuthID(ctx, authID)
	if err != nil {
		return err
	}
	if existing != nil && utils.IsDemoEmail(existing.Email) {
		return errorsx.Forbidden("Las cuentas de demostración no pueden modificar sus datos de perfil")
	}
	return nil
}

func (uc *UseCase) AddSkill(ctx context.Context, authID uint64, input AddSkillInput) error {
	if err := uc.rejectIfDemoUser(ctx, authID); err != nil {
		return err
	}
	entity, err := NewUserSkill(authID, input)
	if err != nil {
		return err
	}
	if err := uc.repo.AddSkill(ctx, entity); err != nil {
		return err
	}
	uc.enqueueEmbedding(ctx, authID)
	return nil
}

func (uc *UseCase) UpdateSkill(ctx context.Context, authID uint64, id uint64, input UpdateSkillInput) error {
	if authID == 0 || id == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}
	if err := uc.rejectIfDemoUser(ctx, authID); err != nil {
		return err
	}
	if input.Level < 1 || input.Level > 3 {
		return errorsx.BadRequest("El nivel de habilidad debe estar entre 1 y 3")
	}
	if err := uc.repo.UpdateSkillLevel(ctx, authID, id, input.Level); err != nil {
		return err
	}
	uc.enqueueEmbedding(ctx, authID)
	return nil
}

func (uc *UseCase) DeleteSkill(ctx context.Context, authID uint64, id uint64) error {
	if authID == 0 || id == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}
	if err := uc.rejectIfDemoUser(ctx, authID); err != nil {
		return err
	}
	if err := uc.repo.DeleteSkill(ctx, authID, id); err != nil {
		return err
	}
	uc.enqueueEmbedding(ctx, authID)
	return nil
}

func (uc *UseCase) AddLanguage(ctx context.Context, authID uint64, input AddLanguageInput) error {
	if err := uc.rejectIfDemoUser(ctx, authID); err != nil {
		return err
	}
	entity, err := NewUserLanguage(authID, input)
	if err != nil {
		return err
	}
	return uc.repo.AddLanguage(ctx, entity)
}

func (uc *UseCase) UpdateLanguage(ctx context.Context, authID uint64, id uint64, input UpdateLanguageInput) error {
	if authID == 0 || id == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}
	if err := uc.rejectIfDemoUser(ctx, authID); err != nil {
		return err
	}
	level, rank, err := ResolveLanguageLevel(input.Level)
	if err != nil {
		return err
	}
	return uc.repo.UpdateLanguageLevel(ctx, authID, id, level, rank)
}

func (uc *UseCase) DeleteLanguage(ctx context.Context, authID uint64, id uint64) error {
	if authID == 0 || id == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}
	if err := uc.rejectIfDemoUser(ctx, authID); err != nil {
		return err
	}
	return uc.repo.DeleteLanguage(ctx, authID, id)
}

func (uc *UseCase) CreateTrajectory(ctx context.Context, authID uint64, input CreateTrajectoryInput) (*TrajectoryDetail, error) {
	if err := uc.rejectIfDemoUser(ctx, authID); err != nil {
		return nil, err
	}
	entity, err := NewTrajectory(authID, input)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.CreateTrajectory(ctx, entity); err != nil {
		return nil, err
	}
	uc.enqueueEmbedding(ctx, authID)
	return &TrajectoryDetail{
		ID:          entity.ID,
		Title:       entity.Title,
		CompanyName: entity.CompanyName,
		Position:    entity.Position,
		Description: entity.Description,
		StartDate:   entity.StartDate,
		EndDate:     entity.EndDate,
	}, nil
}

func (uc *UseCase) UpdateTrajectory(ctx context.Context, authID uint64, id uint64, input UpdateTrajectoryInput) error {
	if authID == 0 || id == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}
	if err := uc.rejectIfDemoUser(ctx, authID); err != nil {
		return err
	}
	data, err := BuildTrajectoryUpdateData(input)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return errorsx.BadRequest("No se enviaron campos para actualizar")
	}
	if err := uc.repo.UpdateTrajectory(ctx, authID, id, data); err != nil {
		return err
	}
	uc.enqueueEmbedding(ctx, authID)
	return nil
}

func (uc *UseCase) DeleteTrajectory(ctx context.Context, authID uint64, id uint64) error {
	if authID == 0 || id == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}
	if err := uc.rejectIfDemoUser(ctx, authID); err != nil {
		return err
	}
	if err := uc.repo.DeleteTrajectory(ctx, authID, id); err != nil {
		return err
	}
	uc.enqueueEmbedding(ctx, authID)
	return nil
}

func (uc *UseCase) CompleteProfile(ctx context.Context, authID uint64, input CompleteProfileInput) (*CandidateProfileDetail, error) {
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

	candidateType := strings.ToLower(strings.TrimSpace(roleName))
	profile, err := NewCandidateProfile(authID, candidateType, input)
	if err != nil {
		return nil, err
	}

	if RequiresAcademicProfile(candidateType) && input.Academic == nil {
		return nil, errorsx.BadRequest("Los datos académicos son obligatorios para estudiantes y egresados")
	}

	match, err := NewCandidateMatch(authID, input.PreferredModalityID, input.PreferredJobTypeID, input.ExpectedSalary, input.ReceiveRecommendations)
	if err != nil {
		return nil, err
	}

	existingID, err := uc.repo.GetProfileIDByAuthID(ctx, authID)
	if err != nil {
		return nil, err
	}
	if existingID != 0 {
		return nil, errorsx.Conflict("El perfil de candidato ya fue completado")
	}

	err = uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.CreateProfile(ctx, profile); err != nil {
			return err
		}

		if RequiresAcademicProfile(candidateType) {
			academic, err := NewAcademicProfile(profile.ID, input.Academic)
			if err != nil {
				return err
			}
			if err := txRepo.CreateAcademicProfile(ctx, academic); err != nil {
				return err
			}
		}

		if err := txRepo.CreateCandidateMatch(ctx, match); err != nil {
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

	invalidateProfileCache(ctx, uc.rd, authID)
	uc.enqueueEmbedding(ctx, authID)

	return uc.GetByAuthID(ctx, authID)
}

func (uc *UseCase) UpdateProfile(ctx context.Context, authID uint64, input UpdateProfileInput) error {
	if authID == 0 {
		return errorsx.BadRequest("ID de autenticación inválido")
	}

	if existing, err := uc.repo.GetByAuthID(ctx, authID); err != nil {
		return err
	} else if existing != nil && utils.IsDemoEmail(existing.Email) {
		return errorsx.Forbidden("Las cuentas de demostración no pueden modificar sus datos de perfil")
	}

	profileData, err := BuildCandidateUpdateData(input)
	if err != nil {
		return err
	}

	academicData := BuildAcademicUpdateData(input.Academic)
	matchData := BuildMatchUpdateData(input)

	if len(profileData) == 0 && len(academicData) == 0 && len(matchData) == 0 {
		return errorsx.BadRequest("No se enviaron campos para actualizar")
	}

	profileID, err := uc.repo.GetProfileIDByAuthID(ctx, authID)
	if err != nil {
		return err
	}
	if profileID == 0 {
		return errorsx.NotFound("Perfil de candidato no encontrado")
	}

	err = uc.repo.WithTransaction(func(txRepo Repository) error {
		if len(profileData) > 0 {
			if err := txRepo.UpdateProfile(ctx, authID, profileData); err != nil {
				return err
			}
		}

		if len(academicData) > 0 {
			if err := txRepo.UpdateAcademicProfile(ctx, profileID, academicData); err != nil {
				return err
			}
		}

		if len(matchData) > 0 {
			if err := txRepo.UpsertCandidateMatch(ctx, authID, matchData); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	invalidateProfileCache(ctx, uc.rd, authID)
	uc.enqueueEmbedding(ctx, authID)

	return nil
}

func (uc *UseCase) UploadAvatar(ctx context.Context, authID uint64, slug string, path string, mimeType string, size int64) error {
	if err := uc.rejectIfDemoUser(ctx, authID); err != nil {
		return err
	}
	optimizedPath, optimizedSize, optErr := utils.OptimizeImage(path)
	if optErr == nil && optimizedPath != "" {
		path = optimizedPath
		size = optimizedSize
		mimeType = "image/jpeg"
	}

	file, err := NewFile(authID, slug, path, mimeType, size, true)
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

	invalidateProfileCache(ctx, uc.rd, authID)
	return nil
}

func (uc *UseCase) UploadCV(ctx context.Context, authID uint64, slug string, path string, mimeType string, size int64) error {
	if err := uc.rejectIfDemoUser(ctx, authID); err != nil {
		return err
	}
	file, err := NewFile(authID, slug, path, mimeType, size, false)
	if err != nil {
		return err
	}

	err = uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.CreateFile(ctx, file); err != nil {
			return err
		}

		return txRepo.UpdateCurriculumVitaeID(ctx, authID, file.ID)
	})
	if err != nil {
		return err
	}

	invalidateProfileCache(ctx, uc.rd, authID)
	return nil
}
