package metadata

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"

	in "github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage/intake"
	exiflib "github.com/jotadrilo/exif"
)

// ExtractEXIF extracts source metadata before any pixel decoding, re-encoding, or sanitization.
// GPS tags are always retained; IncludeRawTags additionally retains non-GPS EXIF tags.
func ExtractEXIF(data []byte, detectedFormat string, opts Options) MetadataReport {
	sum := sha256.Sum256(data)
	report := MetadataReport{
		SchemaVersion: 1,
		Input: InputInfo{DetectedFormat: detectedFormat, SizeBytes: int64(len(data)), SHA256: hex.EncodeToString(sum[:])},
		Sources: make([]SourceResult, 0, 1),
		RawTags: make([]RawTag, 0),
		Findings: make([]MetadataFinding, 0),
	}
	if len(data) == 0 {
		report.Sources = append(report.Sources, SourceResult{Source: SourceEXIF, State: ExtractionFailed})
		appendFinding(&report, "EXIF_EMPTY_INPUT", "input", SeverityError, in.ErrEmptyMetadata)
		return report
	}

	parsed, err := exiflib.Parse(data)
	if err != nil {
		state := extractionErrorState(err)
		report.Sources = append(report.Sources, SourceResult{Source: SourceEXIF, State: state})
		if state != ExtractionAbsent && state != ExtractionUnsupported {
			appendFinding(&report, "EXIF_EXTRACTION_FAILED", "exif", SeverityWarning, err)
		}
		return report
	}

	report.Sources = append(report.Sources, SourceResult{Source: SourceEXIF, State: ExtractionCompleted})
	extractOrientation(parsed, &report)
	extractDeviceAndSoftware(parsed, &report)
	extractCaptureTimes(parsed, &report)
	if opts.ExtractGPS {
		if observation, found := extractGPS(parsed, &report); found {
			report.Metadata.GPS = append(report.Metadata.GPS, observation)
		}
	}
	if opts.IncludeRawTags {
		for tag := range parsed.Tags() {
			if tag.IFD == exiflib.GPSIFD {
				continue
			}
			report.RawTags = append(report.RawTags, makeRawTag(tag))
		}
	}
	return report
}

func extractionErrorState(err error) ExtractionState {
	switch {
	case errors.Is(err, exiflib.ErrNoExif):
		return ExtractionAbsent
	case errors.Is(err, exiflib.ErrUnknownFormat):
		return ExtractionUnsupported
	case errors.Is(err, exiflib.ErrTooLarge):
		return ExtractionLimitExceeded
	case errors.Is(err, exiflib.ErrMalformed),
		errors.Is(err, exiflib.ErrType),
		errors.Is(err, exiflib.ErrIndex),
		errors.Is(err, exiflib.ErrZeroDenominator):
		return ExtractionMalformed
	default:
		return ExtractionFailed
	}
}

func extractOrientation(parsed exiflib.Exif, report *MetadataReport) {
	tag, ok := parsed.Tag(exiflib.IFD0, exiflib.TagOrientation)
	if !ok {
		report.Metadata.Orientation = append(report.Metadata.Orientation, OrientationObservation{Source: SourceEXIF, State: FieldAbsent})
		return
	}
	value, err := tag.Int(0)
	if err != nil || value < 1 || value > 8 {
		report.Metadata.Orientation = append(report.Metadata.Orientation, OrientationObservation{Source: SourceEXIF, State: FieldInvalid})
		appendFinding(report, "EXIF_ORIENTATION_INVALID", "orientation", SeverityWarning, errors.New("orientation must be an integer from 1 through 8"))
		return
	}
	v := uint16(value)
	rotation, mirrored, description := orientationDetails(int(value))
	report.Metadata.Orientation = append(report.Metadata.Orientation, OrientationObservation{
		Source: SourceEXIF, State: FieldPresent, Value: &v,
		RotationDegrees: rotation, Mirrored: mirrored, Description: description,
	})
}

