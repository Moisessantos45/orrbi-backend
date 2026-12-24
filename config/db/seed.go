package db

import (
	"fmt"
	"orrbi/internal/models"
)

func SeedDatabase() error {
	roles := []string{
		"admin",
		"manager",
		"coordinator",
		"company",
		"student",
		"graduate",
		"external",
	}
	for _, name := range roles {
		if err := DB.FirstOrCreate(&models.Role{}, models.Role{Name: name}).Error; err != nil {
			return fmt.Errorf("error seeding role %q: %w", name, err)
		}
	}

	userStatuses := []string{
		"habilitado",
		"inhabilitado",
		"pausado",
		"pendiente",
		"en_proceso",
	}
	for _, name := range userStatuses {
		if err := DB.FirstOrCreate(&models.StatusUser{}, models.StatusUser{Name: name}).Error; err != nil {
			return fmt.Errorf("error seeding status_user %q: %w", name, err)
		}
	}

	companyStatuses := []string{
		"pendiente",
		"en_revision",
		"correcciones",
		"aprobada",
		"rechazada",
		"suspendida",
	}
	for _, name := range companyStatuses {
		if err := DB.FirstOrCreate(&models.StatusCompany{}, models.StatusCompany{Name: name}).Error; err != nil {
			return fmt.Errorf("error seeding status_company %q: %w", name, err)
		}
	}

	jobOfferStatuses := []string{
		"pendiente",
		"en_revision",
		"publicada",
		"rechazada",
		"cerrada",
	}
	for _, name := range jobOfferStatuses {
		if err := DB.FirstOrCreate(&models.StatusJobOffer{}, models.StatusJobOffer{Name: name}).Error; err != nil {
			return fmt.Errorf("error seeding status_job_offer %q: %w", name, err)
		}
	}

	postulationStatuses := []string{
		"pendiente",
		"en_revision",
		"entrevista",
		"aceptada",
		"rechazada",
		"retirada",
	}
	for _, name := range postulationStatuses {
		if err := DB.FirstOrCreate(&models.StatusPostulation{}, models.StatusPostulation{Name: name}).Error; err != nil {
			return fmt.Errorf("error seeding status_postulation %q: %w", name, err)
		}
	}

	jobModalities := []string{
		"presencial",
		"híbrido",
		"remoto",
	}
	for _, name := range jobModalities {
		if err := DB.FirstOrCreate(&models.JobModality{}, models.JobModality{Name: name}).Error; err != nil {
			return fmt.Errorf("error seeding job_modality %q: %w", name, err)
		}
	}

	jobTypes := []string{
		"prácticas",
		"servicio social",
		"becario",
		"medio tiempo",
		"tiempo completo",
		"freelance",
	}
	for _, name := range jobTypes {
		if err := DB.FirstOrCreate(&models.JobType{}, models.JobType{Name: name}).Error; err != nil {
			return fmt.Errorf("error seeding job_type %q: %w", name, err)
		}
	}

	return nil
}
