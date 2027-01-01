package catalog

import (
	"net/http"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/helper"
	"orrbi/internal/shared/utils"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	s Service
}

func NewHandler(s Service) *Handler {
	return &Handler{s: s}
}

func parseOptionalUintQuery(c *gin.Context, name string) (uint64, bool) {
	raw := c.Query(name)
	if raw == "" {
		return 0, true
	}
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest("Parámetro de filtro inválido"))
		return 0, false
	}
	return id, true
}

func parseIncludeInactive(c *gin.Context) bool {
	v := strings.ToLower(strings.TrimSpace(c.Query("include_inactive")))
	if v != "true" && v != "1" {
		return false
	}
	role := strings.ToLower(strings.TrimSpace(c.GetString("userRole")))
	return role == "admin" || role == "manager" || role == "coordinator"
}

func (h *Handler) ListCountries(c *gin.Context) {
	p, err := utils.ParsePagination(c)
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}
	search := c.Query("search")
	if search == "" {
		search = c.Query("q")
	}
	result, err := h.s.ListCountries(c.Request.Context(), search, parseIncludeInactive(c), p.Page, p.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result.Data, "paginate": result.Paginate, "success": true})
}

func (h *Handler) CreateCountry(c *gin.Context) {
	var req CreateNameInput
	if !helper.BindJSON(c, &req) {
		return
	}
	item, err := h.s.CreateCountry(c.Request.Context(), req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": item, "success": true})
}

func (h *Handler) UpdateCountry(c *gin.Context) {
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	var req UpdateNameInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.UpdateCountry(c.Request.Context(), id, req); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "País actualizado exitosamente", "success": true})
}

func (h *Handler) SetCountryActive(c *gin.Context) {
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	var req SetActiveInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.SetCountryActive(c.Request.Context(), id, *req.Active); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Estatus de país actualizado exitosamente", "success": true})
}

func (h *Handler) ListStates(c *gin.Context) {
	countryID, ok := parseOptionalUintQuery(c, "country_id")
	if !ok {
		return
	}
	p, err := utils.ParsePagination(c)
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}
	search := c.Query("search")
	if search == "" {
		search = c.Query("q")
	}
	result, err := h.s.ListStates(c.Request.Context(), countryID, search, parseIncludeInactive(c), p.Page, p.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result.Data, "paginate": result.Paginate, "success": true})
}

func (h *Handler) CreateState(c *gin.Context) {
	var req CreateStateInput
	if !helper.BindJSON(c, &req) {
		return
	}
	item, err := h.s.CreateState(c.Request.Context(), req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": item, "success": true})
}

func (h *Handler) UpdateState(c *gin.Context) {
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	var req UpdateStateInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.UpdateState(c.Request.Context(), id, req); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Estado actualizado exitosamente", "success": true})
}

func (h *Handler) SetStateActive(c *gin.Context) {
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	var req SetActiveInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.SetStateActive(c.Request.Context(), id, *req.Active); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Estatus de estado actualizado exitosamente", "success": true})
}

func (h *Handler) ListCities(c *gin.Context) {
	stateID, ok := parseOptionalUintQuery(c, "state_id")
	if !ok {
		return
	}
	p, err := utils.ParsePagination(c)
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}
	search := c.Query("search")
	if search == "" {
		search = c.Query("q")
	}
	result, err := h.s.ListCities(c.Request.Context(), stateID, search, parseIncludeInactive(c), p.Page, p.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result.Data, "paginate": result.Paginate, "success": true})
}

func (h *Handler) CreateCity(c *gin.Context) {
	var req CreateCityInput
	if !helper.BindJSON(c, &req) {
		return
	}
	item, err := h.s.CreateCity(c.Request.Context(), req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": item, "success": true})
}

func (h *Handler) UpdateCity(c *gin.Context) {
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	var req UpdateCityInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.UpdateCity(c.Request.Context(), id, req); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Ciudad actualizada exitosamente", "success": true})
}

func (h *Handler) SetCityActive(c *gin.Context) {
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	var req SetActiveInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.SetCityActive(c.Request.Context(), id, *req.Active); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Estatus de ciudad actualizado exitosamente", "success": true})
}

func (h *Handler) ListCampuses(c *gin.Context) {
	items, err := h.s.ListCampuses(c.Request.Context(), parseIncludeInactive(c))
	if err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "success": true})
}

func (h *Handler) CreateCampus(c *gin.Context) {
	var req CreateNameInput
	if !helper.BindJSON(c, &req) {
		return
	}
	item, err := h.s.CreateCampus(c.Request.Context(), req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": item, "success": true})
}

func (h *Handler) UpdateCampus(c *gin.Context) {
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	var req UpdateNameInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.UpdateCampus(c.Request.Context(), id, req); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Campus actualizado exitosamente", "success": true})
}

func (h *Handler) SetCampusActive(c *gin.Context) {
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	var req SetActiveInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.SetCampusActive(c.Request.Context(), id, *req.Active); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Estatus de campus actualizado exitosamente", "success": true})
}

func (h *Handler) ListFaculties(c *gin.Context) {
	items, err := h.s.ListFaculties(c.Request.Context(), parseIncludeInactive(c))
	if err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "success": true})
}

