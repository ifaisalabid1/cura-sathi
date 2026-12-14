package web

import (
	"net/http"

	"github.com/ifaisalabid1/cura-sathi/internal/search"
	"github.com/ifaisalabid1/cura-sathi/internal/view/public"
)

// resultKinds is the order the search page shows its groups in, each with
// its heading and the address of a result.
var resultKinds = []struct {
	kind  search.Kind
	title string
	path  func(slug string) string
}{
	{search.Treatment, "Treatments", public.TreatmentPath},
	{search.Specialty, "Specialties", public.SpecialtyPath},
	{search.Hospital, "Hospitals", public.HospitalPath},
	{search.Doctor, "Doctors", public.DoctorPath},
	{search.Guide, "Patient guides", public.GuidePath},
}

// handleSearch shows what a search for the q parameter found. Results pages
// are kept out of search engines, which treat them as thin content.
func (s *server) handleSearch(w http.ResponseWriter, r *http.Request) {
	query, ok := search.Clean(r.URL.Query().Get("q"))

	page := public.SearchPage{
		Page: s.publicPage(r,
			"Search | Cura Sathi",
			"Search treatments, specialties, hospitals, doctors and patient guides."),
		Query: query,
	}
	page.NoIndex = true

	if ok {
		results, err := s.services.Search.Search(r.Context(), query)
		if err != nil {
			s.serverError(w, r, err)
			return
		}

		page.Title = "Results for “" + query + "” | Cura Sathi"
		page.Searched = true
		page.Total = len(results)

		// Each group keeps the best-first order the search returned.
		for _, k := range resultKinds {
			group := public.ResultGroup{Title: k.title}

			for _, result := range results {
				if result.Kind == k.kind {
					group.Results = append(group.Results, public.SearchResult{
						Name:    result.Name,
						Summary: result.Summary,
						Href:    k.path(result.Slug),
					})
				}
			}

			if len(group.Results) > 0 {
				page.Groups = append(page.Groups, group)
			}
		}
	}

	s.render(w, r, http.StatusOK, public.Search(page))
}
