package web

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/ifaisalabid1/cura-sathi/internal/assets"
	"github.com/ifaisalabid1/cura-sathi/internal/catalog"
	"github.com/ifaisalabid1/cura-sathi/internal/content"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/view/public"
)

// How many of each the home page shows. The rest are a click away.
const (
	homeSpecialties = 8
	homeCarousel    = 12
	homeGuides      = 3
)

func (s *server) handleHome(w http.ResponseWriter, r *http.Request) {
	page := s.publicPage(r,
		"Cura Sathi | Treatment in India, guided like family",
		"Free help for patients from India and abroad to choose accredited hospitals and senior specialists in India. No fee: you pay the hospital directly.")
	page.Schema = public.SiteSchema(s.cfg.BaseURL)

	// The hero photo is the largest thing on the page. The media queries match
	// the stylesheet's, so each screen fetches only the photo it shows.
	page.Preloads = []public.Preload{
		{Href: s.cfg.Assets.URL(assets.HeroSmall), Media: "not all and (min-width: 64rem)"},
		{Href: s.cfg.Assets.URL(assets.HeroLarge), Media: "(min-width: 64rem)"},
	}

	home, err := s.homePage(r.Context(), page)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, public.Home(home))
}

// homePage loads what the home page shows. Only published records are listed,
// so drafts never appear.
func (s *server) homePage(ctx context.Context, page public.Page) (public.HomePage, error) {
	home := public.HomePage{Page: page}

	specialties, err := s.services.Catalog.PublishedSpecialties(ctx)
	if err != nil {
		return home, err
	}

	for _, sp := range specialties[:min(len(specialties), homeSpecialties)] {
		home.Specialties = append(home.Specialties, public.SpecialtyCard{
			Slug:    sp.Slug,
			Name:    sp.Name,
			Summary: sp.Summary,
			Image:   s.picture(sp.ImageKey, sp.ImageAlt, sp.ImageWidth, sp.ImageHeight),
		})
	}

	hospitals, err := s.services.Catalog.PublishedHospitals(ctx, catalog.HospitalFilter{})
	if err != nil {
		return home, err
	}

	home.HospitalTotal = len(hospitals)
	home.Cities = citiesOf(hospitals)

	home.Hospitals = s.hospitalCards(hospitals[:min(len(hospitals), homeCarousel)])

	doctors, err := s.services.Catalog.PublishedDoctors(ctx, catalog.DoctorFilter{})
	if err != nil {
		return home, err
	}

	home.DoctorTotal = len(doctors)
	home.Doctors = s.doctorCards(doctors[:min(len(doctors), homeCarousel)])

	articles, err := s.services.Content.PublishedArticles(ctx, nil)
	if err != nil {
		return home, err
	}

	home.Guides = s.guideCards(articles[:min(len(articles), homeGuides)])

	// Questions that belong to no specialty, treatment or hospital are the
	// site's own.
	faqs, err := s.services.Content.PublishedFAQs(ctx, content.FAQOwner{})
	if err != nil {
		return home, err
	}

	home.FAQs = faqsOf(faqs)

	home.Form, err = s.newEnquiryForm(ctx, page.Path)

	return home, err
}

// citiesOf counts the hospitals in each city, busiest city first.
func citiesOf(hospitals []db.ListPublishedHospitalsRow) []public.CityLink {
	var cities []public.CityLink

	for _, h := range hospitals {
		i := slices.IndexFunc(cities, func(c public.CityLink) bool { return c.Slug == h.CitySlug })
		if i < 0 {
			cities = append(cities, public.CityLink{Slug: h.CitySlug, Name: h.CityName})
			i = len(cities) - 1
		}

		cities[i].Hospitals++
	}

	slices.SortStableFunc(cities, func(a, b public.CityLink) int {
		return cmp.Or(cmp.Compare(b.Hospitals, a.Hospitals), cmp.Compare(a.Name, b.Name))
	})

	return cities
}

// hospitalCards turns published hospitals into cards.
func (s *server) hospitalCards(hospitals []db.ListPublishedHospitalsRow) []public.HospitalCard {
	cards := make([]public.HospitalCard, 0, len(hospitals))

	for _, h := range hospitals {
		cards = append(cards, public.HospitalCard{
			Slug:           h.Slug,
			Name:           h.Name,
			Summary:        h.Summary,
			City:           h.CityName,
			Accreditations: h.Accreditations,
			Beds:           derefOr(h.BedCount, 0),
			Image:          s.picture(h.ImageKey, h.ImageAlt, h.ImageWidth, h.ImageHeight),
		})
	}

	return cards
}

// doctorCards turns published doctors into cards.
func (s *server) doctorCards(doctors []db.ListPublishedDoctorsRow) []public.DoctorCard {
	now := time.Now()
	cards := make([]public.DoctorCard, 0, len(doctors))

	for _, d := range doctors {
		card := public.DoctorCard{
			Slug:           d.Slug,
			Name:           d.Name,
			JobTitle:       d.JobTitle,
			Qualifications: d.Qualifications,
			Specialty:      d.SpecialtyName,
			Experience:     experience(d.PractisingSince, now),
			Languages:      d.Languages,
			Image:          s.picture(d.ImageKey, d.ImageAlt, d.ImageWidth, d.ImageHeight),
		}

		if len(d.Hospitals) > 0 {
			card.Hospital = d.Hospitals[0]
		}

		cards = append(cards, card)
	}

	return cards
}

// guideCards turns published articles into cards.
func (s *server) guideCards(articles []db.ListPublishedArticlesRow) []public.GuideCard {
	cards := make([]public.GuideCard, 0, len(articles))

	for _, a := range articles {
		cards = append(cards, public.GuideCard{
			Slug:      a.Slug,
			Name:      a.Name,
			Summary:   a.Summary,
			Published: a.PublishedAt,
			Image:     s.picture(a.ImageKey, a.ImageAlt, a.ImageWidth, a.ImageHeight),
		})
	}

	return cards
}

// faqsOf turns published questions into what pages show.
func faqsOf(faqs []db.FAQ) []public.FAQ {
	out := make([]public.FAQ, 0, len(faqs))

	for _, f := range faqs {
		out = append(out, public.FAQ{Question: f.Question, AnswerHTML: f.AnswerHTML})
	}

	return out
}

// experience says how long a doctor has practised, such as "25+ years", or
// nothing when the year is unknown.
func experience(since *int32, now time.Time) string {
	if since == nil || now.Year()-int(*since) < 1 {
		return ""
	}

	return fmt.Sprintf("%d+ years", now.Year()-int(*since))
}

// picture builds an image from the columns a public query returns for it.
// They are all NULL when a record has no image.
func (s *server) picture(key, alt *string, width, height *int32) public.Picture {
	if key == nil || alt == nil || width == nil || height == nil {
		return public.Picture{}
	}

	return public.Picture{
		Src:    s.services.Media.ImageURL(*key, 800),
		Srcset: s.services.Media.ImageSrcset(*key, *width),
		Alt:    *alt,
		Width:  *width,
		Height: *height,
	}
}

func derefOr[T any](p *T, fallback T) T {
	if p == nil {
		return fallback
	}

	return *p
}
