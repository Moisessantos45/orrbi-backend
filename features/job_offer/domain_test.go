package joboffer

import "testing"

func TestValidateCoordinatesByModality(t *testing.T) {
	lat := 24.8091
	lng := -107.3940

	if err := ValidateCoordinates("remoto", nil, nil); err != nil {
		t.Fatalf("remoto debería permitir coordenadas nulas: %v", err)
	}
	if err := ValidateCoordinates("presencial", nil, nil); err == nil {
		t.Fatal("presencial debería exigir coordenadas")
	}
	if err := ValidateCoordinates("híbrido", &lat, nil); err == nil {
		t.Fatal("debería rechazar latitud sin longitud")
	}
	if err := ValidateCoordinates("presencial", &lat, &lng); err != nil {
		t.Fatalf("coordenadas válidas fallaron: %v", err)
	}
}

func TestNewJobOfferAudienceAndSalaryValidation(t *testing.T) {
	minSal := 20000.0
	maxSal := 10000.0

	_, err := NewJobOffer(1, 1, 1, "remoto", CreateJobOfferInput{
		JobModalityID:   1,
		JobTypeID:       1,
		Title:           "Backend Go",
		Description:     "Desarrollo de microservicios en Go",
		PublicationDate: "2026-01-01",
		ExpirationDate:  "2026-02-01",
	})
	if err == nil {
		t.Fatal("esperaba error si no hay ninguna audiencia seleccionada")
	}

	_, err = NewJobOffer(1, 1, 1, "remoto", CreateJobOfferInput{
		JobModalityID:   1,
		JobTypeID:       1,
		Title:           "Backend Go",
		Description:     "Desarrollo de microservicios en Go",
		ForStudents:     true,
		SalaryMin:       &minSal,
		SalaryMax:       &maxSal,
		PublicationDate: "2026-01-01",
		ExpirationDate:  "2026-02-01",
	})
	if err == nil {
		t.Fatal("esperaba error si salary_max < salary_min")
	}
}
