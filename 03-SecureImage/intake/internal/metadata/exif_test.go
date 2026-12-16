package metadata

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"testing"

	exiflib "github.com/jotadrilo/exif"
)

type testTIFFEntry struct {
	id    uint16
	typ   uint16
	count uint32
	value []byte
}

func testIFDSize(entries []testTIFFEntry) int {
	size := 2 + 12*len(entries) + 4
	for _, entry := range entries {
		if len(entry.value) > 4 {
			size += len(entry.value) + (len(entry.value) & 1)
		}
	}
	return size
}

func buildTestTIFF(ifd0, gps []testTIFFEntry) []byte {
	ifd0 = append(append([]testTIFFEntry(nil), ifd0...), testTIFFEntry{
		id: 0x8825, typ: 4, count: 1, value: make([]byte, 4),
	})
	gpsOffset := 8 + testIFDSize(ifd0)
	binary.LittleEndian.PutUint32(ifd0[len(ifd0)-1].value, uint32(gpsOffset))

	data := []byte{'I', 'I', 42, 0, 8, 0, 0, 0}
	data = appendTestIFD(data, ifd0)
	data = appendTestIFD(data, gps)
	return data
}

func appendTestIFD(data []byte, entries []testTIFFEntry) []byte {
	valueOffset := len(data) + 2 + 12*len(entries) + 4
	var tail []byte
	data = binary.LittleEndian.AppendUint16(data, uint16(len(entries)))
	for _, entry := range entries {
		data = binary.LittleEndian.AppendUint16(data, entry.id)
		data = binary.LittleEndian.AppendUint16(data, entry.typ)
		data = binary.LittleEndian.AppendUint32(data, entry.count)
		if len(entry.value) <= 4 {
			value := append(append([]byte(nil), entry.value...), make([]byte, 4-len(entry.value))...)
			data = append(data, value...)
			continue
		}
		data = binary.LittleEndian.AppendUint32(data, uint32(valueOffset+len(tail)))
		tail = append(tail, entry.value...)
		if len(entry.value)&1 == 1 {
			tail = append(tail, 0)
		}
	}
	data = binary.LittleEndian.AppendUint32(data, 0)
	return append(data, tail...)
}

func testASCII(id uint16, value string) testTIFFEntry {
	return testTIFFEntry{id: id, typ: 2, count: uint32(len(value) + 1), value: append([]byte(value), 0)}
}

func testShort(id, value uint16) testTIFFEntry {
	data := binary.LittleEndian.AppendUint16(nil, value)
	return testTIFFEntry{id: id, typ: 3, count: 1, value: data}
}

func testByte(id uint16, values ...byte) testTIFFEntry {
	return testTIFFEntry{id: id, typ: 1, count: uint32(len(values)), value: values}
}

func testRational(id uint16, numeratorDenominator ...uint32) testTIFFEntry {
	var data []byte
	for _, value := range numeratorDenominator {
		data = binary.LittleEndian.AppendUint32(data, value)
	}
	return testTIFFEntry{id: id, typ: 5, count: uint32(len(numeratorDenominator) / 2), value: data}
}

