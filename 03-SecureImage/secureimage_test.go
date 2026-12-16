package secureimage_test

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"

	secureimage "github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage"
)

func pngFixture(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 2, 3))
	img.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})
	img.SetNRGBA(1, 0, color.NRGBA{G: 255, A: 255})
	img.SetNRGBA(0, 1, color.NRGBA{B: 255, A: 255})
	var output bytes.Buffer
	if err := png.Encode(&output, img); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

func TestDetectFormat(t *testing.T) {
	format, err := secureimage.DetectFormat(pngFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if format != secureimage.FormatPNG {
		t.Fatalf("got %q, want %q", format, secureimage.FormatPNG)
	}
}

func TestExtractMetadataThroughPublicAPI(t *testing.T) {
	input := pngFixture(t)
	report, err := secureimage.ExtractMetadata(input, secureimage.MetadataOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if report.Input.SizeBytes != int64(len(input)) {
		t.Fatalf("reported size %d, want %d", report.Input.SizeBytes, len(input))
	}
	if report.Input.DetectedFormat != string(secureimage.FormatPNG) {
		t.Fatalf("reported format %q", report.Input.DetectedFormat)
	}
	if len(report.Sources) == 0 {
		t.Fatal("expected EXIF source status even when metadata is absent")
	}
}

func TestProcessImageThroughPublicAPI(t *testing.T) {
	input := pngFixture(t)
	result, err := secureimage.ProcessImage(input, secureimage.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Extension != ".png" {
		t.Fatalf("unexpected extension %q", result.Extension)
	}
	if len(result.Content) == 0 {
		t.Fatal("sanitized image is empty")
	}
	if result.Report.Processing == nil {
		t.Fatal("processing report is missing")
	}
	if result.Report.Processing.VerificationState != "passed" {
		t.Fatalf("unexpected verification state %q", result.Report.Processing.VerificationState)
	}
	if result.Report.Processing.OutputWidth != 2 || result.Report.Processing.OutputHeight != 3 {
		t.Fatalf("unexpected dimensions: %dx%d", result.Report.Processing.OutputWidth, result.Report.Processing.OutputHeight)
	}
}

func TestProcessReader(t *testing.T) {
	input := pngFixture(t)
	result, err := secureimage.ProcessReader(bytes.NewReader(input), secureimage.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Content) == 0 {
		t.Fatal("expected sanitized image")
	}
}

func TestRejectsEmptyInput(t *testing.T) {
	_, err := secureimage.ProcessImage(nil, secureimage.Options{})
	if !errors.Is(err, secureimage.ErrEmptyInput) {
		t.Fatalf("got %v, want ErrEmptyInput", err)
	}
}

func TestRejectsUnsupportedFormat(t *testing.T) {
	_, err := secureimage.ProcessImage([]byte("not an image"), secureimage.Options{})
	if !errors.Is(err, secureimage.ErrUnsupportedFormat) {
		t.Fatalf("got %v, want ErrUnsupportedFormat", err)
	}
}

func TestRejectsOversizedInput(t *testing.T) {
	input := make([]byte, secureimage.MaxInputBytes+1)
	_, err := secureimage.ProcessImage(input, secureimage.Options{})
	if !errors.Is(err, secureimage.ErrInputTooLarge) {
		t.Fatalf("got %v, want ErrInputTooLarge", err)
	}
}
