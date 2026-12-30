package test

import (
	"orrbi/internal/features/form"
	"testing"
)

func TestFormPermissions(t *testing.T) {
	if !form.CanCreateForm("coordinator") {
		t.Errorf("coordinator debe poder crear formularios")
	}
	if form.CanCreateForm("admin") || form.CanCreateForm("manager") || form.CanCreateForm("student") {
		t.Errorf("solo coordinator debe poder crear formularios")
	}

	for _, role := range []string{"admin", "manager", "coordinator"} {
		if !form.CanManageForm(role) {
			t.Errorf("%q debe poder gestionar y consultar formularios", role)
		}
	}
	for _, role := range []string{"student", "graduate", "external", "company"} {
		if form.CanManageForm(role) {
			t.Errorf("%q no debe poder gestionar formularios", role)
		}
	}
}

func TestValidateQuestionsInput(t *testing.T) {
	qTypes := map[uint64]form.CatalogItem{
		1: {ID: 1, Code: form.QuestionTypeShortText, Name: "Texto corto"},
		2: {ID: 2, Code: form.QuestionTypeSingleChoice, Name: "Opción única"},
	}

	err := form.ValidateQuestionsInput([]form.QuestionInput{
		{
			QuestionTypeID: 2,
			Prompt:         "¿Trabajas actualmente?",
			Options: []form.QuestionOptionInput{
				{OptionText: "Sí"},
			},
		},
	}, qTypes)
	if err == nil {
		t.Fatalf("se esperaba error con menos de 2 opciones en single_choice")
	}

	err = form.ValidateQuestionsInput([]form.QuestionInput{
		{
			QuestionTypeID: 1,
			Prompt:         "¿Cuál es tu puesto?",
		},
		{
			QuestionTypeID: 2,
			Prompt:         "¿Trabajas actualmente?",
			Options: []form.QuestionOptionInput{
				{OptionText: "Sí"},
				{OptionText: "No"},
			},
		},
	}, qTypes)
	if err != nil {
		t.Fatalf("no se esperaba error con preguntas válidas: %v", err)
	}
}

func TestBuildValidatedAnswersAndAnalytics(t *testing.T) {
	questions := []form.FormQuestionDetail{
		{
			ID:               1,
			QuestionTypeCode: form.QuestionTypeSingleChoice,
			QuestionTypeName: "Opción única",
			Prompt:           "Situación laboral",
			IsRequired:       true,
			Order:            1,
			Active:           true,
			Options: []form.FormOptionDetail{
				{ID: 10, OptionText: "Empleado", Active: true},
				{ID: 11, OptionText: "Buscando", Active: true},
			},
		},
		{
			ID:               2,
			QuestionTypeCode: form.QuestionTypeRating,
			QuestionTypeName: "Calificación",
			Prompt:           "Satisfacción general",
			IsRequired:       true,
			Order:            2,
			Active:           true,
		},
		{
			ID:               3,
			QuestionTypeCode: form.QuestionTypeBoolean,
			QuestionTypeName: "Sí / No",
			Prompt:           "¿Recomendarías la universidad?",
			IsRequired:       false,
			Order:            3,
			Active:           true,
		},
	}

	opt10 := uint64(10)
	opt99 := uint64(99)
	rating5 := float64(5)
	ratingBad := float64(7)
	yes := true
	no := false

	if _, err := form.BuildValidatedAnswers(1, questions, []form.SubmitAnswerInput{
		{QuestionID: 1, OptionID: &opt10},
	}); err == nil {
		t.Fatalf("se esperaba error al faltar pregunta obligatoria 2")
	}

	if _, err := form.BuildValidatedAnswers(1, questions, []form.SubmitAnswerInput{
		{QuestionID: 1, OptionID: &opt99},
		{QuestionID: 2, NumberValue: &rating5},
	}); err == nil {
		t.Fatalf("se esperaba error por opción inválida")
	}

	if _, err := form.BuildValidatedAnswers(1, questions, []form.SubmitAnswerInput{
		{QuestionID: 1, OptionID: &opt10},
		{QuestionID: 2, NumberValue: &ratingBad},
	}); err == nil {
		t.Fatalf("se esperaba error por rating fuera de rango")
	}

	built, err := form.BuildValidatedAnswers(1, questions, []form.SubmitAnswerInput{
		{QuestionID: 1, OptionID: &opt10},
		{QuestionID: 2, NumberValue: &rating5},
		{QuestionID: 3, BoolValue: &yes},
	})
	if err != nil {
		t.Fatalf("no se esperaba error con respuestas válidas: %v", err)
	}
	if len(built) != 3 {
		t.Fatalf("se esperaban 3 respuestas construidas, se obtuvieron %d", len(built))
	}

	detail := &form.FormDetailResponse{
		ID:           1,
		Title:        "Encuesta de Egreso",
		FormTypeName: "Egreso",
		StatusName:   "activo",
		Questions:    questions,
	}
	summary := &form.FormAnalyticsSummary{
		TotalSubmissions:  2,
		UniqueRespondents: 2,
		AssignedTotal:     4,
		AssignedCompleted: 2,
	}
	opt11 := uint64(11)
	rating3 := float64(3)
	rawRows := []form.FormAnswerRawRow{
		{QuestionID: 1, OptionID: &opt10},
		{QuestionID: 1, OptionID: &opt11},
		{QuestionID: 2, NumberValue: &rating5},
		{QuestionID: 2, NumberValue: &rating3},
		{QuestionID: 3, BoolValue: &yes},
		{QuestionID: 3, BoolValue: &no},
	}

	analytics := form.ComputeFormAnalytics(detail, summary, rawRows)
	if analytics.CompletionRate != 50 {
		t.Errorf("completion_rate esperado 50, obtenido %v", analytics.CompletionRate)
	}
	if len(analytics.Questions) != 3 {
		t.Fatalf("se esperaban 3 preguntas en analytics, se obtuvieron %d", len(analytics.Questions))
	}
	if analytics.Questions[0].Options[0].Percentage != 50 {
		t.Errorf("porcentaje esperado 50 para opción 10, obtenido %v", analytics.Questions[0].Options[0].Percentage)
	}
	if analytics.Questions[1].NumericStats == nil || analytics.Questions[1].NumericStats.Average != 4 {
		t.Errorf("promedio esperado 4 para rating, obtenido %+v", analytics.Questions[1].NumericStats)
	}
	if analytics.Questions[2].BooleanStats == nil || analytics.Questions[2].BooleanStats.TruePercentage != 50 {
		t.Errorf("porcentaje true esperado 50, obtenido %+v", analytics.Questions[2].BooleanStats)
	}
}
