package test

import (
	"orrbi/internal/features/auth"
	"orrbi/internal/features/staff"
	"strings"
	"testing"
)

func TestNewLoginLog(t *testing.T) {
	uid := uint64(42)
	longUA := strings.Repeat("A", 600)

	entry := auth.NewLoginLog(&uid, "  Alumno@Uni.MX ", " Student ", "mobile", auth.LoginMetadata{
		IPAddress: " 192.168.1.10 ",
		UserAgent: longUA,
	}, true, "ignored_reason")

	if entry.AuthID == nil || *entry.AuthID != 42 {
		t.Fatalf("AuthID inesperado: %v", entry.AuthID)
	}
	if entry.Email != "alumno@uni.mx" || entry.RoleName != "student" || entry.Platform != "mobile" {
		t.Fatalf("normalización inesperada: %+v", entry)
	}
	if entry.FailureReason != "" {
		t.Fatalf("FailureReason debe quedar vacío en login exitoso, recibido %q", entry.FailureReason)
	}
	if len(entry.UserAgent) != 500 {
		t.Fatalf("UserAgent debe truncarse a 500 caracteres, recibido %d", len(entry.UserAgent))
	}

	failed := auth.NewLoginLog(nil, "unknown@uni.mx", "", "other", auth.LoginMetadata{
		IPAddress: "10.0.0.1",
		UserAgent: "curl/8.0",
	}, false, auth.FailureInvalidCredentials)

	if failed.Success || failed.FailureReason != auth.FailureInvalidCredentials || failed.Platform != "web" {
		t.Fatalf("login fallido inesperado: %+v", failed)
	}
}

func TestValidateLoginLogFilterAndDates(t *testing.T) {
	from, err := staff.ParseLoginDateBound("2026-12-01", false)
	if err != nil || from == nil {
		t.Fatalf("error parseando fecha inicial: %v", err)
	}
	to, err := staff.ParseLoginDateBound("2026-12-30", true)
	if err != nil || to == nil {
		t.Fatalf("error parseando fecha final: %v", err)
	}

	valid, err := staff.ValidateLoginLogFilter(staff.LoginLogFilter{
		Role:     " Graduate ",
		Platform: " WEB ",
		From:     from,
		To:       to,
	})
	if err != nil {
		t.Fatalf("no se esperaba error con filtro válido: %v", err)
	}
	if valid.Role != "graduate" || valid.Platform != "web" {
		t.Fatalf("filtro normalizado inesperado: %+v", valid)
	}

	if _, err := staff.ValidateLoginLogFilter(staff.LoginLogFilter{Role: "superadmin"}); err == nil {
		t.Fatalf("se esperaba error por rol desconocido")
	}
	if _, err := staff.ValidateLoginLogFilter(staff.LoginLogFilter{Platform: "desktop"}); err == nil {
		t.Fatalf("se esperaba error por plataforma inválida")
	}
	if _, err := staff.ValidateLoginLogFilter(staff.LoginLogFilter{From: to, To: from}); err == nil {
		t.Fatalf("se esperaba error cuando to < from")
	}
}
