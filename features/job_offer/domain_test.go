package joboffer

import "testing"

func TestSuggestSkillsFromCatalogBoundariesAndPriority(t *testing.T) {
	catalog := []ActiveSkillItem{
		{ID: 1, Name: "Go", Category: "language"},
		{ID: 2, Name: "PostgreSQL", Category: "database"},
		{ID: 3, Name: "Docker", Category: "tool"},
		{ID: 4, Name: "C", Category: "language"},
		{ID: 5, Name: "C++", Category: "language"},
		{ID: 6, Name: "C#", Category: "language"},
		{ID: 7, Name: "Vue.js", Category: "framework"},
		{ID: 8, Name: "Google Cloud", Category: "cloud"},
	}

	input := SuggestSkillsInput{
		Title:          "Desarrollador Backend Go Junior",
		SkillsRequired: "PostgreSQL, C++, Vue.js",
		Description:    "Usamos Google Cloud y contenedores Docker para despliegue continuo. No requiere experiencia previa en código legado.",
	}

	got := SuggestSkillsFromCatalog(input, catalog)

	byID := make(map[uint64]SuggestedSkillItem, len(got))
	for _, item := range got {
		byID[item.SkillID] = item
	}

	if _, ok := byID[4]; ok {
		t.Fatalf("no debió detectar 'C' dentro de 'C++' o 'código'")
	}
	if _, ok := byID[6]; ok {
		t.Fatalf("no debió detectar 'C#'")
	}

	checks := []struct {
		id        uint64
		mandatory bool
		matchedIn string
	}{
		{1, true, "title"},
		{2, true, "skills_required"},
		{5, true, "skills_required"},
		{7, true, "skills_required"},
		{3, false, "description"},
		{8, false, "description"},
	}

	for _, tc := range checks {
		item, ok := byID[tc.id]
		if !ok {
			t.Fatalf("esperaba detectar skill ID %d", tc.id)
		}
		if item.IsMandatory != tc.mandatory {
			t.Errorf("skill %s: esperaba is_mandatory=%v, obtuvo %v", item.SkillName, tc.mandatory, item.IsMandatory)
		}
		if item.MatchedIn != tc.matchedIn {
			t.Errorf("skill %s: esperaba matched_in=%q, obtuvo %q", item.SkillName, tc.matchedIn, item.MatchedIn)
		}
	}
}

func TestSuggestSkillsAvoidsGoInsideGoogle(t *testing.T) {
	catalog := []ActiveSkillItem{
		{ID: 1, Name: "Go", Category: "language"},
	}

	got := SuggestSkillsFromCatalog(SuggestSkillsInput{
		Title:       "Analista de Marketing",
		Description: "Manejo de Google Ads y algoritmos de pauta.",
	}, catalog)

	if len(got) != 0 {
		t.Fatalf("no debió detectar 'Go' dentro de 'Google' ni 'algoritmos', obtuvo %+v", got)
	}
}

func TestEvaluateJobOfferObjectiveCompleteVsIncomplete(t *testing.T) {
	salary := 20000.0
	show := true
	start := "09:00"
	end := "18:00"

	complete := EvaluateJobOfferObjective(EvaluateJobOfferInput{
		Title:            "Desarrollador Backend Go Junior",
		Description:      "Buscamos estudiante de últimos semestres o egresado para desarrollar microservicios en Go, optimizar consultas PostgreSQL y colaborar en revisiones de código.",
		SalaryMin:        &salary,
		ShowSalary:       &show,
		StartTime:        &start,
		EndTime:          &end,
		Responsibilities: "Diseño de endpoints REST, pruebas unitarias, mantenimiento de base de datos.",
		SkillsRequired:   "Go, PostgreSQL, Docker, Git",
		Benefits:         "Prestaciones de ley, vales de despensa, esquema híbrido.",
	}, "híbrido")

	if complete.FinalScore != 100 || complete.Status != ViabilityStatusApprovable || complete.WouldAutoReject {
		t.Fatalf("esperaba 100/aprobable/false, obtuvo score=%.2f status=%s autoReject=%v", complete.FinalScore, complete.Status, complete.WouldAutoReject)
	}

	incomplete := EvaluateJobOfferObjective(EvaluateJobOfferInput{
		Title:       "Vacante",
		Description: "Se busca personal",
	}, "presencial")

	if incomplete.FinalScore >= 40 || !incomplete.WouldAutoReject || len(incomplete.Feedback) == 0 {
		t.Fatalf("esperaba score<40 y autoReject=true con feedback, obtuvo score=%.2f autoReject=%v feedback=%v", incomplete.FinalScore, incomplete.WouldAutoReject, incomplete.Feedback)
	}
}

func TestApplyVectorBenchmarkBlendsScores(t *testing.T) {
	salary := 18000.0
	show := true
	eval := EvaluateJobOfferObjective(EvaluateJobOfferInput{
		Title:            "Ingeniero de Software",
		Description:      "Desarrollo de sistemas web internos para la operación logística con seguimiento continuo y documentación técnica.",
		SalaryMin:        &salary,
		ShowSalary:       &show,
		Responsibilities: "Construir módulos backend y participar en despliegues semanales.",
		SkillsRequired:   "Go, PostgreSQL, Docker",
		Benefits:         "Seguro de gastos médicos y capacitación.",
	}, ModalityRemote)

	vecScore := 25.0
	simBest := 0.45
	simWorst := 0.55
	ApplyVectorBenchmark(eval, VectorBenchmarkResult{
		BenchmarkActive:   true,
		GoodSampleCount:   12,
		BadSampleCount:    10,
		SimilarityToBest:  &simBest,
		SimilarityToWorst: &simWorst,
		VectorScore:       &vecScore,
	})

	if eval.FinalScore >= eval.ObjectiveScore {
		t.Fatalf("esperaba que el benchmark vectorial bajo redujera final_score (obj=%.2f, final=%.2f)", eval.ObjectiveScore, eval.FinalScore)
	}
}
