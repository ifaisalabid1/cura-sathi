package media

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"

	"golang.org/x/image/webp"

	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

const (
	// MaxImageBytes is the largest image file accepted.
	MaxImageBytes = 10 << 20

	// Smaller images would look blurred at the smallest fixed width.
	minImageWidth = 400
	// Cloudflare Images can resize up to 100 megapixels; this leaves room.
	maxImagePixels = 50_000_000
)

var (
	errInvalidImage  = errors.New("invalid image")
	errAnimatedImage = errors.New("animated image")
)

// imageFile is an uploaded image that passed every check.
type imageFile struct {
	data          []byte // The original bytes without metadata.
	contentType   string
	ext           string
	width, height int // As displayed, after any rotation.
}

// checkImage accepts JPEG, PNG and WebP images judged by their content, not
// their name, and removes metadata such as the GPS position phones record.
// Problems are recorded in errs under "file".
func checkImage(data []byte, errs validation.Errors) imageFile {
	switch {
	case len(data) == 0:
		errs.Add("file", "is required")
		return imageFile{}
	case len(data) > MaxImageBytes:
		errs.Add("file", "must be 10 MB or smaller")
		return imageFile{}
	}

	var (
		file imageFile
		err  error
	)

	switch http.DetectContentType(data) {
	case "image/jpeg":
		file, err = readJPEG(data)
	case "image/png":
		file, err = readPNG(data)
	case "image/webp":
		file, err = readWebP(data)
	default:
		errs.Add("file", "must be a JPEG, PNG or WebP image")
		return imageFile{}
	}

	switch {
	case errors.Is(err, errAnimatedImage):
		errs.Add("file", "must not be animated")
	case err != nil:
		errs.Add("file", "is damaged or not a complete image")
	case file.width < minImageWidth:
		errs.Add("file", "must be at least 400 pixels wide")
	case file.width*file.height > maxImagePixels:
		errs.Add("file", "must be at most 50 megapixels")
	default:
		return file
	}

	return imageFile{}
}

func readJPEG(data []byte) (imageFile, error) {
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return imageFile{}, err
	}

	clean, orientation, err := stripJPEG(data)
	if err != nil {
		return imageFile{}, err
	}

	file := imageFile{data: clean, contentType: "image/jpeg", ext: ".jpg", width: cfg.Width, height: cfg.Height}

	// Orientations 5 to 8 turn the picture by a quarter.
	if orientation >= 5 {
		file.width, file.height = file.height, file.width
	}

	return file, nil
}

func readPNG(data []byte) (imageFile, error) {
	return readWith(data, png.DecodeConfig, stripPNG, "image/png", ".png")
}

func readWebP(data []byte) (imageFile, error) {
	return readWith(data, webp.DecodeConfig, stripWebP, "image/webp", ".webp")
}

func readWith(
	data []byte,
	decodeConfig func(r io.Reader) (image.Config, error),
	strip func([]byte) ([]byte, error),
	contentType, ext string,
) (imageFile, error) {
	cfg, err := decodeConfig(bytes.NewReader(data))
	if err != nil {
		return imageFile{}, err
	}

	clean, err := strip(data)
	if err != nil {
		return imageFile{}, err
	}

	return imageFile{data: clean, contentType: contentType, ext: ext, width: cfg.Width, height: cfg.Height}, nil
}

// stripJPEG keeps only the segments needed to show the image correctly: JFIF,
// the colour profile and Adobe colour data. Exif, XMP, IPTC and comments are
// dropped. The Exif orientation is kept, rewritten on its own, so photos taken
// with the phone on its side still display upright.
func stripJPEG(data []byte) (clean []byte, orientation uint16, err error) {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return nil, 0, errInvalidImage
	}

	orientation = 1

	var jfif, kept []byte

	pos := 2

	for {
		// A marker may be preceded by any number of 0xFF fill bytes.
		for pos+1 < len(data) && data[pos] == 0xFF && data[pos+1] == 0xFF {
			pos++
		}

		if pos+4 > len(data) || data[pos] != 0xFF {
			return nil, 0, errInvalidImage
		}

		marker := data[pos+1]
		if marker == 0xDA { // Start of scan: the compressed image follows.
			break
		}

		end := pos + 2 + int(binary.BigEndian.Uint16(data[pos+2:]))
		if end < pos+4 || end > len(data) {
			return nil, 0, errInvalidImage
		}

		segment := data[pos:end]

		switch {
		case marker == 0xE0: // JFIF, which must stay first.
			jfif = append(jfif, segment...)
		case marker == 0xE1: // Exif or XMP.
			if o, ok := exifOrientation(segment[4:]); ok && orientation == 1 {
				orientation = o
			}
		case marker == 0xE2 || marker == 0xEE: // Colour profile, Adobe.
			kept = append(kept, segment...)
		case marker >= 0xE3 && marker <= 0xEF || marker == 0xFE: // Other metadata, comments.
		default: // Tables and frame headers.
			kept = append(kept, segment...)
		}

		pos = end
	}

	clean = make([]byte, 0, len(data))
	clean = append(clean, 0xFF, 0xD8)
	clean = append(clean, jfif...)

	if orientation != 1 {
		clean = append(clean, orientationSegment(orientation)...)
	}

	clean = append(clean, kept...)
	clean = append(clean, data[pos:]...)

	return clean, orientation, nil
}

