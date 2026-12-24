package postulation

import "testing"

func TestCandidateEligibilityForOffer(t *testing.T) {
	offer := OfferApplySnapshot{
		ForStudents:  true,
		ForGraduates: false,
		ForExternals: false,
	}

	if !IsCandidateEligibleForOffer("student", offer) {
		t.Fatal("estudiante debería ser elegible")
	}
	if IsCandidateEligibleForOffer("graduate", offer) {
		t.Fatal("egresado no debería ser elegible")
	}
	if IsCandidateEligibleForOffer("external", offer) {
		t.Fatal("externo no debería ser elegible")
	}
}

func TestNewPostulationRequiresCVAndValidRating(t *testing.T) {
	if _, err := NewPostulation(1, 2, 1, nil, "Hola"); err == nil {
		t.Fatal("esperaba error sin CV")
	}

	cvID := uint64(9)
	if _, err := NewPostulation(1, 2, 1, &cvID, "Carta"); err != nil {
		t.Fatalf("esperaba postulación válida: %v", err)
	}

	bad := 6
	if err := ValidateRating(&bad); err == nil {
		t.Fatal("esperaba error con rating fuera de 1..5")
	}
	ok := 5
	if err := ValidateRating(&ok); err != nil {
		t.Fatalf("rating 5 debería ser válido: %v", err)
	}
}
