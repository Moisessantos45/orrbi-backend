package staff

import "testing"

func TestRolePermissionsAndReviewRules(t *testing.T) {
	if !IsStaffManagerRole("admin") || !IsStaffManagerRole("manager") {
		t.Fatal("admin y manager deberían tener permisos de gestión")
	}
	if IsStaffManagerRole("coordinator") {
		t.Fatal("coordinator no debería tener permisos de gestión de staff")
	}
	if !IsAnyStaffRole("coordinator") {
		t.Fatal("coordinator debería ser rol de staff válido")
	}
	if !RequiresReviewComment(StatusCompanyCorrections) || !RequiresReviewComment(StatusCompanyRejected) || !RequiresReviewComment(StatusCompanySuspended) {
		t.Fatal("correcciones, rechazada y suspendida deben exigir comentario")
	}
	if RequiresReviewComment(StatusCompanyApproved) {
		t.Fatal("aprobada no debería exigir comentario obligatorio")
	}
}
