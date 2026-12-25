package analytics

import (
	"context"
	"encoding/json"
	"fmt"
	"orrbi/internal/shared/errorsx"
	"time"

	"github.com/redis/go-redis/v9"
)

const analyticsCacheTTL = 5 * time.Minute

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

func getCached[T any](ctx context.Context, rd *redis.Client, key string) (*T, bool) {
	if rd == nil {
		return nil, false
	}
	raw, err := rd.Get(ctx, key).Result()
	if err != nil || raw == "" {
		return nil, false
	}
	var out T
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, false
	}
	return &out, true
}

func setCached(ctx context.Context, rd *redis.Client, key string, val any) {
	if rd == nil {
		return
	}
	raw, err := json.Marshal(val)
	if err != nil {
		return
	}
	_ = rd.Set(ctx, key, raw, analyticsCacheTTL).Err()
}

func (uc *UseCase) requireStaff(ctx context.Context, actorAuthID uint64) error {
	if actorAuthID == 0 {
		return errorsx.BadRequest("ID de autenticación inválido")
	}
	role, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return err
	}
	if !IsStaffRole(role) {
		return errorsx.Forbidden("No tienes permisos para consultar métricas administrativas")
	}
	return nil
}

func (uc *UseCase) requireCompanyID(ctx context.Context, authID uint64) (uint64, error) {
	if authID == 0 {
		return 0, errorsx.BadRequest("ID de autenticación inválido")
	}
	companyID, err := uc.repo.GetCompanyIDByMemberAuthID(ctx, authID)
	if err != nil {
		return 0, err
	}
	if companyID == 0 {
		return 0, errorsx.Forbidden("Debes pertenecer a una empresa para consultar estas métricas")
	}
	return companyID, nil
}

func (uc *UseCase) GetStaffOverview(ctx context.Context, actorAuthID uint64) (*StaffOverview, error) {
	if err := uc.requireStaff(ctx, actorAuthID); err != nil {
		return nil, err
	}

	cacheKey := "analytics:staff:overview"
	if cached, ok := getCached[StaffOverview](ctx, uc.rd, cacheKey); ok {
		return cached, nil
	}

	data, err := uc.repo.GetStaffOverview(ctx)
	if err != nil {
		return nil, err
	}
	setCached(ctx, uc.rd, cacheKey, data)
	return data, nil
}

func (uc *UseCase) GetStaffTrends(ctx context.Context, actorAuthID uint64, fromRaw string, toRaw string, granularity string) (*StaffTrends, error) {
	if err := uc.requireStaff(ctx, actorAuthID); err != nil {
		return nil, err
	}

	filter, err := ParseTrendFilter(fromRaw, toRaw, granularity)
	if err != nil {
		return nil, err
	}

	cacheKey := fmt.Sprintf("analytics:staff:trends:%s:%s:%s", filter.Granularity, filter.From.Format("2006-01-02"), filter.To.Format("2006-01-02"))
	if cached, ok := getCached[StaffTrends](ctx, uc.rd, cacheKey); ok {
		return cached, nil
	}

	data, err := uc.repo.GetStaffTrends(ctx, filter)
	if err != nil {
		return nil, err
	}
	setCached(ctx, uc.rd, cacheKey, data)
	return data, nil
}

func (uc *UseCase) GetStaffSkillsGap(ctx context.Context, actorAuthID uint64, facultyID uint64, careerID uint64, limit int) ([]SkillGapItem, error) {
	if err := uc.requireStaff(ctx, actorAuthID); err != nil {
		return nil, err
	}

	clamped := ClampLimit(limit, DefaultSkillsGapLimit, MaxSkillsGapLimit)
	cacheKey := fmt.Sprintf("analytics:staff:skills_gap:%d:%d:%d", facultyID, careerID, clamped)
	if cached, ok := getCached[[]SkillGapItem](ctx, uc.rd, cacheKey); ok {
		return *cached, nil
	}

	items, err := uc.repo.GetStaffSkillsGap(ctx, facultyID, careerID, clamped)
	if err != nil {
		return nil, err
	}
	setCached(ctx, uc.rd, cacheKey, items)
	return items, nil
}

