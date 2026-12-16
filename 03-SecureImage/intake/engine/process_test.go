package engine

import (
	"bytes"
	"errors"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	in "github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage/intake"
	exiflib "github.com/jotadrilo/exif"
)

func makeOrientationFixture() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 3))
	colours := []color.NRGBA{
		{R: 255, A: 255}, {G: 255, A: 255},
		{B: 255, A: 255}, {R: 255, G: 255, A: 255},
		{R: 255, B: 255, A: 255}, {G: 255, B: 255, A: 255},
	}
	for i, pixel := range colours {
		img.SetNRGBA(i%2, i/2, pixel)
	}
	return img
}

func TestApplyEXIFOrientationDimensions(t *testing.T) {
	source := makeOrientationFixture()
	for orientation := 1; orientation <= 8; orientation++ {
		got, err := applyEXIFOrientation(source, orientation)
		if err != nil {
			t.Fatalf("orientation %d: %v", orientation, err)
		}
		wantWidth, wantHeight := 2, 3
		if orientation >= 5 {
			wantWidth, wantHeight = 3, 2
		}
		if got.Bounds().Dx() != wantWidth || got.Bounds().Dy() != wantHeight {
			t.Fatalf("orientation %d: got %dx%d, want %dx%d", orientation, got.Bounds().Dx(), got.Bounds().Dy(), wantWidth, wantHeight)
		}
	}
}

func TestApplyEXIFOrientationPixelMapping(t *testing.T) {
	source := makeOrientationFixture()
	tests := []struct {
		orientation int
		want        [][2]int
	}{
		{1, [][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}, {0, 2}, {1, 2}}},
		{2, [][2]int{{1, 0}, {0, 0}, {1, 1}, {0, 1}, {1, 2}, {0, 2}}},
		{3, [][2]int{{1, 2}, {0, 2}, {1, 1}, {0, 1}, {1, 0}, {0, 0}}},
		{4, [][2]int{{0, 2}, {1, 2}, {0, 1}, {1, 1}, {0, 0}, {1, 0}}},
		{5, [][2]int{{0, 0}, {0, 1}, {1, 0}, {1, 1}, {2, 0}, {2, 1}}},
		{6, [][2]int{{2, 0}, {2, 1}, {1, 0}, {1, 1}, {0, 0}, {0, 1}}},
		{7, [][2]int{{2, 1}, {2, 0}, {1, 1}, {1, 0}, {0, 1}, {0, 0}}},
		{8, [][2]int{{0, 1}, {0, 0}, {1, 1}, {1, 0}, {2, 1}, {2, 0}}},
	}
	for _, test := range tests {
		got, err := applyEXIFOrientation(source, test.orientation)
		if err != nil {
			t.Fatal(err)
		}
		for sourceIndex, target := range test.want {
			sourcePixel := source.NRGBAAt(sourceIndex%2, sourceIndex/2)
			targetPixel := got.NRGBAAt(target[0], target[1])
			if sourcePixel != targetPixel {
				t.Fatalf("orientation %d source pixel %d mapped to wrong destination pixel", test.orientation, sourceIndex)
			}
		}
	}
}

func TestProcessPNGReencodesAndStripsEXIF(t *testing.T) {
	var input bytes.Buffer
	if err := png.Encode(&input, makeOrientationFixture()); err != nil {
		t.Fatal(err)
	}
	result, err := ProcessImage(input.Bytes(), in.FormatPNG, ProcessOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Extension != ".png" {
		t.Fatalf("unexpected output extension %q", result.Extension)
	}
	if result.Report.Processing == nil || result.Report.Processing.VerificationState != "passed" {
		t.Fatalf("output processing was not verified: %#v", result.Report.Processing)
	}
	if result.Report.Processing.OutputWidth != 2 || result.Report.Processing.OutputHeight != 3 {
		t.Fatalf("unexpected output dimensions: %#v", result.Report.Processing)
	}
	if _, err := exiflib.Parse(result.Content); !errors.Is(err, exiflib.ErrNoExif) {
		t.Fatalf("expected output without EXIF, got %v", err)
	}
}

func TestProcessJPEGReencodesAndStripsEXIF(t *testing.T) {
	var input bytes.Buffer
	if err := jpeg.Encode(&input, makeOrientationFixture(), &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	result, err := ProcessImage(input.Bytes(), in.FormatJPEG, ProcessOptions{JPEGQuality: 85})
	if err != nil {
		t.Fatal(err)
	}
	if result.Extension != ".jpg" {
		t.Fatalf("unexpected output extension %q", result.Extension)
	}
	if result.Report.Processing == nil || result.Report.Processing.OutputFormat != string(in.FormatJPEG) {
		t.Fatalf("unexpected processing result: %#v", result.Report.Processing)
	}
	if _, err := exiflib.Parse(result.Content); !errors.Is(err, exiflib.ErrNoExif) {
		t.Fatalf("expected JPEG output without EXIF, got %v", err)
	}
}


func makeEXIFOrientationTIFF(orientation uint16) []byte {
	tiff := []byte{'I', 'I', 42, 0, 8, 0, 0, 0}
	tiff = binary.LittleEndian.AppendUint16(tiff, 1)
	tiff = binary.LittleEndian.AppendUint16(tiff, 0x0112)
	tiff = binary.LittleEndian.AppendUint16(tiff, 3)
	tiff = binary.LittleEndian.AppendUint32(tiff, 1)
	tiff = binary.LittleEndian.AppendUint16(tiff, orientation)
	tiff = append(tiff, 0, 0)
	tiff = append(tiff, 0, 0, 0, 0)
	return tiff
}

func addJPEGEXIFSegment(jpegBytes, tiff []byte) []byte {
	payload := append([]byte("Exif\x00\x00"), tiff...)
	segment := []byte{0xff, 0xe1}
	segment = binary.BigEndian.AppendUint16(segment, uint16(len(payload)+2))
	segment = append(segment, payload...)

	output := append([]byte(nil), jpegBytes[:2]...)
	output = append(output, segment...)
	return append(output, jpegBytes[2:]...)
}

func TestProcessJPEGAppliesEmbeddedEXIFOrientation(t *testing.T) {
	var input bytes.Buffer
	if err := jpeg.Encode(&input, makeOrientationFixture(), &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	source := addJPEGEXIFSegment(input.Bytes(), makeEXIFOrientationTIFF(6))

	result, err := ProcessImage(source, in.FormatJPEG, ProcessOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Report.Processing == nil {
		t.Fatal("missing processing report")
	}
	if result.Report.Processing.OrientationValue != 6 {
		t.Fatalf("reported orientation %d, want 6", result.Report.Processing.OrientationValue)
	}
	if result.Report.Processing.OutputFormat != string(in.FormatJPEG) ||
		result.Report.Processing.OutputWidth != 3 ||
		result.Report.Processing.OutputHeight != 2 {
		t.Fatalf("orientation was not applied: %#v", result.Report.Processing)
	}
	if _, err := exiflib.Parse(result.Content); !errors.Is(err, exiflib.ErrNoExif) {
		t.Fatalf("sanitized output still contains EXIF: %v", err)
	}
}

func TestProcessImageRejectsUnsupportedFormat(t *testing.T) {
	_, err := ProcessImage([]byte("not an image"), in.ImageFormat("gif"), ProcessOptions{})
	if err == nil {
		t.Fatal("expected unsupported image to be rejected")
	}
}

func TestApplyEXIFOrientationRejectsInvalidValue(t *testing.T) {
	if _, err := applyEXIFOrientation(makeOrientationFixture(), 9); err == nil {
		t.Fatal("expected invalid orientation to be rejected")
	}
}
