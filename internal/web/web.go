// Package web turns HTTP requests into calls to the services.
package web

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/time/rate"

	"github.com/ifaisalabid1/cura-sathi/internal/assets"
	"github.com/ifaisalabid1/cura-sathi/internal/auth"
	"github.com/ifaisalabid1/cura-sathi/internal/catalog"
	"github.com/ifaisalabid1/cura-sathi/internal/content"
	"github.com/ifaisalabid1/cura-sathi/internal/enquiry"
	"github.com/ifaisalabid1/cura-sathi/internal/media"
	"github.com/ifaisalabid1/cura-sathi/internal/search"
	"github.com/ifaisalabid1/cura-sathi/internal/turnstile"
)

// Config holds the settings the web layer needs.
type Config struct {
	Production bool
	BaseURL    string // The site's own address, for links shown to staff.
	ImagesURL  string // Images may load from here as well as from the site.
	Assets     *assets.Assets

	TurnstileSiteKey string // Shown in the enquiry form's bot check.
}

// Services are the parts of the application the handlers call.
type Services struct {
	Auth      *auth.Service
	Enquiries *enquiry.Service
	Media     *media.Service
	Catalog   *catalog.Service
	Content   *content.Service
	Search    *search.Service
	Turnstile *turnstile.Verifier
}

type server struct {
	logger   *slog.Logger
	pool     *pgxpool.Pool
	cfg      Config
	services Services
}