func (uc *UseCase) GetStaffSalaries(ctx context.Context, actorAuthID uint64, groupBy string) ([]SalaryStatItem, error) {
	if err := uc.requireStaff(ctx, actorAuthID); err != nil {
		return nil, err
	}

	normalized, err := NormalizeSalaryGroupBy(groupBy)
	if err != nil {
		return nil, err
	}

	cacheKey := fmt.Sprintf("analytics:staff:salaries:%s", normalized)
	if cached, ok := getCached[[]SalaryStatItem](ctx, uc.rd, cacheKey); ok {
		return *cached, nil
	}

	items, err := uc.repo.GetStaffSalaries(ctx, normalized)
	if err != nil {
		return nil, err
	}
	setCached(ctx, uc.rd, cacheKey, items)
	return items, nil
}

func (uc *UseCase) GetStaffGeo(ctx context.Context, actorAuthID uint64, pointsLimit int) (*StaffGeoStats, error) {
	if err := uc.requireStaff(ctx, actorAuthID); err != nil {
		return nil, err
	}

	clamped := ClampLimit(pointsLimit, DefaultGeoPointsLimit, MaxGeoPointsLimit)
	cacheKey := fmt.Sprintf("analytics:staff:geo:%d", clamped)
	if cached, ok := getCached[StaffGeoStats](ctx, uc.rd, cacheKey); ok {
		return cached, nil
	}

	data, err := uc.repo.GetStaffGeo(ctx, clamped)
	if err != nil {
		return nil, err
	}
	setCached(ctx, uc.rd, cacheKey, data)
	return data, nil
}

func (uc *UseCase) GetCompanyOverview(ctx context.Context, authID uint64) (*CompanyOverview, error) {
	companyID, err := uc.requireCompanyID(ctx, authID)
	if err != nil {
		return nil, err
	}

	cacheKey := fmt.Sprintf("analytics:company:%d:overview", companyID)
	if cached, ok := getCached[CompanyOverview](ctx, uc.rd, cacheKey); ok {
		return cached, nil
	}

	data, err := uc.repo.GetCompanyOverview(ctx, companyID)
	if err != nil {
		return nil, err
	}
	setCached(ctx, uc.rd, cacheKey, data)
	return data, nil
}

func (uc *UseCase) GetCompanyFunnel(ctx context.Context, authID uint64, offerID uint64) (*CompanyFunnel, error) {
	companyID, err := uc.requireCompanyID(ctx, authID)
	if err != nil {
		return nil, err
	}

	if offerID > 0 {
		belongs, err := uc.repo.OfferBelongsToCompany(ctx, offerID, companyID)
		if err != nil {
			return nil, err
		}
		if !belongs {
			return nil, errorsx.Forbidden("La vacante no pertenece a tu empresa")
		}
	}

	cacheKey := fmt.Sprintf("analytics:company:%d:funnel:%d", companyID, offerID)
	if cached, ok := getCached[CompanyFunnel](ctx, uc.rd, cacheKey); ok {
		return cached, nil
	}

	data, err := uc.repo.GetCompanyFunnel(ctx, companyID, offerID)
	if err != nil {
		return nil, err
	}
	setCached(ctx, uc.rd, cacheKey, data)
	return data, nil
}

func (uc *UseCase) GetCompanyTrends(ctx context.Context, authID uint64, fromRaw string, toRaw string, granularity string) (*CompanyTrends, error) {
	companyID, err := uc.requireCompanyID(ctx, authID)
	if err != nil {
		return nil, err
	}

	filter, err := ParseTrendFilter(fromRaw, toRaw, granularity)
	if err != nil {
		return nil, err
	}

	cacheKey := fmt.Sprintf("analytics:company:%d:trends:%s:%s:%s", companyID, filter.Granularity, filter.From.Format("2006-01-02"), filter.To.Format("2006-01-02"))
	if cached, ok := getCached[CompanyTrends](ctx, uc.rd, cacheKey); ok {
		return cached, nil
	}

	data, err := uc.repo.GetCompanyTrends(ctx, companyID, filter)
	if err != nil {
		return nil, err
	}
	setCached(ctx, uc.rd, cacheKey, data)
	return data, nil
}