func makeGPSJPEGFixture(t *testing.T) []byte {
	t.Helper()

	ifd0 := []testTIFFEntry{
		testShort(0x0112, 6),
		testASCII(0x0131, "SecureImage test camera"),
	}
	gps := []testTIFFEntry{
		testByte(0x0000, 2, 3, 0, 0),
		testASCII(0x0001, "S"),
		testRational(0x0002, 6, 1, 30, 1, 0, 1),
		testASCII(0x0003, "E"),
		testRational(0x0004, 106, 1, 49, 1, 12, 1),
		testByte(0x0005, 1),
		testRational(0x0006, 42, 1),
		testRational(0x0007, 12, 1, 30, 1, 45, 2),
		testASCII(0x0008, "08"),
		testASCII(0x0009, "A"),
		testASCII(0x000A, "3"),
		testRational(0x000B, 1, 2),
		testASCII(0x000C, "K"),
		testRational(0x000D, 25, 1),
		testASCII(0x000E, "T"),
		testRational(0x000F, 180, 1),
		testASCII(0x0010, "T"),
		testRational(0x0011, 1275, 10),
		testASCII(0x0012, "WGS-84"),
		testASCII(0x001D, "2026:12:16"),
		testRational(0x001F, 12, 1),
	}
	tiff := buildTestTIFF(ifd0, gps)

	source := image.NewRGBA(image.Rect(0, 0, 16, 8))
	for y := range 8 {
		for x := range 16 {
			source.Set(x, y, color.RGBA{R: uint8(x * 10), G: uint8(y * 20), B: 90, A: 255})
		}
	}
	var jpegBytes bytes.Buffer
	if err := jpeg.Encode(&jpegBytes, source, &jpeg.Options{Quality: 80}); err != nil {
		t.Fatal(err)
	}

	payload := append([]byte("Exif\x00\x00"), tiff...)
	segment := []byte{0xff, 0xe1}
	segment = binary.BigEndian.AppendUint16(segment, uint16(len(payload)+2))
	segment = append(segment, payload...)

	jpeg := jpegBytes.Bytes()
	out := append([]byte(nil), jpeg[:2]...)
	out = append(out, segment...)
	return append(out, jpeg[2:]...)
}

func TestOrientationDetails(t *testing.T) {
	tests := []struct {
		value       int
		rotation    int
		mirrored    bool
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
	report := ExtractEXIF([]byte{0xff, 0xd8, 0xff, 0xd9}, "jpeg", Options{ExtractGPS: true})
	if len(report.Sources) != 1 || report.Sources[0].State != ExtractionAbsent {
		t.Fatalf("expected EXIF absence, got %#v", report.Sources)
	}
	if len(report.Metadata.GPS) != 0 {
		t.Fatalf("GPS must not be fabricated when the file contains no GPS IFD: %#v", report.Metadata.GPS)
	}
}

func TestExtractsGPSLocationDirectionAndAltitudeFromEXIF(t *testing.T) {
	input := makeGPSJPEGFixture(t)
	report := ExtractEXIF(input, "jpeg", Options{ExtractGPS: true})
	if len(report.Metadata.GPS) != 1 {
		t.Fatalf("expected one GPS observation, got %#v", report.Metadata.GPS)
	}
	if len(report.Metadata.Orientation) != 1 || report.Metadata.Orientation[0].Value == nil || *report.Metadata.Orientation[0].Value != 6 {
		t.Fatalf("expected EXIF orientation 6, got %#v", report.Metadata.Orientation)
	}

	gps := report.Metadata.GPS[0]
	if gps.PositionState != FieldPresent || gps.Latitude == nil || gps.Longitude == nil {
		t.Fatalf("expected a complete GPS position, got %#v", gps)
	}
	if math.Abs(*gps.Latitude-(-6.5)) > 1e-9 || math.Abs(*gps.Longitude-106.82) > 1e-9 {
		t.Fatalf("unexpected normalized coordinates: (%f, %f)", *gps.Latitude, *gps.Longitude)
	}
	if gps.AltitudeMeters == nil || *gps.AltitudeMeters != -42 {
		t.Fatalf("expected altitude below sea level, got %#v", gps.AltitudeMeters)
	}
	if gps.ImageDirection == nil || math.Abs(gps.ImageDirection.Value-127.5) > 1e-9 || gps.ImageDirection.Reference != "T" {
		t.Fatalf("unexpected image direction: %#v", gps.ImageDirection)
	}
	if gps.Timestamp == nil || gps.Timestamp.Hour() != 12 || gps.Timestamp.Minute() != 30 || gps.Timestamp.Second() != 22 || gps.Timestamp.Nanosecond() != 500000000 {
		t.Fatalf("unexpected GPS timestamp: %#v", gps.Timestamp)
	}
	if gps.PositioningError == nil || gps.PositioningError.Ratio != 12 {
		t.Fatalf("expected horizontal positioning error, got %#v", gps.PositioningError)
	}
	if gps.Status == nil || *gps.Status != "A" {
		t.Fatalf("expected active GPS fix status, got %#v", gps.Status)
	}
	if len(report.RawTags) == 0 {
		t.Fatal("raw GPS tags must be preserved even when all-tags is disabled")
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
