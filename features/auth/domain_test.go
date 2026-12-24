package auth

import "testing"

func TestPublicRoleValidation(t *testing.T) {
	for _, r := range []string{"student", "graduate", "external", "company", " STUDENT "} {
		if !IsPublicRole(r) {
			t.Errorf("esperaba rol público válido para %q", r)
		}
	}
	for _, r := range []string{"admin", "manager", "coordinator", "", "superadmin"} {
		if IsPublicRole(r) {
			t.Errorf("rol %q no debería permitirse en registro público", r)
		}
	}
}

func TestEmailAndNewUserValidation(t *testing.T) {
	user, err := NewUser("  A@UAS.MX ", "secret123", 1, 1)
	if err != nil {
		t.Fatalf("esperaba usuario válido para correo corto: %v", err)
	}
	if user.Email != "a@uas.mx" {
		t.Fatalf("esperaba correo normalizado 'a@uas.mx', obtuve %q", user.Email)
	}

	if _, err := NewUser("invalido", "secret123", 1, 1); err == nil {
		t.Fatal("esperaba error por correo inválido")
	}
	if _, err := NewUser("test@uas.mx", "123", 1, 1); err == nil {
		t.Fatal("esperaba error por contraseña menor a 6 caracteres")
	}
	if _, err := NewUser("test@uas.mx", "secret123", 0, 1); err == nil {
		t.Fatal("esperaba error por roleID 0")
	}
}
