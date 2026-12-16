package engine

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"

	in "github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage/intake"
	md "github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage/intake/internal/metadata"
	exiflib "github.com/jotadrilo/exif"
	_ "golang.org/x/image/webp"
)

const defaultJPEGQuality = 90

type ProcessOptions struct {
	IncludeRawTags bool
	JPEGQuality    int
}

type ProcessedImage struct {
	Content   []byte
	Extension string
	Report    md.MetadataReport
}

// ProcessImage extracts source metadata, fully decodes the image, applies EXIF orientation,
// re-encodes pixels into a clean image container, and verifies that EXIF metadata is absent.
func ProcessImage(content []byte, format in.ImageFormat, options ProcessOptions) (ProcessedImage, error) {
	report := md.ExtractEXIF(content, string(format), md.Options{
		ExtractGPS: true,
		IncludeRawTags: options.IncludeRawTags,
	})

	if options.JPEGQuality != 0 && (options.JPEGQuality < 1 || options.JPEGQuality > 100) {
		return ProcessedImage{Report: report}, errors.New("JPEG quality must be between 1 and 100")
	}

	_, status, findings, facts := ValidatePreflight(content, format, in.PASS, make(in.Report))
	if status != in.PASS {
		return ProcessedImage{Report: report}, fmt.Errorf("image preflight rejected: %v", findings)
	}

	source, decodedFormat, err := image.Decode(bytes.NewReader(content))
	if err != nil {
		return ProcessedImage{Report: report}, fmt.Errorf("full image decode failed: %w", err)
	}
	if decodedFormat != string(format) {
		return ProcessedImage{Report: report}, fmt.Errorf("decoded format %q does not match detected format %q", decodedFormat, format)
	}
	bounds := source.Bounds()
	if bounds.Dx() != facts.Width || bounds.Dy() != facts.Height {
		return ProcessedImage{Report: report}, errors.New("full decode dimensions differ from preflight dimensions")
	}

	orientation := metadataOrientation(report)
	oriented, err := applyEXIFOrientation(source, int(orientation))
	if err != nil {
		return ProcessedImage{Report: report}, err
	}
	source = nil

	outputFormat, extension := outputFormatFor(format)
	quality := options.JPEGQuality
	if quality == 0 {
		quality = defaultJPEGQuality
	}

	var encoded bytes.Buffer
	switch outputFormat {
	case string(in.FormatJPEG):
		err = jpeg.Encode(&encoded, oriented, &jpeg.Options{Quality: quality})
	case string(in.FormatPNG):
		err = png.Encode(&encoded, oriented)
	default:
		return ProcessedImage{Report: report}, fmt.Errorf("unsupported output format %q", outputFormat)
	}
	if err != nil {
		return ProcessedImage{Report: report}, fmt.Errorf("image re-encode failed: %w", err)
	}

	output := bytes.Clone(encoded.Bytes())
	verifiedWidth, verifiedHeight, err := verifyCleanOutput(output, outputFormat)
	if err != nil {
		return ProcessedImage{Report: report}, fmt.Errorf("output verification failed: %w", err)
	}
	if verifiedWidth != oriented.Bounds().Dx() || verifiedHeight != oriented.Bounds().Dy() {
		return ProcessedImage{Report: report}, errors.New("verified output dimensions differ from oriented pixel dimensions")
	}

	sum := sha256.Sum256(output)
	orientationState := "normalized"
	if orientation == 1 {
		orientationState = "already_normal"
	}
	report.Processing = &md.ProcessingReport{
		DecodeState:       "passed",
		OrientationValue:  orientation,
		OrientationState:  orientationState,
		ReencodeState:     "passed",
		SanitizationState: "passed",
		VerificationState: "passed",
		OutputFormat:      outputFormat,
		OutputWidth:       verifiedWidth,
		OutputHeight:      verifiedHeight,
		OutputSizeBytes:   int64(len(output)),
		OutputSHA256:      hex.EncodeToString(sum[:]),
	}

	return ProcessedImage{
		Content: output,
		Extension: extension,
		Report: report,
	}, nil
}

func metadataOrientation(report md.MetadataReport) uint16 {
	for _, observation := range report.Metadata.Orientation {
		if observation.State == md.FieldPresent && observation.Value != nil {
			return *observation.Value
		}
	}
	return 1
}

func outputFormatFor(input in.ImageFormat) (format, extension string) {
	switch input {
	case in.FormatJPEG:
		return string(in.FormatJPEG), ".jpg"
	case in.FormatPNG, in.FormatWebP:
		// x/image/webp currently supplies decoding only, so WebP input is re-encoded as PNG.
		return string(in.FormatPNG), ".png"
	default:
		return "", ""
	}
}

// applyEXIFOrientation writes source pixels into a new zero-origin NRGBA image.
// EXIF orientations 5 through 8 swap width and height.
func applyEXIFOrientation(source image.Image, orientation int) (*image.NRGBA, error) {
	if orientation < 1 || orientation > 8 {
		return nil, fmt.Errorf("invalid EXIF orientation %d", orientation)
	}
	bounds := source.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width <= 0 || height <= 0 {
		return nil, errors.New("decoded image has invalid dimensions")
	}

	outputWidth, outputHeight := width, height
	if orientation >= 5 {
		outputWidth, outputHeight = height, width
	}
	output := image.NewNRGBA(image.Rect(0, 0, outputWidth, outputHeight))

	for y := 0; y < outputHeight; y++ {
		for x := 0; x < outputWidth; x++ {
			var sourceX, sourceY int
			switch orientation {
			case 1: // top-left
				sourceX, sourceY = x, y
			case 2: // top-right: mirror horizontally
				sourceX, sourceY = width-1-x, y
			case 3: // bottom-right: rotate 180 degrees
				sourceX, sourceY = width-1-x, height-1-y
			case 4: // bottom-left: mirror vertically
				sourceX, sourceY = x, height-1-y
			case 5: // left-top: transpose across the main diagonal
				sourceX, sourceY = y, x
			case 6: // right-top: rotate 90 degrees clockwise
				sourceX, sourceY = y, height-1-x
			case 7: // right-bottom: reflect across the anti-diagonal
				sourceX, sourceY = width-1-y, height-1-x
			case 8: // left-bottom: rotate 270 degrees clockwise
				sourceX, sourceY = width-1-y, x
			}
			pixel := color.NRGBAModel.Convert(source.At(bounds.Min.X+sourceX, bounds.Min.Y+sourceY)).(color.NRGBA)
			output.SetNRGBA(x, y, pixel)
		}
	}
	return output, nil
}

func verifyCleanOutput(content []byte, expectedFormat string) (int, int, error) {
	config, format, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return 0, 0, fmt.Errorf("encoded image header cannot be read: %w", err)
	}
	if format != expectedFormat {
		return 0, 0, fmt.Errorf("encoded format %q differs from expected %q", format, expectedFormat)
	}
	if _, decodedFormat, err := image.Decode(bytes.NewReader(content)); err != nil {
		return 0, 0, fmt.Errorf("encoded image cannot be fully decoded: %w", err)
	} else if decodedFormat != expectedFormat {
		return 0, 0, fmt.Errorf("full decoder reported format %q", decodedFormat)
	}

	_, err = exiflib.Parse(content)
	if !errors.Is(err, exiflib.ErrNoExif) {
		if err == nil {
			return 0, 0, errors.New("EXIF metadata remains in sanitized output")
		}
		return 0, 0, fmt.Errorf("cannot verify EXIF removal: %w", err)
	}
	return config.Width, config.Height, nil
}
