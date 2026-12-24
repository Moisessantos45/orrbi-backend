package candidate

import "testing"

func TestResolveLanguageLevel(t *testing.T) {
	cases := []struct {
		input string
		level string
		rank  uint8
	}{
		{"a1", "A1", 1},
		{"B2", "B2", 4},
		{"c2", "C2", 6},
		{"nativo", "Nativo", 7},
		{"native", "Nativo", 7},
	}

	for _, tc := range cases {
		lvl, rank, err := ResolveLanguageLevel(tc.input)
		if err != nil {
			t.Fatalf("input %q falló inesperadamente: %v", tc.input, err)
		}
		if lvl != tc.level || rank != tc.rank {
			t.Errorf("input %q: esperaba (%s, %d), obtuve (%s, %d)", tc.input, tc.level, tc.rank, lvl, rank)
		}
	}

	if _, _, err := ResolveLanguageLevel("D1"); err == nil {
		t.Fatal("esperaba error para nivel inválido")
	}
}

func TestNewTrajectoryDateValidation(t *testing.T) {
	endBeforeStart := "2024-01-01"
	_, err := NewTrajectory(1, CreateTrajectoryInput{
		Title:       "Backend",
		CompanyName: "Orrbi",
		Position:    "Dev",
		StartDate:   "2025-01-01",
		EndDate:     &endBeforeStart,
	})
	if err == nil {
		t.Fatal("esperaba error cuando end_date es anterior a start_date")
	}

	valid, err := NewTrajectory(1, CreateTrajectoryInput{
		Title:       "Backend",
		CompanyName: "Orrbi",
		Position:    "Dev",
		StartDate:   "2025-01-01",
	})
	if err != nil {
		t.Fatalf("esperaba trayectoria válida sin end_date: %v", err)
	}
	if valid.EndDate != nil {
		t.Fatal("esperaba EndDate nil para empleo actual")
	}
}
