package media

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"strings"

	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/page"
	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

const (
	imagesPageSize = 48
	maxImagesPage  = 10_000

	// A key never points to different bytes, so browsers may keep a file for a year.
	imageCacheControl = "public, max-age=31536000, immutable"
)

// imageWidths are the only widths requested from Cloudflare Images. Every image
// and width pair counts towards the 5,000 free transformations a month.
var imageWidths = []int{400, 800, 1200, 1600}

// UploadInput is a new image for the library.
type UploadInput struct {
	File io.Reader
	Alt  string // Describes the image to people who cannot see it.
}

// ImageList is one page of images, newest first.
type ImageList struct {
	Images   []db.ListImagesRow
	Total    int64 // Across all pages. Zero when the page is past the end.
	Page     int
	PageSize int
}

// UploadImage checks an image, stores it and adds it to the library.
func (s *Service) UploadImage(ctx context.Context, in UploadInput) (db.Image, error) {
	errs := validation.Errors{}
	alt := cleanAlt(in.Alt, errs)

	var data []byte

	if in.File != nil {
		var err error

		// One byte over the limit is enough to know the file is too large.
		if data, err = io.ReadAll(io.LimitReader(in.File, MaxImageBytes+1)); err != nil {
			return db.Image{}, fmt.Errorf("read image: %w", err)
		}
	}

	file := checkImage(data, errs)
	if err := errs.Err(); err != nil {
		return db.Image{}, err
	}

	sum := sha256.Sum256(file.data)
	key := hex.EncodeToString(sum[:16]) + file.ext

	var image db.Image

	err := database.InTx(ctx, s.pool, func(q *db.Queries) error {
		var err error

		image, err = q.CreateImage(ctx, db.CreateImageParams{
			Key:         key,
			Alt:         alt,
			ContentType: file.contentType,
			Width:       int32(file.width),
			Height:      int32(file.height),
			SizeBytes:   int32(len(file.data)),
		})
		if err != nil {
			return database.TranslateError(err)
		}

		// Stored inside the transaction, so a failed upload leaves no record.
		return s.putObject(ctx, s.cfg.ImagesBucket, key, file.data, objectHeaders{
			ContentType:  file.contentType,
			CacheControl: imageCacheControl,
		})
	})
	if err != nil {
		return db.Image{}, fmt.Errorf("upload image: %w", err)
	}

	return image, nil
}

// UpdateImageAlt replaces the description of an image.
func (s *Service) UpdateImageAlt(ctx context.Context, id int64, alt string) (db.Image, error) {
	errs := validation.Errors{}
	alt = cleanAlt(alt, errs)

	if err := errs.Err(); err != nil {
		return db.Image{}, err
	}

	image, err := s.queries.UpdateImageAlt(ctx, db.UpdateImageAltParams{ID: id, Alt: alt})
	if err != nil {
		return db.Image{}, fmt.Errorf("update image %d: %w", id, database.TranslateError(err))
	}

	return image, nil
}

// DeleteImage removes an image from the library and from storage, or returns
// database.ErrInUse while a page shows it.
func (s *Service) DeleteImage(ctx context.Context, id int64) error {
	image, err := s.Image(ctx, id)
	if err != nil {
		return err
	}

	inText, err := s.queries.IsImageInText(ctx, image.Key)
	if err != nil {
		return fmt.Errorf("check image %d: %w", id, err)
	}

	if inText {
		return fmt.Errorf("delete image %d: %w", id, database.ErrInUse)
	}

	// A page that uses it as a cover makes the delete fail with ErrInUse.
	if err := database.TranslateDeleteError(s.queries.DeleteImage(ctx, id)); err != nil {
		return fmt.Errorf("delete image %d: %w", id, err)
	}

	// Nothing refers to the file any more, so one left behind does no harm.
	if err := s.deleteObject(ctx, s.cfg.ImagesBucket, image.Key); err != nil {
		s.logger.WarnContext(ctx, "image file left in storage", "image_id", id, "error", err)
	}

	return nil
}

// Image returns an image by ID.
func (s *Service) Image(ctx context.Context, id int64) (db.Image, error) {
	image, err := s.queries.GetImage(ctx, id)
	if err != nil {
		return db.Image{}, fmt.Errorf("get image %d: %w", id, database.TranslateError(err))
	}

	return image, nil
}

// Images returns one page of the library. Pages start at 1.
func (s *Service) Images(ctx context.Context, pageNumber int) (ImageList, error) {
	pageNumber = min(max(pageNumber, 1), maxImagesPage)

	rows, err := s.queries.ListImages(ctx, db.ListImagesParams{
		PageSize:   imagesPageSize,
		PageOffset: int32((pageNumber - 1) * imagesPageSize),
	})
	if err != nil {
		return ImageList{}, fmt.Errorf("list images: %w", err)
	}

	list := ImageList{Images: rows, Page: pageNumber, PageSize: imagesPageSize}
	if len(rows) > 0 {
		list.Total = rows[0].Total
	}

	return list, nil
}

// ImageURL returns the address of an image at most width pixels wide. The width
// is rounded up to a fixed width. Without resizing it is the original file.
func (s *Service) ImageURL(key string, width int) string {
	if !s.cfg.ResizeImages {
		return s.cfg.ImagesURL + "/" + key
	}

	fixed := imageWidths[len(imageWidths)-1]

	for _, w := range imageWidths {
		if w >= width {
			fixed = w
			break
		}
	}

	// onerror=redirect serves the original if Cloudflare cannot resize it, such
	// as after the monthly free transformations run out.
	return fmt.Sprintf("%s/cdn-cgi/image/width=%d,fit=scale-down,format=auto,onerror=redirect/%s",
		s.cfg.ImagesURL, fixed, key)
}

// ImageSrcset lists the fixed widths of an image for the srcset attribute. It
// is empty without resizing.
func (s *Service) ImageSrcset(key string, originalWidth int32) string {
	if !s.cfg.ResizeImages {
		return ""
	}

	candidates := make([]string, 0, len(imageWidths))

	for _, w := range imageWidths {
		if w >= int(originalWidth) {
			// Cloudflare never enlarges, so this copy is the original width.
			candidates = append(candidates, fmt.Sprintf("%s %dw", s.ImageURL(key, w), originalWidth))
			break
		}

		candidates = append(candidates, fmt.Sprintf("%s %dw", s.ImageURL(key, w), w))
	}

	return strings.Join(candidates, ", ")
}

func cleanAlt(alt string, errs validation.Errors) string {
	alt = page.CollapseSpaces(alt)

	errs.Required("alt", alt)
	errs.MaxLength("alt", alt, 250)

	return alt
}
