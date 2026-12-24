package db

import (
	"fmt"
	"log"
	"orrbi/internal/models"
	"os"
)

func InitializeDatabase() error {
	if DB == nil {
		return fmt.Errorf("database not initialized")
	}

	prod := os.Getenv("GO_ENV")
	if prod == "prod" {
		fmt.Println("Running in production mode, skipping database migration")
		return nil
	}

	log.Println("Running in development mode, performing database migration")

	// Habilitar extensiones de PostgreSQL antes de migrar tablas con columnas geography/vector
	// if err := DB.Exec("CREATE EXTENSION IF NOT EXISTS postgis").Error; err != nil {
	// 	return fmt.Errorf("error enabling postgis extension: %v", err)
	// }
	// if err := DB.Exec("CREATE EXTENSION IF NOT EXISTS vector").Error; err != nil {
	// 	return fmt.Errorf("error enabling pgvector extension: %v", err)
	// }

	// Migrar el resto de los modelos (incluye los lookup que ya existen, se saltan)
	if err := DB.AutoMigrate(models.Models...); err != nil {
		return fmt.Errorf("error migrating database: %v", err)
	}

	// Índices HNSW para búsquedas vectoriales por similitud coseno
	vectorIndexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_job_offer_vectors_hnsw
		 ON job_offer_vectors USING hnsw (embedding vector_cosine_ops)`,
		`CREATE INDEX IF NOT EXISTS idx_candidate_matches_interest_hnsw
		 ON candidate_matches USING hnsw (interest_vector vector_cosine_ops)`,
		`CREATE INDEX IF NOT EXISTS idx_job_offers_location_gist
		 ON job_offers USING GIST (location)`,
	}
	for _, stmt := range vectorIndexes {
		if err := DB.Exec(stmt).Error; err != nil {
			return fmt.Errorf("error creating vector index: %v", err)
		}
	}

	if err := SeedDatabase(); err != nil {
		return fmt.Errorf("error seeding database: %v", err)
	}

	return nil
}