func (h *Handler) CreateFaculty(c *gin.Context) {
	var req CreateNameInput
	if !helper.BindJSON(c, &req) {
		return
	}
	item, err := h.s.CreateFaculty(c.Request.Context(), req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": item, "success": true})
}

func (h *Handler) UpdateFaculty(c *gin.Context) {
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	var req UpdateNameInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.UpdateFaculty(c.Request.Context(), id, req); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Facultad actualizada exitosamente", "success": true})
}

func (h *Handler) SetFacultyActive(c *gin.Context) {
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	var req SetActiveInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.SetFacultyActive(c.Request.Context(), id, *req.Active); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Estatus de facultad actualizado exitosamente", "success": true})
}

func (h *Handler) ListCareers(c *gin.Context) {
	facultyID, ok := parseOptionalUintQuery(c, "faculty_id")
	if !ok {
		return
	}
	items, err := h.s.ListCareers(c.Request.Context(), facultyID, parseIncludeInactive(c))
	if err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "success": true})
}

func (h *Handler) CreateCareer(c *gin.Context) {
	var req CreateCareerInput
	if !helper.BindJSON(c, &req) {
		return
	}
	item, err := h.s.CreateCareer(c.Request.Context(), req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": item, "success": true})
}

func (h *Handler) UpdateCareer(c *gin.Context) {
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	var req UpdateCareerInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.UpdateCareer(c.Request.Context(), id, req); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Carrera actualizada exitosamente", "success": true})
}

func (h *Handler) SetCareerActive(c *gin.Context) {
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	var req SetActiveInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.SetCareerActive(c.Request.Context(), id, *req.Active); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Estatus de carrera actualizado exitosamente", "success": true})
}

func (h *Handler) ListPositions(c *gin.Context) {
	items, err := h.s.ListPositions(c.Request.Context(), parseIncludeInactive(c))
	if err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "success": true})
}

func (h *Handler) CreatePosition(c *gin.Context) {
	var req CreateNameInput
	if !helper.BindJSON(c, &req) {
		return
	}
	item, err := h.s.CreatePosition(c.Request.Context(), req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": item, "success": true})
}

func (h *Handler) UpdatePosition(c *gin.Context) {
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	var req UpdateNameInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.UpdatePosition(c.Request.Context(), id, req); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Puesto actualizado exitosamente", "success": true})
}

func (h *Handler) SetPositionActive(c *gin.Context) {
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	var req SetActiveInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.SetPositionActive(c.Request.Context(), id, *req.Active); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Estatus de puesto actualizado exitosamente", "success": true})
}

func (h *Handler) ListLanguages(c *gin.Context) {
	items, err := h.s.ListLanguages(c.Request.Context(), parseIncludeInactive(c))
	if err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "success": true})
}

func (h *Handler) CreateLanguage(c *gin.Context) {
	var req CreateNameInput
	if !helper.BindJSON(c, &req) {
		return
	}
	item, err := h.s.CreateLanguage(c.Request.Context(), req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": item, "success": true})
}

func (h *Handler) UpdateLanguage(c *gin.Context) {
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	var req UpdateNameInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.UpdateLanguage(c.Request.Context(), id, req); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Idioma actualizado exitosamente", "success": true})
}

func (h *Handler) SetLanguageActive(c *gin.Context) {
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	var req SetActiveInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.SetLanguageActive(c.Request.Context(), id, *req.Active); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Estatus de idioma actualizado exitosamente", "success": true})
}

func (h *Handler) ListSkills(c *gin.Context) {
	p, err := utils.ParsePagination(c)
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}
	search := c.Query("q")
	if search == "" {
		search = c.Query("search")
	}
	result, err := h.s.ListSkills(c.Request.Context(), c.Query("category"), search, parseIncludeInactive(c), p.Page, p.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result.Data, "paginate": result.Paginate, "success": true})
}

func (h *Handler) CreateSkill(c *gin.Context) {
	var req CreateSkillInput
	if !helper.BindJSON(c, &req) {
		return
	}
	item, err := h.s.CreateSkill(c.Request.Context(), req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": item, "success": true})
}

func (h *Handler) UpdateSkill(c *gin.Context) {
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	var req UpdateSkillInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.UpdateSkill(c.Request.Context(), id, req); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Habilidad actualizada exitosamente", "success": true})
}

func (h *Handler) SetSkillActive(c *gin.Context) {
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	var req SetActiveInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.SetSkillActive(c.Request.Context(), id, *req.Active); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Estatus de habilidad actualizado exitosamente", "success": true})
}

func (h *Handler) ListJobModalities(c *gin.Context) {
	items, err := h.s.ListJobModalities(c.Request.Context(), parseIncludeInactive(c))
	if err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "success": true})
}

func (h *Handler) ListJobTypes(c *gin.Context) {
	items, err := h.s.ListJobTypes(c.Request.Context(), parseIncludeInactive(c))
	if err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "success": true})
}
