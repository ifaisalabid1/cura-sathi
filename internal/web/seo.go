package web

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"time"

	"github.com/ifaisalabid1/cura-sathi/internal/catalog"
	"github.com/ifaisalabid1/cura-sathi/internal/view/public"
)

// handleRobots tells crawlers where they may go. Only production may be
// indexed, so a staging copy never competes with the live site.
func (s *server) handleRobots(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	if !s.cfg.Production {
		_, _ = fmt.Fprint(w, "User-agent: *\nDisallow: /\n")
		return
	}

	_, _ = fmt.Fprintf(w, "User-agent: *\nDisallow: /admin/\n\nSitemap: %s/sitemap.xml\n", s.cfg.BaseURL)
}

// sitemapURL is one address in the sitemap. Search engines ignore priority
// and change frequency, so only the date of the last change is given.
type sitemapURL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

type urlSet struct {
	XMLName xml.Name     `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 urlset"`
	URLs    []sitemapURL `xml:"url"`
}

// sitemap collects addresses in order.
type sitemap struct {
	baseURL string
	urls    []sitemapURL
}

func (m *sitemap) add(path string, modified time.Time) {
	u := sitemapURL{Loc: m.baseURL + path}
	if !modified.IsZero() {
		u.LastMod = modified.UTC().Format(time.RFC3339)
	}

	m.urls = append(m.urls, u)
}

// handleSitemap lists every public page for search engines. It is built from
// the published records on each request, so it is never out of date.
func (s *server) handleSitemap(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	specialties, err := s.services.Catalog.PublishedSpecialties(ctx)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	treatments, err := s.services.Catalog.PublishedTreatments(ctx, nil)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	hospitals, err := s.services.Catalog.PublishedHospitals(ctx, catalog.HospitalFilter{})
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	doctors, err := s.services.Catalog.PublishedDoctors(ctx, catalog.DoctorFilter{})
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	articles, err := s.services.Content.PublishedArticles(ctx, nil)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	pages, err := s.services.Content.PublishedPages(ctx)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	// A list changes whenever one of its records does.
	var site, specialtyList, treatmentList, hospitalList, doctorList, guideList time.Time

	byCity := make(map[string]time.Time)
	bySpecialty := make(map[string]time.Time)

	for _, sp := range specialties {
		specialtyList = later(specialtyList, sp.UpdatedAt)
	}

	for _, t := range treatments {
		treatmentList = later(treatmentList, t.UpdatedAt)
	}

	for _, h := range hospitals {
		hospitalList = later(hospitalList, h.UpdatedAt)
		byCity[h.CitySlug] = later(byCity[h.CitySlug], h.UpdatedAt)
	}

	for _, d := range doctors {
		doctorList = later(doctorList, d.UpdatedAt)
		bySpecialty[d.SpecialtySlug] = later(bySpecialty[d.SpecialtySlug], d.UpdatedAt)
	}

	for _, a := range articles {
		guideList = later(guideList, a.UpdatedAt)
	}

	for _, t := range []time.Time{specialtyList, treatmentList, hospitalList, doctorList, guideList} {
		site = later(site, t)
	}

	m := sitemap{baseURL: s.cfg.BaseURL}
	m.add("/", site)

	m.add("/specialties", specialtyList)
	for _, sp := range specialties {
		m.add(public.SpecialtyPath(sp.Slug), sp.UpdatedAt)
	}

	m.add("/treatments", treatmentList)
	for _, t := range treatments {
		m.add(public.TreatmentPath(t.Slug), t.UpdatedAt)
	}

	m.add("/hospitals", hospitalList)
	for _, c := range citiesOf(hospitals) {
		m.add(public.CityPath(c.Slug), byCity[c.Slug])
	}

	for _, h := range hospitals {
		m.add(public.HospitalPath(h.Slug), h.UpdatedAt)
	}

	m.add("/doctors", doctorList)
	for _, sp := range specialtiesOf(doctors) {
		m.add(public.SpecialistsPath(sp.Slug), bySpecialty[sp.Slug])
	}

	for _, d := range doctors {
		m.add(public.DoctorPath(d.Slug), d.UpdatedAt)
	}

	m.add("/guides", guideList)
	for _, a := range articles {
		m.add(public.GuidePath(a.Slug), a.UpdatedAt)
	}

	for _, p := range pages {
		m.add("/"+p.Slug, p.UpdatedAt)
	}

	body, err := xml.MarshalIndent(urlSet{URLs: m.urls}, "", "  ")
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	_, _ = w.Write([]byte(xml.Header))
	_, _ = w.Write(body)
}

// later returns whichever of a and b comes last.
func later(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}

	return a
}