// NewHandler returns the handler for every request, wrapped in the middleware
// that identifies, logs, protects and limits it.
func NewHandler(logger *slog.Logger, pool *pgxpool.Pool, cfg Config, services Services) http.Handler {
	s := &server{logger: logger, pool: pool, cfg: cfg, services: services}

	// A loose limit for everything, and a tight one for guessing passwords and
	// codes, on top of the lockout per account.
	visitors := newRateLimiter(rate.Every(time.Second/30), 120)
	signIns := newRateLimiter(rate.Every(12*time.Second), 5)

	// Families may send a few enquiries, or fix a mistake or two, but not
	// hundreds.
	enquiries := newRateLimiter(rate.Every(5*time.Minute), 10)

	// Each search is a database query, so a scraper cannot run thousands.
	searches := newRateLimiter(rate.Every(time.Second), 60)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealth)
	mux.Handle("GET /readyz", handleReady(logger, pool))
	mux.Handle("GET /assets/", cfg.Assets.Handler())

	root := assets.RootHandler()
	for _, name := range assets.RootFiles() {
		mux.Handle("GET /"+name, root)
	}

	mux.HandleFunc("GET /{$}", s.handleHome)
	mux.HandleFunc("GET /robots.txt", s.handleRobots)
	mux.HandleFunc("GET /sitemap.xml", s.handleSitemap)
	mux.HandleFunc("GET /enquiry", s.handleEnquiryPage)
	mux.Handle("POST /enquiry", s.rateLimit(enquiries, http.HandlerFunc(s.handleSendEnquiry)))
	mux.HandleFunc("GET /enquiry/thanks", s.handleEnquiryThanks)

	mux.HandleFunc("GET /hospitals", s.handlePublicHospitals)
	mux.HandleFunc("GET /hospitals/{slug}", s.handlePublicHospital)
	mux.HandleFunc("GET /specialties", s.handlePublicSpecialties)
	mux.HandleFunc("GET /specialties/{slug}", s.handlePublicSpecialty)
	mux.HandleFunc("GET /treatments", s.handlePublicTreatments)
	mux.HandleFunc("GET /treatments/{slug}", s.handlePublicTreatment)
	mux.HandleFunc("GET /doctors", s.handlePublicDoctors)
	mux.HandleFunc("GET /doctors/{slug}", s.handlePublicDoctor)
	mux.HandleFunc("GET /guides", s.handlePublicGuides)
	mux.HandleFunc("GET /guides/{slug}", s.handlePublicGuide)
	mux.Handle("GET /search", s.rateLimit(searches, http.HandlerFunc(s.handleSearch)))
	// Static pages, such as /about-us. Every route above is more specific,
	// so it wins.
	mux.HandleFunc("GET /{slug}", s.handlePublicPage)

	mux.HandleFunc("GET /admin/sign-in", s.handleSignInPage)
	mux.Handle("POST /admin/sign-in", s.rateLimit(signIns, http.HandlerFunc(s.handleSignIn)))
	mux.HandleFunc("GET /admin/sign-in/code", s.handleCodePage)
	mux.Handle("POST /admin/sign-in/code", s.rateLimit(signIns, http.HandlerFunc(s.handleSignInCode)))
	mux.HandleFunc("GET /admin/setup/{token}", s.handleSetupPage)
	mux.Handle("POST /admin/setup/{token}", s.rateLimit(signIns, http.HandlerFunc(s.handleSetup)))
	mux.Handle("POST /admin/sign-out", s.requireStaff(http.HandlerFunc(s.handleSignOut)))
	// Without this, /{slug} would take /admin.
	mux.Handle("GET /admin", http.RedirectHandler("/admin/", http.StatusMovedPermanently))
	mux.Handle("GET /admin/{$}", s.requireStaff(http.HandlerFunc(s.handleDashboard)))
	mux.Handle("GET /admin/enquiries", s.requireStaff(http.HandlerFunc(s.handleEnquiries)))
	mux.Handle("GET /admin/enquiries/{id}", s.requireStaff(http.HandlerFunc(s.handleEnquiry)))
	mux.Handle("POST /admin/enquiries/{id}/status", s.requireStaff(http.HandlerFunc(s.handleEnquiryStatus)))
	mux.Handle("POST /admin/enquiries/{id}/assign", s.requireStaff(http.HandlerFunc(s.handleEnquiryAssign)))
	mux.Handle("POST /admin/enquiries/{id}/notes", s.requireStaff(http.HandlerFunc(s.handleEnquiryNote)))
	mux.Handle("GET /admin/enquiries/{id}/reports/{report}", s.requireStaff(http.HandlerFunc(s.handleOpenReport)))

	// Only admins may remove anything a patient sent.
	mux.Handle("GET /admin/enquiries/{id}/reports/{report}/delete",
		s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteReportPage))))
	mux.Handle("POST /admin/enquiries/{id}/reports/{report}/delete",
		s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteReport))))
	mux.Handle("GET /admin/enquiries/{id}/erase", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleErasePage))))
	mux.Handle("POST /admin/enquiries/{id}/erase", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleErase))))

	mux.Handle("GET /admin/images/picker", s.requireStaff(http.HandlerFunc(s.handleImagePicker)))
	mux.Handle("GET /admin/images", s.requireStaff(http.HandlerFunc(s.handleImages)))
	mux.Handle("POST /admin/images", s.requireStaff(http.HandlerFunc(s.handleUploadImage)))
	mux.Handle("GET /admin/images/{id}", s.requireStaff(http.HandlerFunc(s.handleImage)))
	mux.Handle("POST /admin/images/{id}", s.requireStaff(http.HandlerFunc(s.handleUpdateImage)))
	mux.Handle("GET /admin/images/{id}/delete", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteImagePage))))
	mux.Handle("POST /admin/images/{id}/delete", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteImage))))

	mux.Handle("GET /admin/cities", s.requireStaff(http.HandlerFunc(s.handleCities)))
	mux.Handle("GET /admin/cities/new", s.requireStaff(http.HandlerFunc(s.handleNewCity)))
	mux.Handle("POST /admin/cities", s.requireStaff(http.HandlerFunc(s.handleCreateCity)))
	mux.Handle("GET /admin/cities/{id}", s.requireStaff(http.HandlerFunc(s.handleCity)))
	mux.Handle("POST /admin/cities/{id}", s.requireStaff(http.HandlerFunc(s.handleUpdateCity)))
	mux.Handle("GET /admin/cities/{id}/delete", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteCityPage))))
	mux.Handle("POST /admin/cities/{id}/delete", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteCity))))

	mux.Handle("GET /admin/accreditations", s.requireStaff(http.HandlerFunc(s.handleAccreditations)))
	mux.Handle("GET /admin/accreditations/new", s.requireStaff(http.HandlerFunc(s.handleNewAccreditation)))
	mux.Handle("POST /admin/accreditations", s.requireStaff(http.HandlerFunc(s.handleCreateAccreditation)))
	mux.Handle("GET /admin/accreditations/{id}", s.requireStaff(http.HandlerFunc(s.handleAccreditation)))
	mux.Handle("POST /admin/accreditations/{id}", s.requireStaff(http.HandlerFunc(s.handleUpdateAccreditation)))
	mux.Handle("GET /admin/accreditations/{id}/delete", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteAccreditationPage))))
	mux.Handle("POST /admin/accreditations/{id}/delete", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteAccreditation))))

	mux.Handle("GET /admin/specialties", s.requireStaff(http.HandlerFunc(s.handleSpecialties)))
	mux.Handle("GET /admin/specialties/new", s.requireStaff(http.HandlerFunc(s.handleNewSpecialty)))
	mux.Handle("POST /admin/specialties", s.requireStaff(http.HandlerFunc(s.handleCreateSpecialty)))
	mux.Handle("GET /admin/specialties/{id}", s.requireStaff(http.HandlerFunc(s.handleSpecialty)))
	mux.Handle("POST /admin/specialties/{id}", s.requireStaff(http.HandlerFunc(s.handleUpdateSpecialty)))
	mux.Handle("POST /admin/specialties/{id}/publish", s.requireStaff(http.HandlerFunc(s.handlePublishSpecialty)))
	mux.Handle("POST /admin/specialties/{id}/unpublish", s.requireStaff(http.HandlerFunc(s.handleUnpublishSpecialty)))
	mux.Handle("GET /admin/specialties/{id}/delete", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteSpecialtyPage))))
	mux.Handle("POST /admin/specialties/{id}/delete", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteSpecialty))))

	mux.Handle("GET /admin/treatments", s.requireStaff(http.HandlerFunc(s.handleTreatments)))
	mux.Handle("GET /admin/treatments/new", s.requireStaff(http.HandlerFunc(s.handleNewTreatment)))
	mux.Handle("POST /admin/treatments", s.requireStaff(http.HandlerFunc(s.handleCreateTreatment)))
	mux.Handle("GET /admin/treatments/{id}", s.requireStaff(http.HandlerFunc(s.handleTreatment)))
	mux.Handle("POST /admin/treatments/{id}", s.requireStaff(http.HandlerFunc(s.handleUpdateTreatment)))
	mux.Handle("POST /admin/treatments/{id}/publish", s.requireStaff(http.HandlerFunc(s.handlePublishTreatment)))
	mux.Handle("POST /admin/treatments/{id}/unpublish", s.requireStaff(http.HandlerFunc(s.handleUnpublishTreatment)))
	mux.Handle("GET /admin/treatments/{id}/delete", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteTreatmentPage))))
	mux.Handle("POST /admin/treatments/{id}/delete", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteTreatment))))

	mux.Handle("GET /admin/hospitals", s.requireStaff(http.HandlerFunc(s.handleHospitals)))
	mux.Handle("GET /admin/hospitals/new", s.requireStaff(http.HandlerFunc(s.handleNewHospital)))
	mux.Handle("POST /admin/hospitals", s.requireStaff(http.HandlerFunc(s.handleCreateHospital)))
	mux.Handle("GET /admin/hospitals/{id}", s.requireStaff(http.HandlerFunc(s.handleHospital)))
	mux.Handle("POST /admin/hospitals/{id}", s.requireStaff(http.HandlerFunc(s.handleUpdateHospital)))
	mux.Handle("POST /admin/hospitals/{id}/publish", s.requireStaff(http.HandlerFunc(s.handlePublishHospital)))
	mux.Handle("POST /admin/hospitals/{id}/unpublish", s.requireStaff(http.HandlerFunc(s.handleUnpublishHospital)))
	mux.Handle("GET /admin/hospitals/{id}/delete", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteHospitalPage))))
	mux.Handle("POST /admin/hospitals/{id}/delete", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteHospital))))

	mux.Handle("GET /admin/doctors", s.requireStaff(http.HandlerFunc(s.handleDoctors)))
	mux.Handle("GET /admin/doctors/new", s.requireStaff(http.HandlerFunc(s.handleNewDoctor)))
	mux.Handle("POST /admin/doctors", s.requireStaff(http.HandlerFunc(s.handleCreateDoctor)))
	mux.Handle("GET /admin/doctors/{id}", s.requireStaff(http.HandlerFunc(s.handleDoctor)))
	mux.Handle("POST /admin/doctors/{id}", s.requireStaff(http.HandlerFunc(s.handleUpdateDoctor)))
	mux.Handle("POST /admin/doctors/{id}/publish", s.requireStaff(http.HandlerFunc(s.handlePublishDoctor)))
	mux.Handle("POST /admin/doctors/{id}/unpublish", s.requireStaff(http.HandlerFunc(s.handleUnpublishDoctor)))
	mux.Handle("GET /admin/doctors/{id}/delete", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteDoctorPage))))
	mux.Handle("POST /admin/doctors/{id}/delete", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteDoctor))))

	mux.Handle("GET /admin/articles", s.requireStaff(http.HandlerFunc(s.handleArticles)))
	mux.Handle("GET /admin/articles/new", s.requireStaff(http.HandlerFunc(s.handleNewArticle)))
	mux.Handle("POST /admin/articles", s.requireStaff(http.HandlerFunc(s.handleCreateArticle)))
	mux.Handle("GET /admin/articles/{id}", s.requireStaff(http.HandlerFunc(s.handleArticle)))
	mux.Handle("POST /admin/articles/{id}", s.requireStaff(http.HandlerFunc(s.handleUpdateArticle)))
	mux.Handle("POST /admin/articles/{id}/publish", s.requireStaff(http.HandlerFunc(s.handlePublishArticle)))
	mux.Handle("POST /admin/articles/{id}/unpublish", s.requireStaff(http.HandlerFunc(s.handleUnpublishArticle)))
	mux.Handle("GET /admin/articles/{id}/delete", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteArticlePage))))
	mux.Handle("POST /admin/articles/{id}/delete", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteArticle))))

	mux.Handle("GET /admin/pages", s.requireStaff(http.HandlerFunc(s.handleStaticPages)))
	mux.Handle("GET /admin/pages/new", s.requireStaff(http.HandlerFunc(s.handleNewStaticPage)))
	mux.Handle("POST /admin/pages", s.requireStaff(http.HandlerFunc(s.handleCreateStaticPage)))
	mux.Handle("GET /admin/pages/{id}", s.requireStaff(http.HandlerFunc(s.handleStaticPage)))
	mux.Handle("POST /admin/pages/{id}", s.requireStaff(http.HandlerFunc(s.handleUpdateStaticPage)))
	mux.Handle("POST /admin/pages/{id}/publish", s.requireStaff(http.HandlerFunc(s.handlePublishStaticPage)))
	mux.Handle("POST /admin/pages/{id}/unpublish", s.requireStaff(http.HandlerFunc(s.handleUnpublishStaticPage)))
	mux.Handle("GET /admin/pages/{id}/delete", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteStaticPagePage))))
	mux.Handle("POST /admin/pages/{id}/delete", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteStaticPage))))

	// The list of questions is chosen with ?specialty=, ?treatment= or
	// ?hospital=, or none for the whole site. A saved question knows its list.
	mux.Handle("GET /admin/faqs", s.requireStaff(http.HandlerFunc(s.handleFAQs)))
	mux.Handle("GET /admin/faqs/new", s.requireStaff(http.HandlerFunc(s.handleNewFAQ)))
	mux.Handle("POST /admin/faqs", s.requireStaff(http.HandlerFunc(s.handleCreateFAQ)))
	mux.Handle("GET /admin/faqs/{id}", s.requireStaff(http.HandlerFunc(s.handleFAQ)))
	mux.Handle("POST /admin/faqs/{id}", s.requireStaff(http.HandlerFunc(s.handleUpdateFAQ)))
	mux.Handle("POST /admin/faqs/{id}/publish", s.requireStaff(http.HandlerFunc(s.handlePublishFAQ)))
	mux.Handle("POST /admin/faqs/{id}/unpublish", s.requireStaff(http.HandlerFunc(s.handleUnpublishFAQ)))
	mux.Handle("POST /admin/faqs/{id}/move", s.requireStaff(http.HandlerFunc(s.handleMoveFAQ)))
	mux.Handle("GET /admin/faqs/{id}/delete", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteFAQPage))))
	mux.Handle("POST /admin/faqs/{id}/delete", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDeleteFAQ))))

	mux.Handle("GET /admin/staff", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleStaff))))
	mux.Handle("GET /admin/staff/new", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleNewStaff))))
	mux.Handle("POST /admin/staff", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleCreateStaff))))
	mux.Handle("GET /admin/staff/{id}", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleStaffMember))))
	mux.Handle("POST /admin/staff/{id}", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleUpdateStaff))))
	mux.Handle("POST /admin/staff/{id}/disable", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleDisableStaff))))
	mux.Handle("POST /admin/staff/{id}/enable", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleEnableStaff))))
	mux.Handle("POST /admin/staff/{id}/setup-link", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleStaffSetupLink))))
	mux.Handle("GET /admin/activity", s.requireStaff(s.requireAdmin(http.HandlerFunc(s.handleActivity))))

	// Any other admin address. Behind requireStaff, so only staff learn
	// which addresses exist.
	mux.Handle("/admin/", s.requireStaff(http.HandlerFunc(s.notFound)))

	// Any other public address.
	mux.HandleFunc("/", s.notFound)

	crossOrigin := http.NewCrossOriginProtection()
	crossOrigin.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.errorPage(w, r, http.StatusForbidden, "This form was sent from another website, so it was refused.")
	}))

	// Each layer wraps the one before, so a request passes through them from
	// the last to the first.
	handler := crossOrigin.Handler(mux)
	handler = s.limitBody(handler)
	handler = s.rateLimit(visitors, handler)
	handler = secureHeaders(cfg, handler)
	handler = s.recoverPanics(handler)
	handler = logRequests(logger, handler)
	handler = withRequestInfo(handler)

	return handler
}
