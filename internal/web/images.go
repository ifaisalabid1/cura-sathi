package web

import (
	"errors"
	"mime/multipart"
	"net/http"
	"strconv"

	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/media"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
	"github.com/ifaisalabid1/cura-sathi/internal/view/admin"
)

func (s *server) handleImages(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	s.renderImages(w, r, http.StatusOK, page, admin.UploadForm{})
}

// renderImages shows a page of the library. form holds what was entered into
// the upload form when it had a problem.
func (s *server) renderImages(w http.ResponseWriter, r *http.Request, status, page int, form admin.UploadForm) {
	list, err := s.services.Media.Images(r.Context(), page)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	library := admin.ImageLibrary{Total: list.Total, Page: list.Page, PageSize: list.PageSize, Upload: form}
	for _, row := range list.Images {
		library.Images = append(library.Images, s.libraryImage(row.Image))
	}

	s.render(w, r, status, admin.ImageLibraryPage(s.adminPage(r, "Images"), library))
}

func (s *server) handleUploadImage(w http.ResponseWriter, r *http.Request) {
	if !s.parseUpload(w, r) {
		return
	}

	in := media.UploadInput{Alt: r.PostFormValue("alt")}

	// A missing file is left nil, and the service reports it beside the field.
	file, _, err := r.FormFile("file")
	if err != nil && !errors.Is(err, http.ErrMissingFile) {
		s.formRead(w, r, err)
		return
	}

	if file != nil {
		defer func(file multipart.File) { _ = file.Close() }(file)
		in.File = file
	}

	image, err := s.services.Media.UploadImage(r.Context(), in)
	if problems, ok := errors.AsType[validation.Errors](err); ok {
		s.renderImages(w, r, http.StatusUnprocessableEntity, 1, admin.UploadForm{Alt: in.Alt, Errors: problems})
		return
	}

	if err != nil {
		s.serverError(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/images/"+strconv.FormatInt(image.ID, 10), http.StatusSeeOther)
}

func (s *server) handleImage(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	s.renderImage(w, r, http.StatusOK, id, admin.ImageForm{})
}

// renderImage shows an image. form holds what was entered when it had a
// problem.
func (s *server) renderImage(w http.ResponseWriter, r *http.Request, status int, id int64, form admin.ImageForm) {
	image, err := s.services.Media.Image(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	form.Image = s.libraryImage(image)
	if form.Errors == nil {
		form.Alt = image.Alt
	}

	s.render(w, r, status, admin.ImagePage(s.adminPage(r, "Image"), form))
}

func (s *server) handleUpdateImage(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok || !s.parseForm(w, r) {
		return
	}

	alt := r.PostFormValue("alt")

	_, err := s.services.Media.UpdateImageAlt(r.Context(), id, alt)
	if problems, ok := errors.AsType[validation.Errors](err); ok {
		s.renderImage(w, r, http.StatusUnprocessableEntity, id, admin.ImageForm{Alt: alt, Errors: problems})
		return
	}

	if err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/images/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

func (s *server) handleDeleteImagePage(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	image, err := s.services.Media.Image(r.Context(), id)
	if err != nil {
		s.failed(w, r, err)
		return
	}

	s.render(w, r, http.StatusOK, admin.DeleteImage(s.adminPage(r, "Delete image"), s.libraryImage(image)))
}

func (s *server) handleDeleteImage(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}

	if err := s.services.Media.DeleteImage(r.Context(), id); err != nil {
		s.failed(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/images", http.StatusSeeOther)
}

// libraryImage adds the addresses the admin shows an image at.
func (s *server) libraryImage(image db.Image) admin.LibraryImage {
	return admin.LibraryImage{
		Image:  image,
		Thumb:  s.services.Media.ImageURL(image.Key, 400),
		Large:  s.services.Media.ImageURL(image.Key, 800),
		Public: s.services.Media.ImageURL(image.Key, 1600),
	}
}
