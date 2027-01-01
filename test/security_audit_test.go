package test

import (
	"net/http"
	"net/http/httptest"
	"orrbi/config/db"
	"orrbi/internal/features/candidate"
	"orrbi/internal/features/company"
	cvbuilder "orrbi/internal/features/cv_builder"
	"orrbi/internal/features/match"
	"orrbi/internal/features/staff"
	"orrbi/internal/shared/middleware"
	"orrbi/internal/shared/utils"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestStorageURLAndVisibilityFlags(t *testing.T) {
	t.Setenv("GO_ENV", "dev")
	t.Setenv("HOST_API_DEV", "http://localhost:8080")

	pubURL := utils.BuildEvidenceURL("abc-123")
	privURL := utils.BuildPrivateStorageURL("cv-999")

	if pubURL != "http://localhost:8080/api/v1/storage/public/abc-123" {
		t.Fatalf("unexpected public URL: %s", pubURL)
	}
	if privURL != "http://localhost:8080/api/v1/storage/cv-999" {
		t.Fatalf("unexpected private URL: %s", privURL)
	}

	avatarFile, err := candidate.NewFile(1, "s1", "/tmp/a.jpg", "image/jpeg", 1024, true)
	if err != nil || !avatarFile.IsPublic {
		t.Fatalf("expected candidate avatar to be public, err=%v", err)
	}
	cvFile, err := candidate.NewFile(1, "s2", "/tmp/c.pdf", "application/pdf", 2048, false)
	if err != nil || cvFile.IsPublic {
		t.Fatalf("expected candidate CV to be private, err=%v", err)
	}
	builderCV, err := cvbuilder.NewCVFile(1, "s3", "/tmp/b.pdf", 2048)
	if err != nil || builderCV.IsPublic {
		t.Fatalf("expected cv_builder CV to be private, err=%v", err)
	}
	companyLogo, err := company.NewFile(1, "s4", "/tmp/l.png", "image/png", 512)
	if err != nil || !companyLogo.IsPublic {
		t.Fatalf("expected company logo to be public, err=%v", err)
	}
	staffAvatar, err := staff.NewFile(1, "s5", "/tmp/sa.png", "image/png", 512)
	if err != nil || !staffAvatar.IsPublic {
		t.Fatalf("expected staff avatar to be public, err=%v", err)
	}
}

func TestCVBuilderSourceValidation(t *testing.T) {
	if err := cvbuilder.ValidateSource(cvbuilder.EngineTypst, `#import "@preview/../secret:0.1.0": *`); err == nil {
		t.Fatal("expected Typst path traversal in package name to be rejected")
	}
	if err := cvbuilder.ValidateSource(cvbuilder.EngineTypst, `#import "@custom/pkg:0.1.0": *`); err == nil {
		t.Fatal("expected non-preview Typst namespace to be rejected")
	}
	if err := cvbuilder.ValidateSource(cvbuilder.EngineLatex, `\documentclass{article}\begin{document}^^77rite\end{document}`); err == nil {
		t.Fatal("expected TeX hex escape notation to be rejected")
	}
	if err := cvbuilder.ValidateSource(cvbuilder.EngineLatex, `\csname input\endcsname{secret}`); err == nil {
		t.Fatal("expected csname primitive to be rejected")
	}
	if err := cvbuilder.ValidateSource(cvbuilder.EngineLatex, `\input{C:/Windows/win.ini}`); err == nil {
		t.Fatal("expected Windows absolute path in LaTeX to be rejected")
	}
}

func TestIdempotencyKeyValidation(t *testing.T) {
	if !middleware.IsValidIdempotencyKey("req-12345678") {
		t.Fatal("expected valid idempotency key to pass")
	}
	if middleware.IsValidIdempotencyKey("short") {
		t.Fatal("expected short idempotency key to fail")
	}
	if middleware.IsValidIdempotencyKey(strings.Repeat("a", 129)) {
		t.Fatal("expected oversized idempotency key to fail")
	}
	if middleware.IsValidIdempotencyKey("bad key with spaces") {
		t.Fatal("expected key with spaces to fail")
	}
}

func TestPaginationMaxPageSize(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w1 := httptest.NewRecorder()
	c1, _ := gin.CreateTestContext(w1)
	c1.Request = httptest.NewRequest(http.MethodGet, "/items?page=1&page_size=100", nil)
	p, err := utils.ParsePagination(c1)
	if err != nil || p.PageSize != 100 {
		t.Fatalf("expected page_size=100 to succeed, got p=%+v err=%v", p, err)
	}

	w2 := httptest.NewRecorder()
	c2, _ := gin.CreateTestContext(w2)
	c2.Request = httptest.NewRequest(http.MethodGet, "/items?page=1&page_size=1000", nil)
	if _, err := utils.ParsePagination(c2); err == nil {
		t.Fatal("expected page_size=1000 to be rejected")
	}
}

func TestSanitizeEmailHeaderCRLF(t *testing.T) {
	dirty := "Vacante Dev\r\nBcc: attacker@evil.com\nSubject: Fake"
	clean := utils.SanitizeEmailHeader(dirty)
	if strings.ContainsAny(clean, "\r\n") {
		t.Fatalf("expected CR/LF to be stripped, got %q", clean)
	}
}

func TestMatchExplanationMasksHiddenSalary(t *testing.T) {
	minVal := 15000.0
	maxVal := 25000.0
	rawHidden := &match.MatchExplanationRaw{
		JobOfferID:     1,
		JobOfferTitle:  "Backend Go",
		CompanyName:    "Acme",
		ForStudents:    true,
		OfferSalaryMin: &minVal,
		OfferSalaryMax: &maxVal,
		ShowSalary:     false,
	}
	resHidden := match.BuildMatchExplanation(rawHidden, "student", nil, nil)
	if resHidden.Preferences.OfferSalaryMin != nil || resHidden.Preferences.OfferSalaryMax != nil {
		t.Fatalf("expected hidden salary to be nil, got min=%v max=%v", resHidden.Preferences.OfferSalaryMin, resHidden.Preferences.OfferSalaryMax)
	}

	rawVisible := *rawHidden
	rawVisible.ShowSalary = true
	resVisible := match.BuildMatchExplanation(&rawVisible, "student", nil, nil)
	if resVisible.Preferences.OfferSalaryMin == nil || *resVisible.Preferences.OfferSalaryMin != minVal {
		t.Fatalf("expected visible salary min=%v, got %v", minVal, resVisible.Preferences.OfferSalaryMin)
	}
}

func TestTwoFactorSecretEncryptionRoundTrip(t *testing.T) {
	t.Setenv("TWO_FA_ENCRYPTION_KEY", "0123456789abcdef0123456789abcdef")

	plain := "JBSWY3DPEHPK3PXP"
	enc, err := utils.EncryptTwoFactorSecret(plain)
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}
	if enc == plain || !strings.HasPrefix(enc, "enc:v1:") {
		t.Fatalf("expected encrypted secret with prefix, got %q", enc)
	}

	dec, err := utils.DecryptTwoFactorSecret(enc)
	if err != nil || dec != plain {
		t.Fatalf("decrypt failed: got %q err=%v", dec, err)
	}

	legacy, err := utils.DecryptTwoFactorSecret(plain)
	if err != nil || legacy != plain {
		t.Fatalf("legacy plaintext fallback failed: got %q err=%v", legacy, err)
	}
}

