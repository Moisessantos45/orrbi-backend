package embeddings

import (
	"strings"
	"testing"
)

func TestBuildCandidateEmbeddingText(t *testing.T) {
	text := BuildCandidateEmbeddingText(CandidatePromptData{
		CandidateType: "student",
		CareerName:    "Ingeniería en Sistemas Inteligentes",
		Description:   "Enfoque en desarrollo backend, diseño de bases de datos y microservicios.",
		Skills: []CandidateSkillPromptItem{
			{Name: "Go", Level: 3},
			{Name: "PostgreSQL", Level: 3},
			{Name: "Docker", Level: 2},
			{Name: "Vue.js", Level: 2},
		},
		Trajectories: []CandidateTrajectoryPromptItem{
			{
				Position:    "Desarrollador Backend",
				CompanyName: "Orrbi",
				Description: "Proyecto de inventario industrial con arquitectura hexagonal y APIs REST",
			},
		},
	})

	expectedLines := []string{
		"Perfil: Estudiante de Ingeniería en Sistemas Inteligentes.",
		"Habilidades principales: Go (avanzado), PostgreSQL (avanzado), Docker (intermedio), Vue.js (intermedio).",
		"Experiencia y proyectos: Desarrollador Backend en Orrbi Proyecto de inventario industrial con arquitectura hexagonal y APIs REST.",
		"Resumen: Enfoque en desarrollo backend, diseño de bases de datos y microservicios.",
	}

	got := strings.Split(text, "\n")
	if len(got) != len(expectedLines) {
		t.Fatalf("esperaba %d líneas, obtuve %d:\n%s", len(expectedLines), len(got), text)
	}
	for i := range expectedLines {
		if got[i] != expectedLines[i] {
			t.Errorf("línea %d:\nesperado: %q\nobtenido: %q", i, expectedLines[i], got[i])
		}
	}
}

func TestBuildJobOfferEmbeddingText(t *testing.T) {
	text := BuildJobOfferEmbeddingText(JobOfferPromptData{
		Title:       "Desarrollador Backend Junior / Mid",
		Description: "Mantenimiento y diseño de microservicios de alta concurrencia y optimización de consultas SQL.",
		Skills: []JobOfferSkillPromptItem{
			{Name: "Go", IsMandatory: true},
			{Name: "PostgreSQL", IsMandatory: true},
			{Name: "Docker", IsMandatory: false},
			{Name: "Redis", IsMandatory: false},
		},
	})

	expectedLines := []string{
		"Puesto: Desarrollador Backend Junior / Mid.",
		"Requisitos indispensables: Go, PostgreSQL.",
		"Requisitos deseables: Docker, Redis.",
		"Descripción: Mantenimiento y diseño de microservicios de alta concurrencia y optimización de consultas SQL.",
	}

	got := strings.Split(text, "\n")
	if len(got) != len(expectedLines) {
		t.Fatalf("esperaba %d líneas, obtuve %d:\n%s", len(expectedLines), len(got), text)
	}
	for i := range expectedLines {
		if got[i] != expectedLines[i] {
			t.Errorf("línea %d:\nesperado: %q\nobtenido: %q", i, expectedLines[i], got[i])
		}
	}
}

func TestComputeContentHash(t *testing.T) {
	h1 := ComputeContentHash("texto a")
	h2 := ComputeContentHash("texto a")
	h3 := ComputeContentHash("texto b")

	if len(h1) != 64 {
		t.Fatalf("esperaba hash SHA-256 de 64 caracteres, obtuve %d", len(h1))
	}
	if h1 != h2 {
		t.Fatal("hashes iguales deberían coincidir")
	}
	if h1 == h3 {
		t.Fatal("hashes distintos no deberían coincidir")
	}
}
