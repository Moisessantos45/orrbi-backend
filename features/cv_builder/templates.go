package cvbuilder

import (
	"fmt"
	"strings"
	"time"
)

func EscapeTypst(s string) string {
	replacer := strings.NewReplacer(
		`\`, `\\`,
		`#`, `\#`,
		`*`, `\*`,
		`_`, `\_`,
		`$`, `\$`,
		`@`, `\@`,
		`<`, `\<`,
		`>`, `\>`,
		`[`, `\[`,
		`]`, `\]`,
		`{`, `\{`,
		`}`, `\}`,
		`~`, `\~`,
		"`", "\\`",
	)
	return replacer.Replace(strings.TrimSpace(s))
}

func EscapeLatex(s string) string {
	replacer := strings.NewReplacer(
		`\`, `\textbackslash{}`,
		`&`, `\&`,
		`%`, `\%`,
		`$`, `\$`,
		`#`, `\#`,
		`_`, `\_`,
		`{`, `\{`,
		`}`, `\}`,
		`~`, `\textasciitilde{}`,
		`^`, `\textasciicircum{}`,
	)
	return replacer.Replace(strings.TrimSpace(s))
}

func formatDateRange(start time.Time, end *time.Time) string {
	startStr := start.Format("01/2006")
	if end == nil {
		return startStr + " - Actualidad"
	}
	return startStr + " - " + end.Format("01/2006")
}

func skillLevelName(level uint8) string {
	switch level {
	case 3:
		return "Avanzado"
	case 2:
		return "Intermedio"
	default:
		return "Básico"
	}
}

func formatLocation(data CandidateCVData) string {
	parts := make([]string, 0, 3)
	if v := strings.TrimSpace(data.CityName); v != "" {
		parts = append(parts, v)
	}
	if v := strings.TrimSpace(data.StateName); v != "" {
		parts = append(parts, v)
	}
	if v := strings.TrimSpace(data.CountryName); v != "" {
		parts = append(parts, v)
	}
	return strings.Join(parts, ", ")
}

func contactLineParts(data CandidateCVData) []string {
	parts := make([]string, 0, 4)
	if loc := formatLocation(data); loc != "" {
		parts = append(parts, loc)
	}
	if v := strings.TrimSpace(data.Email); v != "" {
		parts = append(parts, v)
	}
	phone := strings.TrimSpace(data.CellPhone)
	if phone == "" {
		phone = strings.TrimSpace(data.Phone)
	}
	if phone != "" {
		parts = append(parts, phone)
	}
	if v := strings.TrimSpace(data.LinkedinURL); v != "" {
		parts = append(parts, v)
	}
	return parts
}

func RenderCVSource(engine string, templateName string, data CandidateCVData) string {
	if engine == EngineLatex {
		return renderLatexCV(templateName, data)
	}
	return renderTypstCV(templateName, data)
}

func renderTypstCV(templateName string, data CandidateCVData) string {
	var b strings.Builder

	accent := "#111827"
	headerAlign := "center"
	if templateName == TemplateModern {
		accent = "#1d4ed8"
		headerAlign = "left"
	}

	b.WriteString("#set page(paper: \"us-letter\", margin: (x: 1.8cm, y: 1.6cm))\n")
	b.WriteString("#set text(size: 10pt, lang: \"es\")\n")
	b.WriteString("#set par(justify: true, leading: 0.55em)\n\n")

	b.WriteString(fmt.Sprintf("#let section(title) = {\n  v(0.7em)\n  text(size: 11pt, weight: \"bold\", fill: rgb(\"%s\"))[#upper(title)]\n  v(-0.5em)\n  line(length: 100%%, stroke: 0.7pt + rgb(\"%s\"))\n  v(0.2em)\n}\n\n", accent, accent))

	fullName := EscapeTypst(strings.TrimSpace(data.FirstName + " " + data.LastName))
	b.WriteString(fmt.Sprintf("#align(%s)[\n  #text(size: 18pt, weight: \"bold\", fill: rgb(\"%s\"))[%s]\n", headerAlign, accent, fullName))

	contacts := contactLineParts(data)
	if len(contacts) > 0 {
		escaped := make([]string, 0, len(contacts))
		for _, c := range contacts {
			escaped = append(escaped, EscapeTypst(c))
		}
		b.WriteString(fmt.Sprintf("  \\ #text(size: 9pt)[%s]\n", strings.Join(escaped, "  |  ")))
	}
	b.WriteString("]\n\n")

	if desc := strings.TrimSpace(data.Description); desc != "" {
		b.WriteString("#section(\"Perfil Profesional\")\n")
		b.WriteString(EscapeTypst(desc) + "\n\n")
	}

	if data.Academic != nil {
		b.WriteString("#section(\"Educación\")\n")
		b.WriteString(fmt.Sprintf("*%s*", EscapeTypst(data.Academic.CareerName)))
		if data.Academic.GraduationYear != nil {
			b.WriteString(fmt.Sprintf(" #h(1fr) Egreso: %d", *data.Academic.GraduationYear))
		} else if data.Academic.Semester != nil {
			b.WriteString(fmt.Sprintf(" #h(1fr) Semestre: %d", *data.Academic.Semester))
		}
		b.WriteString("\n\\\n")
		b.WriteString(fmt.Sprintf("%s — %s\n\n", EscapeTypst(data.Academic.FacultyName), EscapeTypst(data.Academic.CampusName)))
	}

	if len(data.Trajectories) > 0 {
		b.WriteString("#section(\"Experiencia y Proyectos\")\n")
		for _, t := range data.Trajectories {
			b.WriteString(fmt.Sprintf("*%s* — %s #h(1fr) _%s_\n", EscapeTypst(t.Position), EscapeTypst(t.CompanyName), EscapeTypst(formatDateRange(t.StartDate, t.EndDate))))
			if title := strings.TrimSpace(t.Title); title != "" && !strings.EqualFold(title, strings.TrimSpace(t.Position)) {
				b.WriteString(fmt.Sprintf("\\ _%s_\n", EscapeTypst(title)))
			}
			if desc := strings.TrimSpace(t.Description); desc != "" {
				b.WriteString(fmt.Sprintf("\\ %s\n", EscapeTypst(desc)))
			}
			b.WriteString("#v(0.35em)\n")
		}
	}

	if len(data.Skills) > 0 {
		b.WriteString("#section(\"Habilidades\")\n")
		parts := make([]string, 0, len(data.Skills))
		for _, s := range data.Skills {
			parts = append(parts, fmt.Sprintf("%s (%s)", EscapeTypst(s.Name), skillLevelName(s.Level)))
		}
		b.WriteString(strings.Join(parts, " • ") + "\n\n")
	}

	if len(data.Languages) > 0 {
		b.WriteString("#section(\"Idiomas\")\n")
		parts := make([]string, 0, len(data.Languages))
		for _, l := range data.Languages {
			parts = append(parts, fmt.Sprintf("*%s*: %s", EscapeTypst(l.Name), EscapeTypst(l.Level)))
		}
		b.WriteString(strings.Join(parts, "  |  ") + "\n")
	}

	return b.String()
}

