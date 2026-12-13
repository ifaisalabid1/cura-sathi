package admin

import (
	"strconv"

	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

// LibraryImage is an image with the addresses the admin shows it at.
type LibraryImage struct {
	db.Image

	Thumb  string // About 400 pixels wide, for grids.
	Large  string // About 800 pixels wide, for previews.
	Public string // The largest size, as pages show it.
}

// ImageLibrary is what the image library page shows.
type ImageLibrary struct {
	Images   []LibraryImage
	Total    int64
	Page     int
	PageSize int
	Upload   UploadForm
}

// UploadForm is what was entered into the upload form when it had a problem.
type UploadForm struct {
	Alt    string
	Errors validation.Errors
}

// ImageForm is what an image's page shows.
type ImageForm struct {
	Image  LibraryImage
	Alt    string
	Errors validation.Errors
}

func (l ImageLibrary) lastPage() int {
	return pageCount(l.Total, l.PageSize)
}

// pageCount is the number of pages total items fill.
func pageCount(total int64, pageSize int) int {
	return int((total + int64(pageSize) - 1) / int64(pageSize))
}

func imagePath(id int64) string {
	return "/admin/images/" + strconv.FormatInt(id, 10)
}

func imagesPageURL(page int) string {
	if page <= 1 {
		return "/admin/images"
	}

	return "/admin/images?page=" + strconv.Itoa(page)
}

func imageFormat(contentType string) string {
	switch contentType {
	case "image/jpeg":
		return "JPEG"
	case "image/png":
		return "PNG"
	case "image/webp":
		return "WebP"
	default:
		return contentType
	}
}

func dimensions(image db.Image) string {
	return strconv.Itoa(int(image.Width)) + " × " + strconv.Itoa(int(image.Height)) + " pixels"
}

func pickerURL(page int) string {
	return "/admin/images/picker?page=" + strconv.Itoa(page)
}

func coverID(cover *LibraryImage) string {
	if cover == nil {
		return ""
	}

	return strconv.FormatInt(cover.ID, 10)
}

func coverThumb(cover *LibraryImage) string {
	if cover == nil {
		return ""
	}

	return cover.Thumb
}

func coverAlt(cover *LibraryImage) string {
	if cover == nil {
		return ""
	}

	return cover.Alt
}