// exifOrientation reads the orientation tag from the first directory of an
// Exif block.
func exifOrientation(payload []byte) (uint16, bool) {
	tiff, ok := bytes.CutPrefix(payload, []byte("Exif\x00\x00"))
	if !ok || len(tiff) < 8 {
		return 0, false
	}

	var order binary.ByteOrder

	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 0, false
	}

	dir := int(order.Uint32(tiff[4:]))
	if dir < 8 || dir+2 > len(tiff) {
		return 0, false
	}

	for i := range int(order.Uint16(tiff[dir:])) {
		entry := dir + 2 + i*12
		if entry+12 > len(tiff) {
			return 0, false
		}

		// Tag 0x0112 is the orientation, type 3 an unsigned 16-bit number.
		if order.Uint16(tiff[entry:]) == 0x0112 && order.Uint16(tiff[entry+2:]) == 3 {
			o := order.Uint16(tiff[entry+8:])
			return o, o >= 1 && o <= 8
		}
	}

	return 0, false
}

// orientationSegment returns an Exif segment that holds only the orientation.
func orientationSegment(orientation uint16) []byte {
	return []byte{
		0xFF, 0xE1, 0x00, 0x22, // APP1 marker, 34 bytes long.
		'E', 'x', 'i', 'f', 0x00, 0x00,
		'M', 'M', 0x00, 0x2A, 0x00, 0x00, 0x00, 0x08, // Big-endian, directory at 8.
		0x00, 0x01, // One entry:
		0x01, 0x12, 0x00, 0x03, 0x00, 0x00, 0x00, 0x01, // orientation, one 16-bit number,
		byte(orientation >> 8), byte(orientation), 0x00, 0x00, // and its value.
		0x00, 0x00, 0x00, 0x00, // No further directories.
	}
}

var pngSignature = []byte("\x89PNG\r\n\x1a\n")

// stripPNG drops Exif, text chunks (which can hold anything, XMP included), the
// modification time and anything after the end of the image.
func stripPNG(data []byte) ([]byte, error) {
	if !bytes.HasPrefix(data, pngSignature) {
		return nil, errInvalidImage
	}

	clean := make([]byte, 0, len(data))
	clean = append(clean, pngSignature...)

	for pos := len(pngSignature); ; {
		if pos+12 > len(data) {
			return nil, errInvalidImage
		}

		// Length, type, data, then a 4-byte checksum.
		end := pos + 12 + int(binary.BigEndian.Uint32(data[pos:]))
		if end > len(data) {
			return nil, errInvalidImage
		}

		switch chunk := string(data[pos+4 : pos+8]); chunk {
		case "acTL":
			return nil, errAnimatedImage
		case "eXIf", "tEXt", "zTXt", "iTXt", "tIME":
		case "IEND":
			return append(clean, data[pos:end]...), nil
		default:
			clean = append(clean, data[pos:end]...)
		}

		pos = end
	}
}

// stripWebP drops the Exif and XMP chunks and clears the flags that announce
// them.
func stripWebP(data []byte) ([]byte, error) {
	if len(data) < 12 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
		return nil, errInvalidImage
	}

	riffEnd := 8 + int(binary.LittleEndian.Uint32(data[4:]))
	if riffEnd > len(data) {
		return nil, errInvalidImage
	}

	clean := make([]byte, 0, len(data))
	clean = append(clean, data[:12]...)
	flags := -1 // Position of the VP8X flags byte in clean.

	for pos := 12; pos < riffEnd; {
		if pos+8 > riffEnd {
			return nil, errInvalidImage
		}

		// Chunks are padded to an even length.
		size := int(binary.LittleEndian.Uint32(data[pos+4:]))
		end := pos + 8 + size + size%2

		if end > riffEnd {
			return nil, errInvalidImage
		}

		switch chunk := string(data[pos : pos+4]); chunk {
		case "ANIM", "ANMF":
			return nil, errAnimatedImage
		case "EXIF", "XMP ":
		case "VP8X":
			if size < 10 {
				return nil, errInvalidImage
			}

			flags = len(clean) + 8
			clean = append(clean, data[pos:end]...)
		default:
			clean = append(clean, data[pos:end]...)
		}

		pos = end
	}

	if flags >= 0 {
		clean[flags] &^= 0x08 | 0x04 // Exif and XMP present.
	}

	binary.LittleEndian.PutUint32(clean[4:], uint32(len(clean)-8))

	return clean, nil
}
