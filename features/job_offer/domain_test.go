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
