package test

import (
	"orrbi/internal/features/staff"
	"testing"
)

func TestCanModifyCandidateTypePermissionsAndDemo(t *testing.T) {
	t.Setenv("DEMO_EMAIL_DOMAINS", "@demo.orrbi.local,@orrbi.test")

	cases := []struct {
		name        string
		actorRole   string
		targetRole  string
		targetEmail string
		wantErr     bool
	}{
		{"coordinator_on_student", "coordinator", "student", "alumno@uni.mx", false},
		{"manager_on_graduate", "manager", "graduate", "egresado@uni.mx", false},
		{"admin_on_external", "admin", "external", "externo@correo.com", false},
		{"coordinator_blocked_on_demo", "coordinator", "student", "student@demo.orrbi.local", true},
		{"manager_blocked_on_demo", "manager", "student", "student@demo.orrbi.local", true},
		{"admin_allowed_on_demo", "admin", "student", "student@demo.orrbi.local", false},
		{"coordinator_blocked_on_company", "coordinator", "company", "empresa@acme.com", true},
		{"coordinator_blocked_on_staff", "coordinator", "manager", "mgr@uni.mx", true},
		{"student_blocked", "student", "student", "alumno@uni.mx", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := staff.CanModifyCandidateType(tc.actorRole, tc.targetRole, tc.targetEmail)
			if (err != nil) != tc.wantErr {
				t.Errorf("CanModifyCandidateType(%q, %q, %q) err=%v; wantErr=%v", tc.actorRole, tc.targetRole, tc.targetEmail, err, tc.wantErr)
			}
		})
	}
}

func TestValidateCandidateTypeTransition(t *testing.T) {
	year2025 := uint16(2025)
	yearInvalid := uint16(1800)
	sem8 := uint8(8)
	semInvalid := uint8(25)

	validAcademic := &staff.CandidateAcademicInput{
		CampusID:  1,
		FacultyID: 1,
		CareerID:  1,
		KeyUnique: "20201234",
	}

	t.Run("student_to_graduate_requires_graduation_year", func(t *testing.T) {
		_, _, _, err := staff.ValidateCandidateTypeTransition("student", true, staff.ChangeCandidateTypeInput{
			TargetType: "graduate",
		})
		if err == nil {
			t.Fatalf("se esperaba error al omitir graduation_year")
		}
	})

	t.Run("student_to_graduate_invalid_year", func(t *testing.T) {
		_, _, _, err := staff.ValidateCandidateTypeTransition("student", true, staff.ChangeCandidateTypeInput{
			TargetType:     "graduate",
			GraduationYear: &yearInvalid,
		})
		if err == nil {
			t.Fatalf("se esperaba error por año de egreso fuera de rango")
		}
	})

	t.Run("student_to_graduate_valid", func(t *testing.T) {
		target, gradYear, sem, err := staff.ValidateCandidateTypeTransition("student", true, staff.ChangeCandidateTypeInput{
			TargetType:     "graduate",
			GraduationYear: &year2025,
			Semester:       &sem8,
		})
		if err != nil {
			t.Fatalf("no se esperaba error: %v", err)
		}
		if target != "graduate" || gradYear == nil || *gradYear != 2025 || sem != nil {
			t.Fatalf("resultado inesperado: target=%q gradYear=%v sem=%v", target, gradYear, sem)
		}
	})

	t.Run("external_to_graduate_requires_academic_if_missing", func(t *testing.T) {
		_, _, _, err := staff.ValidateCandidateTypeTransition("external", false, staff.ChangeCandidateTypeInput{
			TargetType:     "graduate",
			GraduationYear: &year2025,
		})
		if err == nil {
			t.Fatalf("se esperaba error al faltar datos académicos")
		}
	})

	t.Run("external_to_graduate_with_academic_valid", func(t *testing.T) {
		target, gradYear, sem, err := staff.ValidateCandidateTypeTransition("external", false, staff.ChangeCandidateTypeInput{
			TargetType:     "graduate",
			GraduationYear: &year2025,
			Academic:       validAcademic,
		})
		if err != nil {
			t.Fatalf("no se esperaba error: %v", err)
		}
		if target != "graduate" || gradYear == nil || *gradYear != 2025 || sem != nil {
			t.Fatalf("resultado inesperado: target=%q gradYear=%v sem=%v", target, gradYear, sem)
		}
	})

	t.Run("graduate_to_student_valid", func(t *testing.T) {
		target, gradYear, sem, err := staff.ValidateCandidateTypeTransition("graduate", true, staff.ChangeCandidateTypeInput{
			TargetType: "student",
			Semester:   &sem8,
		})
		if err != nil {
			t.Fatalf("no se esperaba error: %v", err)
		}
		if target != "student" || gradYear != nil || sem == nil || *sem != 8 {
			t.Fatalf("resultado inesperado: target=%q gradYear=%v sem=%v", target, gradYear, sem)
		}
	})

	t.Run("graduate_to_student_invalid_semester", func(t *testing.T) {
		_, _, _, err := staff.ValidateCandidateTypeTransition("graduate", true, staff.ChangeCandidateTypeInput{
			TargetType: "student",
			Semester:   &semInvalid,
		})
		if err == nil {
			t.Fatalf("se esperaba error por semestre fuera de rango")
		}
	})

	t.Run("student_to_external_valid", func(t *testing.T) {
		target, gradYear, sem, err := staff.ValidateCandidateTypeTransition("student", true, staff.ChangeCandidateTypeInput{
			TargetType: "external",
		})
		if err != nil {
			t.Fatalf("no se esperaba error: %v", err)
		}
		if target != "external" || gradYear != nil || sem != nil {
			t.Fatalf("resultado inesperado: target=%q gradYear=%v sem=%v", target, gradYear, sem)
		}
	})

	t.Run("same_type_rejected", func(t *testing.T) {
		_, _, _, err := staff.ValidateCandidateTypeTransition("student", true, staff.ChangeCandidateTypeInput{
			TargetType: "student",
		})
		if err == nil {
			t.Fatalf("se esperaba error al intentar cambiar al mismo tipo")
		}
	})
}

func TestNewCandidateTypeLogAndAcademicProfile(t *testing.T) {
	year := uint16(2026)

	logEntry, err := staff.NewCandidateTypeLog(10, "student", "graduate", 2, &year, nil, "  Constancia de egreso verificada  ")
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if logEntry.FromType != "student" || logEntry.ToType != "graduate" || logEntry.Notes != "Constancia de egreso verificada" {
		t.Fatalf("log inesperado: %+v", logEntry)
	}

	academic, err := staff.NewCandidateAcademicProfile(5, &staff.CandidateAcademicInput{
		CampusID:  1,
		FacultyID: 2,
		CareerID:  3,
		KeyUnique: " 20210001 ",
	}, &year, nil)
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if academic.KeyUnique != "20210001" || academic.GraduationYear == nil || *academic.GraduationYear != 2026 {
		t.Fatalf("perfil académico inesperado: %+v", academic)
	}
}
