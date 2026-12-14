package public

import "strconv"

// HospitalSchema describes a hospital page for search engines: the hospital,
// the breadcrumb trail and, if it has any, its questions.
func HospitalSchema(baseURL string, h HospitalPage) any {
	url := baseURL + HospitalPath(h.Hospital.Slug)

	hospital := map[string]any{
		"@type":       "Hospital",
		"@id":         url + "#hospital",
		"name":        h.Hospital.Name,
		"url":         url,
		"description": h.Hospital.Summary,
		"address": map[string]any{
			"@type":           "PostalAddress",
			"streetAddress":   h.Hospital.Address,
			"addressLocality": h.Hospital.City,
			"addressRegion":   h.Hospital.State,
			"addressCountry":  "IN",
		},
	}

	if !h.Hospital.Image.Empty() {
		hospital["image"] = h.Hospital.Image.Src
	}

	if h.Hospital.Established > 0 {
		hospital["foundingDate"] = strconv.Itoa(int(h.Hospital.Established))
	}

	var services []any

	for _, specialty := range h.Specialties {
		for _, t := range specialty.Treatments {
			services = append(services, map[string]any{
				"@type": "MedicalProcedure",
				"name":  t.Label,
				"url":   baseURL + t.Href,
			})
		}
	}

	if len(services) > 0 {
		hospital["availableService"] = services
	}

	graph := []any{
		hospital,
		breadcrumbSchema(baseURL, []Link{{"Home", "/"}, {"Hospitals", "/hospitals"}, {h.Hospital.Name, HospitalPath(h.Hospital.Slug)}}),
	}

	if len(h.FAQs) > 0 {
		graph = append(graph, faqSchema(h.FAQs))
	}

	return map[string]any{"@context": "https://schema.org", "@graph": graph}
}

// TreatmentSchema describes a treatment page for search engines: the
// procedure, the breadcrumb trail and, if it has any, its questions.
func TreatmentSchema(baseURL string, t TreatmentPage) any {
	url := baseURL + TreatmentPath(t.Treatment.Slug)

	procedure := map[string]any{
		"@type":       "MedicalProcedure",
		"@id":         url + "#procedure",
		"name":        t.Treatment.Name,
		"url":         url,
		"description": t.Treatment.Summary,
	}

	if !t.Treatment.Image.Empty() {
		procedure["image"] = t.Treatment.Image.Src
	}

	graph := []any{procedure, breadcrumbSchema(baseURL, t.Treatment.Trail())}

	if len(t.FAQs) > 0 {
		graph = append(graph, faqSchema(t.FAQs))
	}

	return map[string]any{"@context": "https://schema.org", "@graph": graph}
}

// SpecialtySchema describes a specialty page for search engines: a medical
// page listing the specialty's treatments, the breadcrumb trail and, if it has
// any, its questions.
func SpecialtySchema(baseURL string, s SpecialtyPage) any {
	url := baseURL + SpecialtyPath(s.Specialty.Slug)

	treatments := make([]any, 0, len(s.Treatments))

	for i, t := range s.Treatments {
		treatments = append(treatments, map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     t.Name,
			"url":      baseURL + TreatmentPath(t.Slug),
		})
	}

	page := map[string]any{
		"@type":       "MedicalWebPage",
		"@id":         url + "#page",
		"name":        s.Specialty.Name,
		"url":         url,
		"description": s.Specialty.Summary,
		"mainEntity":  map[string]any{"@type": "ItemList", "itemListElement": treatments},
	}

	if !s.Specialty.Image.Empty() {
		page["image"] = s.Specialty.Image.Src
	}

	graph := []any{page, breadcrumbSchema(baseURL, s.Specialty.Trail())}

	if len(s.FAQs) > 0 {
		graph = append(graph, faqSchema(s.FAQs))
	}

	return map[string]any{"@context": "https://schema.org", "@graph": graph}
}

// DoctorSchema describes a doctor's page for search engines: the doctor, with
// the hospitals they work at, and the breadcrumb trail.
func DoctorSchema(baseURL string, d DoctorPage) any {
	url := baseURL + DoctorPath(d.Doctor.Slug)

	doctor := map[string]any{
		"@type":       "IndividualPhysician",
		"@id":         url + "#doctor",
		"name":        d.Doctor.Name,
		"url":         url,
		"description": d.Doctor.Summary,
	}

	if !d.Doctor.Image.Empty() {
		doctor["image"] = d.Doctor.Image.Src
	}

	if len(d.Doctor.Languages) > 0 {
		doctor["knowsLanguage"] = d.Doctor.Languages
	}

	hospitals := make([]any, 0, len(d.Hospitals))

	// The @id matches the one on the hospital's own page.
	for _, h := range d.Hospitals {
		hospitals = append(hospitals, map[string]any{
			"@type": "Hospital",
			"@id":   baseURL + h.Href + "#hospital",
			"name":  h.Label,
			"url":   baseURL + h.Href,
		})
	}

	if len(hospitals) > 0 {
		doctor["hospitalAffiliation"] = hospitals
	}

	return map[string]any{
		"@context": "https://schema.org",
		"@graph":   []any{doctor, breadcrumbSchema(baseURL, d.Doctor.Trail())},
	}
}

// breadcrumbSchema lists the steps from the home page to a page.
func breadcrumbSchema(baseURL string, trail []Link) any {
	items := make([]any, 0, len(trail))

	for i, step := range trail {
		items = append(items, map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     step.Label,
			"item":     baseURL + step.Href,
		})
	}

	return map[string]any{"@type": "BreadcrumbList", "itemListElement": items}
}

// faqSchema lists questions with their answers. Google no longer shows these
// as rich results, but other search and answer engines still read them.
func faqSchema(faqs []FAQ) any {
	questions := make([]any, 0, len(faqs))

	for _, f := range faqs {
		questions = append(questions, map[string]any{
			"@type":          "Question",
			"name":           f.Question,
			"acceptedAnswer": map[string]any{"@type": "Answer", "text": f.AnswerHTML},
		})
	}

	return map[string]any{"@type": "FAQPage", "mainEntity": questions}
}