func orientationDetails(value int) (rotation int, mirrored bool, description string) {
	switch value {
	case 1: return 0, false, "normal"
	case 2: return 0, true, "mirror_horizontal"
	case 3: return 180, false, "rotate_180"
	case 4: return 180, true, "mirror_vertical"
	case 5: return 270, true, "transpose"
	case 6: return 90, false, "rotate_90_clockwise"
	case 7: return 90, true, "transverse"
	case 8: return 270, false, "rotate_270_clockwise"
	default: return 0, false, "unknown"
	}
}

func extractDeviceAndSoftware(parsed exiflib.Exif, report *MetadataReport) {
	makeValue := strings.TrimSpace(parsed.Make())
	modelValue := strings.TrimSpace(parsed.Model())
	if makeValue != "" || modelValue != "" {
		obs := DeviceObservation{Source: SourceEXIF, State: FieldPresent}
		if makeValue != "" { obs.Make = stringPointer(makeValue) }
		if modelValue != "" { obs.Model = stringPointer(modelValue) }
		if makeValue == "" || modelValue == "" { obs.State = FieldPartial }
		report.Metadata.Devices = append(report.Metadata.Devices, obs)
	}
	if tag, ok := parsed.Tag(exiflib.IFD0, exiflib.TagSoftware); ok {
		if value, err := tag.Text(); err == nil && strings.TrimSpace(value) != "" {
			report.Metadata.Software = append(report.Metadata.Software, StringObservation{
				Source: SourceEXIF, State: FieldPresent, Name: "software", Value: stringPointer(strings.TrimSpace(value)),
			})
		}
	}
}

func extractCaptureTimes(parsed exiflib.Exif, report *MetadataReport) {
	raw := EXIFExtendedTimeRaw{
		DateTimeOriginal: textTagPointer(parsed, exiflib.ExifIFD, exiflib.TagDateTimeOriginal),
		OffsetTimeOriginal: textTagPointer(parsed, exiflib.ExifIFD, exiflib.TagOffsetTimeOriginal),
		SubSecTimeOriginal: textTagPointer(parsed, exiflib.ExifIFD, exiflib.TagSubSecTimeOriginal),
		CreateDate: textTagPointer(parsed, exiflib.ExifIFD, exiflib.TagDateTimeDigitized),
		OffsetTimeDigitized: textTagPointer(parsed, exiflib.ExifIFD, exiflib.TagOffsetTimeDigitized),
		ModifyDate: textTagPointer(parsed, exiflib.IFD0, exiflib.TagDateTime),
		OffsetTime: textTagPointer(parsed, exiflib.ExifIFD, exiflib.TagOffsetTime),
		GPSDateStamp: textTagPointer(parsed, exiflib.GPSIFD, 0x001D),
		GPSTimeStamp: gpsTimeText(parsed),
	}
	observations, findings := nomalizeTime(raw)
	report.Metadata.CaptureTime = append(report.Metadata.CaptureTime, observations...)
	report.Findings = append(report.Findings, findings...)

	if parsedTime, hasOffset, ok := parsed.DateTimeOriginal(); ok {
		for i := range report.Metadata.CaptureTime {
			if report.Metadata.CaptureTime[i].Kind == TimeOriginal && report.Metadata.CaptureTime[i].Parsed == nil {
				report.Metadata.CaptureTime[i].Parsed = &parsedTime
				report.Metadata.CaptureTime[i].HasOffset = hasOffset
				report.Metadata.CaptureTime[i].State = FieldPresent
				return
			}
		}
		report.Metadata.CaptureTime = append(report.Metadata.CaptureTime, TimeObservation{
			Source: SourceEXIF, Kind: TimeOriginal, State: FieldPresent, Parsed: &parsedTime, HasOffset: hasOffset,
		})
	}
}

func textTagPointer(parsed exiflib.Exif, directory exiflib.IFD, id uint16) *string {
	tag, ok := parsed.Tag(directory, id)
	if !ok { return nil }
	value, err := tag.Text()
	if err != nil { return nil }
	return stringPointer(value)
}

