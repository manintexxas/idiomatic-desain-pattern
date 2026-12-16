// Package secureimage exposes the public API for SecureImage.
//
// It extracts source-image metadata, including GPS evidence, and can produce
// a re-encoded image with embedded metadata removed. The source byte slice is
// never modified.
package secureimage

import (
	"errors"
	"fmt"
	"io"

	in "github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage/intake"
	"github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage/intake/engine"
)

const MaxInputBytes int64 = 32 << 20

var (
	ErrEmptyInput        = errors.New("secureimage: image input is empty")
	ErrInputTooLarge     = errors.New("secureimage: image input exceeds maximum size")
	ErrUnsupportedFormat = errors.New("secureimage: unsupported image format")
	ErrNilReader         = errors.New("secureimage: input reader is nil")
)

type ImageFormat = in.ImageFormat

const (
	FormatUnknown = in.FormatUnknown
	FormatJPEG    = in.FormatJPEG
	FormatPNG     = in.FormatPNG
	FormatWebP    = in.FormatWebP
)

type Options struct {
	// IncludeRawTags includes additional non-GPS EXIF tags in the report.
	// GPS tags are always extracted.
	IncludeRawTags bool

	// JPEGQuality controls JPEG output quality (1-100). Zero uses the
	// engine default quality of 90. It does not affect PNG output.
	JPEGQuality int
}

type MetadataOptions struct {
	// IncludeRawTags includes additional non-GPS EXIF tags in the report.
	// GPS tags are always extracted.
	IncludeRawTags bool
}

type (
	ProcessedImage          = engine.ProcessedImage
	MetadataReport          = engine.MetadataReport
	MetadataSource          = engine.MetadataSource
	ExtractionState         = engine.ExtractionState
	FieldState              = engine.FieldState
	TimeKind                = engine.TimeKind
	FindingSeverity         = engine.FindingSeverity
	SourceResult            = engine.SourceResult
	ExtractedMetadata       = engine.ExtractedMetadata
	GPSObservation          = engine.GPSObservation
	GPSMeasureObservation   = engine.GPSMeasureObservation
	TimeObservation         = engine.TimeObservation
	InputInfo               = engine.InputInfo
	OrientationObservation  = engine.OrientationObservation
	DeviceObservation       = engine.DeviceObservation
	StringObservation       = engine.StringObservation
	MetadataFinding         = engine.MetadataFinding
	ProcessingReport        = engine.ProcessingReport
	RawTag                  = engine.RawTag
	Rational                = engine.Rational
)

const (
	SourceEXIF = engine.SourceEXIF
	SourceXMP  = engine.SourceXMP
	SourceIPTC = engine.SourceIPTC
	SourceC2PA = engine.SourceC2PA
)

const (
	TimeOriginal = engine.TimeOriginal
	TimeGPS      = engine.TimeGPS
	TimeCreated  = engine.TimeCreated
	TimeModified = engine.TimeModified
)

const (
	ExtractionCompleted     = engine.ExtractionCompleted
	ExtractionAbsent        = engine.ExtractionAbsent
	ExtractionPartial       = engine.ExtractionPartial
	ExtractionMalformed     = engine.ExtractionMalformed
	ExtractionUnsupported   = engine.ExtractionUnsupported
	ExtractionSkipped       = engine.ExtractionSkipped
	ExtractionLimitExceeded = engine.ExtractionLimitExceeded
	ExtractionFailed        = engine.ExtractionFailed
)

const (
	FieldPresent     = engine.FieldPresent
	FieldAbsent      = engine.FieldAbsent
	FieldPartial     = engine.FieldPartial
	FieldInvalid     = engine.FieldInvalid
	FieldSkipped     = engine.FieldSkipped
	FieldUnsupported = engine.FieldUnsupported
)

const (
	SeverityInfo    = engine.SeverityInfo
	SeverityWarning = engine.SeverityWarning
	SeverityError   = engine.SeverityError
)

// DetectFormat identifies JPEG, PNG, or WebP by its binary signature.
// It does not prove that the complete image structure is valid. ProcessImage
// performs bounded preflight and full decoding checks.
func DetectFormat(content []byte) (ImageFormat, error) {
	if err := validateInput(content); err != nil {
		return FormatUnknown, err
	}
	format := engine.DetectImageFormat(content)
	if format == in.FormatUnknown {
		return FormatUnknown, ErrUnsupportedFormat
	}
	return format, nil
}

// ExtractMetadata reads metadata from the original image bytes without
// decoding or modifying its pixels. GPS extraction is always enabled.
// Malformed or absent EXIF is represented in MetadataReport and Findings.
func ExtractMetadata(content []byte, options MetadataOptions) (MetadataReport, error) {
	if err := validateInput(content); err != nil {
		return MetadataReport{}, err
	}
	format, err := DetectFormat(content)
	if err != nil {
		return MetadataReport{}, err
	}
	return engine.ExtractImageMetadata(content, format, options.IncludeRawTags), nil
}

// ProcessImage extracts source metadata, validates and fully decodes the
// image, applies EXIF orientation, re-encodes pixels, and verifies that EXIF
// metadata is absent from the output.
//
// When processing fails after metadata extraction, the returned value may
// still contain Report so callers can retain source metadata findings.
func ProcessImage(content []byte, options Options) (ProcessedImage, error) {
	if err := validateInput(content); err != nil {
		return ProcessedImage{}, err
	}
	format, err := DetectFormat(content)
	if err != nil {
		return ProcessedImage{}, err
	}
	return engine.ProcessImage(content, format, engine.ProcessOptions{
		IncludeRawTags: options.IncludeRawTags,
		JPEGQuality:    options.JPEGQuality,
	})
}

// ProcessReader reads at most MaxInputBytes+1 bytes, rejects oversized input,
// and then runs ProcessImage.
func ProcessReader(reader io.Reader, options Options) (ProcessedImage, error) {
	if reader == nil {
		return ProcessedImage{}, ErrNilReader
	}
	content, err := io.ReadAll(io.LimitReader(reader, MaxInputBytes+1))
	if err != nil {
		return ProcessedImage{}, fmt.Errorf("secureimage: read input: %w", err)
	}
	if int64(len(content)) > MaxInputBytes {
		return ProcessedImage{}, fmt.Errorf("%w: maximum is %d bytes", ErrInputTooLarge, MaxInputBytes)
	}
	return ProcessImage(content, options)
}

func validateInput(content []byte) error {
	if len(content) == 0 {
		return ErrEmptyInput
	}
	if int64(len(content)) > MaxInputBytes {
		return fmt.Errorf("%w: maximum is %d bytes; received %d bytes", ErrInputTooLarge, MaxInputBytes, len(content))
	}
	return nil
}