func renderLatexCV(_ string, data CandidateCVData) string {
	var b strings.Builder

	b.WriteString("\\documentclass[10pt,letterpaper]{article}\n")
	b.WriteString("\\usepackage[utf8]{inputenc}\n")
	b.WriteString("\\usepackage[T1]{fontenc}\n")
	b.WriteString("\\usepackage[margin=1.8cm]{geometry}\n")
	b.WriteString("\\usepackage{enumitem}\n")
	b.WriteString("\\pagestyle{empty}\n")
	b.WriteString("\\setlength{\\parindent}{0pt}\n")
	b.WriteString("\\begin{document}\n")

	fullName := EscapeLatex(strings.TrimSpace(data.FirstName + " " + data.LastName))
	b.WriteString(fmt.Sprintf("\\begin{center}\n{\\LARGE \\textbf{%s}}\\\\[4pt]\n", fullName))

	contacts := contactLineParts(data)
	if len(contacts) > 0 {
		escaped := make([]string, 0, len(contacts))
		for _, c := range contacts {
			escaped = append(escaped, EscapeLatex(c))
		}
		b.WriteString(fmt.Sprintf("{\\small %s}\n", strings.Join(escaped, " $\\mid$ ")))
	}
	b.WriteString("\\end{center}\n")

	if desc := strings.TrimSpace(data.Description); desc != "" {
		b.WriteString("\\section*{PERFIL PROFESIONAL}\n")
		b.WriteString(EscapeLatex(desc) + "\n")
	}

	if data.Academic != nil {
		b.WriteString("\\section*{EDUCACIÓN}\n")
		b.WriteString(fmt.Sprintf("\\textbf{%s}", EscapeLatex(data.Academic.CareerName)))
		if data.Academic.GraduationYear != nil {
			b.WriteString(fmt.Sprintf(" \\hfill Egreso: %d", *data.Academic.GraduationYear))
		} else if data.Academic.Semester != nil {
			b.WriteString(fmt.Sprintf(" \\hfill Semestre: %d", *data.Academic.Semester))
		}
		b.WriteString("\\\\\n")
		b.WriteString(fmt.Sprintf("%s --- %s\n", EscapeLatex(data.Academic.FacultyName), EscapeLatex(data.Academic.CampusName)))
	}

	if len(data.Trajectories) > 0 {
		b.WriteString("\\section*{EXPERIENCIA Y PROYECTOS}\n")
		for _, t := range data.Trajectories {
			b.WriteString(fmt.Sprintf("\\textbf{%s} --- %s \\hfill \\textit{%s}\\\\\n", EscapeLatex(t.Position), EscapeLatex(t.CompanyName), EscapeLatex(formatDateRange(t.StartDate, t.EndDate))))
			if desc := strings.TrimSpace(t.Description); desc != "" {
				b.WriteString(EscapeLatex(desc) + "\\\\[4pt]\n")
			}
		}
	}

	if len(data.Skills) > 0 {
		b.WriteString("\\section*{HABILIDADES}\n")
		parts := make([]string, 0, len(data.Skills))
		for _, s := range data.Skills {
			parts = append(parts, fmt.Sprintf("%s (%s)", EscapeLatex(s.Name), skillLevelName(s.Level)))
		}
		b.WriteString(strings.Join(parts, ", ") + "\n")
	}

	if len(data.Languages) > 0 {
		b.WriteString("\\section*{IDIOMAS}\n")
		parts := make([]string, 0, len(data.Languages))
		for _, l := range data.Languages {
			parts = append(parts, fmt.Sprintf("\\textbf{%s}: %s", EscapeLatex(l.Name), EscapeLatex(l.Level)))
		}
		b.WriteString(strings.Join(parts, " $\\mid$ ") + "\n")
	}

	b.WriteString("\\end{document}\n")
	return b.String()
}
