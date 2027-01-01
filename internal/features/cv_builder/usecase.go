package cvbuilder

import (
	"context"
	"fmt"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/utils"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const candidateProfileCachePrefix = "candidate_profile_"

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

func (uc *UseCase) GetEngineStatus() EngineStatus {
	return EngineStatus{
		Typst:     IsEngineEnabled(EngineTypst),
		Latex:     IsEngineEnabled(EngineLatex),
		Templates: []string{TemplateHarvard, TemplateModern},
	}
}

func (uc *UseCase) invalidateCandidateCache(ctx context.Context, authID uint64) {
	if uc.rd == nil {
		return
	}
	_ = uc.rd.Del(ctx, fmt.Sprintf("%s%d", candidateProfileCachePrefix, authID)).Err()
}

func sourceFilename(engine string) string {
	if engine == EngineLatex {
		return "main.tex"
	}
	return "main.typ"
}

func compileDocument(ctx context.Context, engine string, source string) ([]byte, error) {
	jobDir, err := os.MkdirTemp("", "orrbi-cv-*")
	if err != nil {
		return nil, errorsx.Internal("No se pudo crear el directorio temporal de compilación", err)
	}
	defer os.RemoveAll(jobDir)

	srcName := sourceFilename(engine)
	srcPath := filepath.Join(jobDir, srcName)
	if err := os.WriteFile(srcPath, []byte(source), 0644); err != nil {
		return nil, errorsx.Internal("No se pudo escribir el código fuente del CV", err)
	}

	compileLog, err := RunCompiler(ctx, engine, jobDir, srcName)
	if err != nil {
		logOut := strings.TrimSpace(compileLog)
		if logOut == "" {
			logOut = err.Error()
		}
		return nil, &CompileError{
			Message: "Error al compilar el documento CV",
			Log:     logOut,
		}
	}

	pdfPath := filepath.Join(jobDir, "main.pdf")
	pdfBytes, err := os.ReadFile(pdfPath)
	if err != nil || len(pdfBytes) == 0 {
		return nil, &CompileError{
			Message: "El compilador no generó el archivo PDF",
			Log:     strings.TrimSpace(compileLog),
		}
	}

	return pdfBytes, nil
}

func persistCVPDF(pdfBytes []byte) (string, string, error) {
	appDir, err := utils.AppDir()
	if err != nil {
		return "", "", fmt.Errorf("app dir: %w", err)
	}

	uploadsDir := filepath.Clean(filepath.Join(appDir, "cmd", "uploads", "candidates", "cvs"))
	if err := os.MkdirAll(uploadsDir, 0755); err != nil {
		return "", "", fmt.Errorf("mkdir: %w", err)
	}

	slug := uuid.New().String()
	dst := filepath.Clean(filepath.Join(uploadsDir, slug+".pdf"))
	if err := os.WriteFile(dst, pdfBytes, 0644); err != nil {
		return "", "", fmt.Errorf("write pdf: %w", err)
	}

	return slug, dst, nil
}

func (uc *UseCase) saveCompiledCV(ctx context.Context, authID uint64, pdfBytes []byte, engine string, template string) (*GeneratedCVResponse, error) {
	slug, dst, err := persistCVPDF(pdfBytes)
	if err != nil {
		return nil, errorsx.Internal("No se pudo almacenar el PDF generado", err)
	}

	fileEntity, err := NewCVFile(authID, slug, dst, int64(len(pdfBytes)))
	if err != nil {
		_ = utils.DeleteFile(dst)
		return nil, err
	}

	err = uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.CreateFile(ctx, fileEntity); err != nil {
			return err
		}
		return txRepo.UpdateCurriculumVitaeID(ctx, authID, fileEntity.ID)
	})
	if err != nil {
		_ = utils.DeleteFile(dst)
		return nil, err
	}

	uc.invalidateCandidateCache(ctx, authID)

	return &GeneratedCVResponse{
		FileID:             fileEntity.ID,
		Slug:               fileEntity.Slug,
		CurriculumVitaeURL: utils.BuildPrivateStorageURL(fileEntity.Slug),
		Engine:             engine,
		Template:           template,
		Size:               fileEntity.Size,
	}, nil
}

func (uc *UseCase) GenerateFromProfile(ctx context.Context, authID uint64, input GenerateCVInput) (*GeneratedCVResponse, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	engine, err := ResolveEngine(input.Engine)
	if err != nil {
		return nil, err
	}

	template, err := ResolveTemplate(input.Template)
	if err != nil {
		return nil, err
	}

	data, err := uc.repo.GetCandidateCVData(ctx, authID)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, errorsx.NotFound("Debes completar tu perfil de candidato antes de generar tu CV")
	}

	source := RenderCVSource(engine, template, *data)
	if utils.IsDemoEmail(data.Email) {
		return nil, errorsx.Forbidden("Las cuentas de demostración no pueden sobrescribir su CV")
	}

	pdfBytes, err := compileDocument(ctx, engine, source)
	if err != nil {
		return nil, err
	}

	return uc.saveCompiledCV(ctx, authID, pdfBytes, engine, template)
}

func (uc *UseCase) CompileCustom(ctx context.Context, authID uint64, input CompileCVInput) (*CompilePreviewResult, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	engine, err := ResolveEngine(input.Engine)
	if err != nil {
		return nil, err
	}
	if engine == EngineLatex {
		return nil, errorsx.BadRequest("La compilación de código fuente personalizado solo está habilitada para Typst")
	}

	if strings.TrimSpace(input.Content) == "" {
		return nil, errorsx.BadRequest("El contenido del documento es requerido")
	}

	if err := ValidateSource(engine, input.Content); err != nil {
		return nil, errorsx.BadRequest(err.Error())
	}

	pdfBytes, err := compileDocument(ctx, engine, input.Content)
	if err != nil {
		return nil, err
	}

	if !input.SaveAsCV {
		return &CompilePreviewResult{
			PDFBytes: pdfBytes,
		}, nil
	}

	email, err := uc.repo.GetAuthEmailByID(ctx, authID)
	if err != nil {
		return nil, err
	}
	if utils.IsDemoEmail(email) {
		return nil, errorsx.Forbidden("Las cuentas de demostración no pueden guardar cambios en su CV")
	}

	saved, err := uc.saveCompiledCV(ctx, authID, pdfBytes, engine, "")
	if err != nil {
		return nil, err
	}

	return &CompilePreviewResult{
		PDFBytes: pdfBytes,
		Saved:    saved,
	}, nil
}