func TestPasetoKeyValidationAndStrictPurpose(t *testing.T) {
	if _, err := utils.NewPasetoMakerWithKey("too-short"); err == nil {
		t.Fatal("expected short PASETO key to be rejected")
	}

	maker, err := utils.NewPasetoMakerWithKey("12345678901234567890123456789012")
	if err != nil {
		t.Fatalf("expected 32-byte key to succeed: %v", err)
	}

	inviteToken, payload, err := maker.NewInviteToken("42", time.Hour, "student", "")
	if err != nil {
		t.Fatalf("NewInviteToken failed: %v", err)
	}
	if payload.Purpose != utils.TokenPurposeInvite {
		t.Fatalf("expected invite purpose, got %q", payload.Purpose)
	}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/protected", middleware.AuthMiddleware(maker, nil), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+inviteToken)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invite token on AuthMiddleware, got %d", w.Code)
	}

	emptyPurposeToken, err := maker.NewTokenWithPurpose("42", "web", "", time.Hour)
	if err != nil {
		t.Fatalf("NewTokenWithPurpose failed: %v", err)
	}
	req2 := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req2.Header.Set("Authorization", "Bearer "+emptyPurposeToken)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for empty purpose token on AuthMiddleware, got %d", w2.Code)
	}

	accessToken, err := maker.NewTokenWithPurpose("42", "web", utils.TokenPurposeAccess, time.Hour)
	if err != nil {
		t.Fatalf("NewTokenWithPurpose access failed: %v", err)
	}
	req3 := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req3.Header.Set("Authorization", "Bearer "+accessToken)
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid access token, got %d", w3.Code)
	}
}

func TestPostgresDSNAndRequestIDValidation(t *testing.T) {
	dsn := db.BuildPostgresDSN("db.internal", "5432", "orrbi", "p@ss:w/rd?#&", "orrbi_prod", "require")
	if !strings.Contains(dsn, "sslmode=require") {
		t.Fatalf("expected sslmode=require in DSN, got %s", dsn)
	}
	if strings.Contains(dsn, "p@ss:w/rd?#&") {
		t.Fatalf("expected special password characters to be URL-encoded in DSN, got %s", dsn)
	}

	if !middleware.IsValidRequestID("req_123.abc-456") {
		t.Fatal("expected valid request ID to pass")
	}
	if middleware.IsValidRequestID(strings.Repeat("x", 65)) {
		t.Fatal("expected >64 char request ID to fail")
	}
	if middleware.IsValidRequestID("bad\r\nid") {
		t.Fatal("expected CRLF in request ID to fail")
	}
}
