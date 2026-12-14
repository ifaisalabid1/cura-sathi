package public

// The trails to the listing pages, from the home page.
var (
	SpecialtiesTrail = []Link{{"Home", "/"}, {"Specialties", "/specialties"}}
	TreatmentsTrail  = []Link{{"Home", "/"}, {"Treatments", "/treatments"}}
)

// SpecialtiesPage lists every published specialty.
type SpecialtiesPage struct {
	Page

	Specialties []SpecialtyCard
}

// TreatmentsPage lists every published treatment, by specialty.
type TreatmentsPage struct {
	Page

	Sections []TreatmentSection
}

// TreatmentSection is one specialty's treatments.
type TreatmentSection struct {
	Specialty  SpecialtyCard
	Treatments []TreatmentCard
}