func gpsTimeText(parsed exiflib.Exif) *string {
	tag, ok := parsed.Tag(exiflib.GPSIFD, 0x0007)
	if !ok || tag.Type != exiflib.Rational || tag.Count != 3 { return nil }
	parts := [3]float64{}
	for i := range 3 {
		value, err := rationalValue(tag, i)
		if err != nil { return nil }
		parts[i] = value
	}
	seconds := strconv.FormatFloat(parts[2], 'f', 9, 64)
	if dot := strings.IndexByte(seconds, '.'); dot >= 0 {
		seconds = strings.TrimRight(seconds, "0")
		seconds = strings.TrimRight(seconds, ".")
	}
	if len(seconds) < 2 { seconds = "0" + seconds }
	return stringPointer(fmt.Sprintf("%02d:%02d:%s", int(parts[0]), int(parts[1]), seconds))
}

func makeRawTag(tag exiflib.Tag) RawTag {
	value, encoding, truncated := rawTagValue(tag)
	name := fmt.Sprintf("Tag_0x%04X", tag.ID)
	if tag.IFD == exiflib.GPSIFD {
		if gpsName, ok := gpsTagNames[tag.ID]; ok { name = gpsName }
	}
	return RawTag{
		Source: SourceEXIF, Group: tag.IFD.String(), ID: fmt.Sprintf("0x%04X", tag.ID),
		Name: name, Type: tag.Type.String(), Count: tag.Count,
		Value: value, ValueEncoding: encoding, Truncated: truncated,
	}
}

func rawTagValue(tag exiflib.Tag) (string, string, bool) {
	if !tag.Valid() { return "", "unreadable", false }
	if tag.Type == exiflib.ASCII {
		value, err := tag.Text()
		if err == nil {
			truncated := len(value) > maxRawTagBytes
			if truncated { value = value[:maxRawTagBytes] }
			return value, "text", truncated
		}
	}
	if tag.Type == exiflib.Rational || tag.Type == exiflib.SRational {
		items := make([]string, 0, min(int(tag.Count), maxRawTagValues))
		for i := 0; i < int(tag.Count) && i < maxRawTagValues; i++ {
			n, d, err := tag.Rat(i)
			if err != nil { items = append(items, "unreadable") } else { items = append(items, fmt.Sprintf("%d/%d", n, d)) }
		}
		return strings.Join(items, ","), "rational", tag.Count > maxRawTagValues
	}
	if isIntegerEXIFType(tag.Type) {
		items := make([]string, 0, min(int(tag.Count), maxRawTagValues))
		for i := 0; i < int(tag.Count) && i < maxRawTagValues; i++ {
			value, err := tag.Int(i)
			if err != nil { items = append(items, "unreadable") } else { items = append(items, strconv.FormatInt(value, 10)) }
		}
		return strings.Join(items, ","), "integer", tag.Count > maxRawTagValues
	}
	raw := tag.Bytes()
	truncated := len(raw) > maxRawTagBytes
	if truncated { raw = raw[:maxRawTagBytes] }
	return hex.EncodeToString(raw), "hex", truncated
}

func isIntegerEXIFType(value exiflib.Type) bool {
	switch value {
	case exiflib.Byte, exiflib.Short, exiflib.Long, exiflib.SByte, exiflib.SShort,
		exiflib.SLong, exiflib.IFDType, exiflib.Long8, exiflib.SLong8, exiflib.IFD8:
		return true
	default:
		return false
	}
}

func appendFinding(report *MetadataReport, code, field string, severity FindingSeverity, err error) {
	if err == nil { return }
	report.Findings = append(report.Findings, MetadataFinding{
		Code: code, Severity: severity, Field: field,
		Sources: []MetadataSource{SourceEXIF}, Message: err.Error(),
	})
}

func stringPointer(value string) *string { return &value }
