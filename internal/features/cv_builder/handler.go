package cvbuilder

import (
	"errors"
	"net/http"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/helper"
	"orrbi/internal/shared/utils"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetEngines(c *gin.Context) {
	c.JSON(http.StatusOK, h.service.GetEngineStatus())
}

func (h *Handler) Generate(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	var input GenerateCVInput
	if c.Request.ContentLength > 0 {
		if !helper.BindJSON(c, &input) {
			return
		}
	}

	res, err := h.service.GenerateFromProfile(c.Request.Context(), authID, input)
	if err != nil {
		var compErr *CompileError
		if errors.As(err, &compErr) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"error": compErr.Message,
				"log":   compErr.Log,
			})
			return
		}
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, res)
}

func (h *Handler) Compile(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	var input CompileCVInput
	if !helper.BindJSON(c, &input) {
		return
	}

	res, err := h.service.CompileCustom(c.Request.Context(), authID, input)
	if err != nil {
		var compErr *CompileError
		if errors.As(err, &compErr) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"error": compErr.Message,
				"log":   compErr.Log,
			})
			return
		}
		helper.RespondError(c, err)
		return
	}

	if input.SaveAsCV && res.Saved != nil {
		c.JSON(http.StatusCreated, res.Saved)
		return
	}

	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Disposition", `inline; filename="cv-preview.pdf"`)
	c.Data(http.StatusOK, "application/pdf", res.PDFBytes)
}
