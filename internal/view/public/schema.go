package public

import (
	"strconv"
	"time"
)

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

	treatments := make([]Link, 0, len(s.Treatments))

	for _, t := range s.Treatments {
		treatments = append(treatments, Link{t.Name, TreatmentPath(t.Slug)})
	}

	page := map[string]any{
		"@type":       "MedicalWebPage",
		"@id":         url + "#page",
		"name":        s.Specialty.Name,
		"url":         url,
		"description": s.Specialty.Summary,
		"mainEntity":  itemListSchema(baseURL, treatments),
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

// SpecialtiesSchema describes the list of specialties for search engines.
func SpecialtiesSchema(baseURL string, p SpecialtiesPage) any {
	items := make([]Link, 0, len(p.Specialties))

	for _, s := range p.Specialties {
		items = append(items, Link{s.Name, SpecialtyPath(s.Slug)})
	}

	return collectionSchema(baseURL, SpecialtiesHeading, p.Page, SpecialtiesTrail, items)
}

// TreatmentsSchema describes the list of treatments for search engines.
func TreatmentsSchema(baseURL string, p TreatmentsPage) any {
	var items []Link

	for _, section := range p.Sections {
		for _, t := range section.Treatments {
			items = append(items, Link{t.Name, TreatmentPath(t.Slug)})
		}
	}

	return collectionSchema(baseURL, TreatmentsHeading, p.Page, TreatmentsTrail, items)
}

// HospitalsSchema describes a list of hospitals, in one city or all, for
// search engines.
func HospitalsSchema(baseURL string, p HospitalsPage) any {
	items := make([]Link, 0, len(p.Hospitals))

	for _, h := range p.Hospitals {
		items = append(items, Link{h.Name, HospitalPath(h.Slug)})
	}

	return collectionSchema(baseURL, p.Heading(), p.Page, p.Trail(), items)
}

// DoctorsSchema describes a list of doctors, in one specialty or all, for
// search engines.
func DoctorsSchema(baseURL string, p DoctorsPage) any {
	items := make([]Link, 0, len(p.Doctors))

	for _, d := range p.Doctors {
		items = append(items, Link{d.Name, DoctorPath(d.Slug)})
	}

	return collectionSchema(baseURL, p.Heading(), p.Page, p.Trail(), items)
}

// GuidesSchema describes the list of guides for search engines.
func GuidesSchema(baseURL string, p GuidesPage) any {
	items := make([]Link, 0, len(p.Guides))

	for _, g := range p.Guides {
		items = append(items, Link{g.Name, GuidePath(g.Slug)})
	}

	return collectionSchema(baseURL, GuidesHeading, p.Page, GuidesTrail, items)
}

// GuideSchema describes a guide for search engines: the article, the page
// that holds it with the doctor who reviewed it, and the breadcrumb trail.
func GuideSchema(baseURL string, p GuidePage) any {
	url := baseURL + GuidePath(p.Guide.Slug)
	org := map[string]any{"@type": "Organization", "@id": baseURL + "/#organization", "name": siteName, "url": baseURL + "/"}

	article := map[string]any{
		"@type":            "Article",
		"@id":              url + "#article",
		"headline":         p.Guide.Name,
		"description":      p.Guide.Summary,
		"url":              url,
		"mainEntityOfPage": map[string]any{"@id": url + "#page"},
		"datePublished":    p.Guide.Published.Format(time.RFC3339),
		"dateModified":     p.Guide.Updated.Format(time.RFC3339),
		"inLanguage":       "en",
		"author":           org,
		"publisher":        org,
	}

	if !p.Guide.Image.Empty() {
		article["image"] = p.Guide.Image.Src
	}

	page := map[string]any{
		"@type":      "MedicalWebPage",
		"@id":        url + "#page",
		"url":        url,
		"name":       p.Guide.Name,
		"mainEntity": map[string]any{"@id": url + "#article"},
	}

	// The reviewer's @id matches the one on their own page.
	if r := p.Guide.Reviewer; r != nil {
		page["reviewedBy"] = map[string]any{
			"@type": "IndividualPhysician",
			"@id":   baseURL + DoctorPath(r.Slug) + "#doctor",
			"name":  r.Name,
			"url":   baseURL + DoctorPath(r.Slug),
		}

		if !r.On.IsZero() {
			page["lastReviewed"] = r.On.Format(time.DateOnly)
		}
	}

	return map[string]any{
		"@context": "https://schema.org",
		"@graph":   []any{article, page, breadcrumbSchema(baseURL, p.Guide.Trail())},
	}
}

// StaticSchema describes a static page for search engines, with its
// breadcrumb trail.
func StaticSchema(baseURL string, p StaticPage) any {
	url := baseURL + p.Detail.Path()

	kind := "WebPage"
	switch p.Detail.Slug {
	case "about-us":
		kind = "AboutPage"
	case "contact-us":
		kind = "ContactPage"
	}

	page := map[string]any{
		"@type":        kind,
		"@id":          url + "#page",
		"name":         p.Detail.Name,
		"url":          url,
		"description":  p.Description,
		"dateModified": p.Detail.Updated.Format(time.RFC3339),
		"inLanguage":   "en",
	}

	return map[string]any{
		"@context": "https://schema.org",
		"@graph":   []any{page, breadcrumbSchema(baseURL, p.Detail.Trail())},
	}
}

// collectionSchema describes a page that lists other pages, with its
// breadcrumb trail. The last step of the trail is the page itself.
func collectionSchema(baseURL, name string, p Page, trail, items []Link) any {
	url := baseURL + trail[len(trail)-1].Href

	page := map[string]any{
		"@type":       "CollectionPage",
		"@id":         url + "#page",
		"name":        name,
		"url":         url,
		"description": p.Description,
		"mainEntity":  itemListSchema(baseURL, items),
	}

	return map[string]any{
		"@context": "https://schema.org",
		"@graph":   []any{page, breadcrumbSchema(baseURL, trail)},
	}
}

// itemListSchema lists links in order.
func itemListSchema(baseURL string, items []Link) any {
	list := make([]any, 0, len(items))

	for i, item := range items {
		list = append(list, map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     item.Label,
			"url":      baseURL + item.Href,
		})
	}

	return map[string]any{"@type": "ItemList", "numberOfItems": len(items), "itemListElement": list}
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
