package test

import (
	"orrbi/internal/shared/utils"
	"testing"
)

func TestIsDemoEmailDefaults(t *testing.T) {
	t.Setenv("DEMO_EMAIL_DOMAINS", "")

	cases := []struct {
		email string
		want  bool
	}{
		{"profesor@demo.orrbi.local", true},
		{"MANAGER@ORRBI.TEST", true},
		{"demostenes@gmail.com", false},
		{"test@uaslp.mx", false},
		{"", false},
	}

	for _, tc := range cases {
		if got := utils.IsDemoEmail(tc.email); got != tc.want {
			t.Errorf("IsDemoEmail(%q) = %v; esperaba %v", tc.email, got, tc.want)
		}
	}
}

func TestIsDemoEmailCustomAndDisabled(t *testing.T) {
	t.Setenv("DEMO_EMAIL_DOMAINS", "demo.uni.mx, @sandbox.orrbi")

	if !utils.IsDemoEmail("profe@demo.uni.mx") {
		t.Fatalf("esperaba true para dominio personalizado sin @")
	}
	if !utils.IsDemoEmail("coord@sandbox.orrbi") {
		t.Fatalf("esperaba true para dominio personalizado con @")
	}
	if utils.IsDemoEmail("profe@demo.orrbi.local") {
		t.Fatalf("no debía coincidir con dominio default cuando DEMO_EMAIL_DOMAINS está sobreescrito")
	}

	t.Setenv("DEMO_EMAIL_DOMAINS", "off")
	if utils.IsDemoEmail("profe@demo.orrbi.local") {
		t.Fatalf("esperaba false cuando DEMO_EMAIL_DOMAINS=off")
	}
}
