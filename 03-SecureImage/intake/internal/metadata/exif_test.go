package metadata

import (
	"testing"

	exiflib "github.com/jotadrilo/exif"
)

func TestOrientationDetails(t *testing.T) {
	tests := []struct {
		value int
		rotation int
		mirrored bool
		description string
	}{
		{1, 0, false, "normal"},
		{2, 0, true, "mirror_horizontal"},
		{3, 180, false, "rotate_180"},
		{4, 180, true, "mirror_vertical"},
		{5, 270, true, "transpose"},
		{6, 90, false, "rotate_90_clockwise"},
		{7, 90, true, "transverse"},
		{8, 270, false, "rotate_270_clockwise"},
	}
	for _, test := range tests {
		rotation, mirrored, description := orientationDetails(test.value)
		if rotation != test.rotation || mirrored != test.mirrored || description != test.description {
			t.Fatalf("orientation %d: got (%d, %v, %q)", test.value, rotation, mirrored, description)
		}
	}
}

func TestExtractionReportsNoEXIFWithoutInventingLocation(t *testing.T) {
	// A minimal JPEG containing SOI and EOI but no metadata.
	report := ExtractEXIF([]byte{0xff, 0xd8, 0xff, 0xd9}, "jpeg", Options{ExtractGPS: true})
	if len(report.Sources) != 1 || report.Sources[0].State != ExtractionAbsent {
		t.Fatalf("expected EXIF absence, got %#v", report.Sources)
	}
	if len(report.Metadata.GPS) != 0 {
		t.Fatalf("GPS must not be fabricated when the file contains no GPS IFD: %#v", report.Metadata.GPS)
	}
}

func TestExtractionRejectsUnknownContainer(t *testing.T) {
	report := ExtractEXIF([]byte("not an image"), "unknown", Options{ExtractGPS: true})
	if len(report.Sources) != 1 || report.Sources[0].State != ExtractionUnsupported {
		t.Fatalf("expected unsupported container, got %#v", report.Sources)
	}
}

func TestLibraryErrorClassification(t *testing.T) {
	if got := extractionErrorState(exiflib.ErrTooLarge); got != ExtractionLimitExceeded {
		t.Fatalf("ErrTooLarge mapped to %v", got)
	}
	if got := extractionErrorState(exiflib.ErrMalformed); got != ExtractionMalformed {
		t.Fatalf("ErrMalformed mapped to %v", got)
	}
}
