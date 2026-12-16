package metadata

import (
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	exiflib "github.com/jotadrilo/exif"
)

const (
	maxRawTagBytes  = 256
	maxRawTagValues = 32
)

var gpsTagNames = map[uint16]string{
	0x0000:"GPSVersionID", 0x0001:"GPSLatitudeRef", 0x0002:"GPSLatitude",
	0x0003:"GPSLongitudeRef", 0x0004:"GPSLongitude", 0x0005:"GPSAltitudeRef",
	0x0006:"GPSAltitude", 0x0007:"GPSTimeStamp", 0x0008:"GPSSatellites",
	0x0009:"GPSStatus", 0x000A:"GPSMeasureMode", 0x000B:"GPSDOP",
	0x000C:"GPSSpeedRef", 0x000D:"GPSSpeed", 0x000E:"GPSTrackRef",
	0x000F:"GPSTrack", 0x0010:"GPSImgDirectionRef", 0x0011:"GPSImgDirection",
	0x0012:"GPSMapDatum", 0x0013:"GPSDestLatitudeRef", 0x0014:"GPSDestLatitude",
	0x0015:"GPSDestLongitudeRef", 0x0016:"GPSDestLongitude", 0x0017:"GPSDestBearingRef",
	0x0018:"GPSDestBearing", 0x0019:"GPSDestDistanceRef", 0x001A:"GPSDestDistance",
	0x001B:"GPSProcessingMethod", 0x001C:"GPSAreaInformation", 0x001D:"GPSDateStamp",
	0x001E:"GPSDifferential", 0x001F:"GPSHPositioningError",
}

func extractGPS(parsed exiflib.Exif, report *MetadataReport) (GPSObservation, bool) {
	tags := make(map[uint16]exiflib.Tag)
	for tag := range parsed.Tags() {
		if tag.IFD != exiflib.GPSIFD { continue }
		tags[tag.ID] = tag
		report.RawTags = append(report.RawTags, makeRawTag(tag))
	}
	if len(tags) == 0 { return GPSObservation{}, false }

	obs := GPSObservation{
		Source: SourceEXIF, State: FieldPresent, PositionState: FieldAbsent,
		FieldStates: make(map[string]FieldState),
	}

	latitude, latState, latErr := readCoordinate(tags[0x0002], tags[0x0001], 90)
	longitude, lonState, lonErr := readCoordinate(tags[0x0004], tags[0x0003], 180)
	obs.FieldStates["latitude"] = latState
	obs.FieldStates["longitude"] = lonState

	latRef := asciiTagPointer(tags, 0x0001)
	lonRef := asciiTagPointer(tags, 0x0003)
	raw := EXIFGPSRaw{
		Latitude: rationalPointer(latitude), LatitudeRef: latRef,
		Longitude: rationalPointer(longitude), LongitudeRef: lonRef,
		PositioningError: rationalTagPointer(tags, 0x001F),
		MapDatum: asciiTagPointer(tags, 0x0012),
	}
	normalized, findings := normalizeGPS(raw)
	obs.Latitude, obs.Longitude = normalized.Latitude, normalized.Longitude
	obs.PositioningError, obs.MapDatum = normalized.PositioningError, normalized.MapDatum
	for _, finding := range findings {
		report.Findings = append(report.Findings, finding)
	}
	if latErr != nil { appendFinding(report, "GPS_LATITUDE_DMS_INVALID", "GPS_LATITUDE", SeverityWarning, latErr) }
	if lonErr != nil { appendFinding(report, "GPS_LONGITUDE_DMS_INVALID", "GPS_LONGITUDE", SeverityWarning, lonErr) }

	switch {
	case obs.Latitude != nil && obs.Longitude != nil:
		obs.PositionState = FieldPresent
	case latState == FieldInvalid || lonState == FieldInvalid:
		obs.PositionState = FieldInvalid
	case latState != FieldAbsent || lonState != FieldAbsent:
		obs.PositionState = FieldPartial
	default:
		obs.PositionState = FieldAbsent
	}
	if obs.PositionState != FieldPresent { obs.State = FieldPartial }

	obs.GPSVersion = byteVersionPointer(tags[0x0000])
	obs.AltitudeMeters, obs.AltitudeReference = readAltitude(tags[0x0006], tags[0x0005], report, &obs)
	obs.Timestamp = readGPSTimestamp(tags[0x001D], tags[0x0007], report, &obs)
	obs.Satellites = readASCIIPointer(tags[0x0008], "satellites", report, &obs)
	obs.Status = readASCIIPointer(tags[0x0009], "status", report, &obs)
	if obs.Status != nil && strings.EqualFold(strings.TrimSpace(*obs.Status), "V") {
		obs.PositionState = FieldInvalid
		obs.State = FieldPartial
		appendFinding(report, "GPS_FIX_VOID", "GPS_STATUS", SeverityWarning, errors.New("GPSStatus marks the measurement as void"))
	}
	obs.MeasureMode = readASCIIPointer(tags[0x000A], "measure_mode", report, &obs)
	obs.DOP = readRationalFloatPointer(tags[0x000B], "dop", report, &obs)
	obs.Speed = readMeasure(tags[0x000D], tags[0x000C], "speed", report, &obs)
	obs.Track = readMeasure(tags[0x000F], tags[0x000E], "track", report, &obs)
	obs.ImageDirection = readMeasure(tags[0x0011], tags[0x0010], "image_direction", report, &obs)
	obs.DestinationLatitude = readDestinationCoordinate(tags[0x0014], tags[0x0013], 90, "destination_latitude", report, &obs)
	obs.DestinationLongitude = readDestinationCoordinate(tags[0x0016], tags[0x0015], 180, "destination_longitude", report, &obs)
	obs.DestinationBearing = readMeasure(tags[0x0018], tags[0x0017], "destination_bearing", report, &obs)
	obs.DestinationDistance = readMeasure(tags[0x001A], tags[0x0019], "destination_distance", report, &obs)
	obs.ProcessingMethod = readUndefinedTextPointer(tags[0x001B], "processing_method", report, &obs)
	obs.AreaInformation = readUndefinedTextPointer(tags[0x001C], "area_information", report, &obs)
	obs.Differential = readUint16Pointer(tags[0x001E], "differential", report, &obs)

	if obs.PositioningError != nil { obs.FieldStates["positioning_error"] = FieldPresent }
	if obs.MapDatum != nil { obs.FieldStates["map_datum"] = FieldPresent }
	return obs, true
}

func readCoordinate(valueTag, refTag exiflib.Tag, maximum float64) (*float64, FieldState, error) {
	if !valueTag.Valid() && !refTag.Valid() { return nil, FieldAbsent, nil }
	if !valueTag.Valid() || !refTag.Valid() { return nil, FieldPartial, errors.New("coordinate value or reference is missing") }

	ref, err := refTag.Text()
	if err != nil { return nil, FieldInvalid, fmt.Errorf("invalid coordinate reference: %w", err) }
	ref = strings.ToUpper(strings.TrimSpace(ref))
	if maximum == 90 && ref != "N" && ref != "S" { return nil, FieldInvalid, errors.New("latitude reference must be N or S") }
	if maximum == 180 && ref != "E" && ref != "W" { return nil, FieldInvalid, errors.New("longitude reference must be E or W") }

	value, err := dmsToDecimal(valueTag, maximum)
	if err != nil { return nil, FieldInvalid, err }
	if ref == "S" || ref == "W" { value = -value }
	return &value, FieldPresent, nil
}

func dmsToDecimal(tag exiflib.Tag, maximum float64) (float64, error) {
	if tag.Type != exiflib.Rational || tag.Count != 3 {
		return 0, errors.New("coordinate must contain exactly three unsigned rational values")
	}
	values := [3]float64{}
	for i := range values {
		numerator, denominator, err := tag.Rat(i)
		if err != nil { return 0, err }
		if denominator <= 0 || numerator < 0 { return 0, errors.New("coordinate rational is negative or has a zero denominator") }
		values[i] = float64(numerator) / float64(denominator)
		if math.IsNaN(values[i]) || math.IsInf(values[i], 0) { return 0, errors.New("coordinate rational is not finite") }
	}
	degrees, minutes, seconds := values[0], values[1], values[2]
	if minutes >= 60 || seconds >= 60 { return 0, errors.New("coordinate minutes and seconds must be below 60") }
	if degrees > maximum || (degrees == maximum && (minutes != 0 || seconds != 0)) {
		return 0, errors.New("coordinate exceeds its geographic range")
	}
	decimal := degrees + minutes/60 + seconds/3600
	if decimal > maximum { return 0, errors.New("coordinate exceeds its geographic range") }
	return decimal, nil
}

func rationalPointer(value *float64) *Rational {
	if value == nil { return nil }
	return &Rational{Denominator: 1, Ratio: math.Abs(*value)}
}

func rationalTagPointer(tags map[uint16]exiflib.Tag, id uint16) *Rational {
	tag, ok := tags[id]
	if !ok { return nil }
	value, err := rationalValue(tag, 0)
	if err != nil || value < 0 { return nil }
	numerator, denominator, err := tag.Rat(0)
	if err != nil || denominator <= 0 || numerator < 0 { return nil }
	return &Rational{Numerator: uint32(numerator), Denominator: uint32(denominator), Ratio: value}
}

func rationalValue(tag exiflib.Tag, index int) (float64, error) {
	if tag.Type != exiflib.Rational && tag.Type != exiflib.SRational { return 0, exiflib.ErrType }
	value, err := tag.Float(index)
	if err != nil { return 0, err }
	if math.IsNaN(value) || math.IsInf(value, 0) { return 0, errors.New("rational is not finite") }
	return value, nil
}

func readAltitude(valueTag, refTag exiflib.Tag, report *MetadataReport, obs *GPSObservation) (*float64, *string) {
	if !valueTag.Valid() { obs.FieldStates["altitude"] = FieldAbsent; return nil, nil }
	value, err := rationalValue(valueTag, 0)
	if err != nil || value < 0 {
		obs.FieldStates["altitude"] = FieldInvalid
		appendFinding(report, "GPS_ALTITUDE_INVALID", "GPS_ALTITUDE", SeverityWarning, errOr(err, errors.New("altitude must not be negative")))
		return nil, nil
	}
	if !refTag.Valid() {
		obs.FieldStates["altitude"] = FieldPartial
		return &value, nil
	}
	refValue, err := refTag.Int(0)
	switch {
	case err != nil:
		obs.FieldStates["altitude"] = FieldPartial
		appendFinding(report, "GPS_ALTITUDE_REFERENCE_INVALID", "GPS_ALTITUDE_REF", SeverityWarning, err)
		return &value, nil
	case refValue == 0:
		obs.FieldStates["altitude"] = FieldPresent
		return &value, stringPointer("above_sea_level")
	case refValue == 1:
		value = -value
		obs.FieldStates["altitude"] = FieldPresent
		return &value, stringPointer("below_sea_level")
	default:
		obs.FieldStates["altitude"] = FieldInvalid
		appendFinding(report, "GPS_ALTITUDE_REFERENCE_INVALID", "GPS_ALTITUDE_REF", SeverityWarning, errors.New("altitude reference must be 0 or 1"))
		return nil, nil
	}
}

func readGPSTimestamp(dateTag, timeTag exiflib.Tag, report *MetadataReport, obs *GPSObservation) *time.Time {
	if !dateTag.Valid() && !timeTag.Valid() { obs.FieldStates["timestamp"] = FieldAbsent; return nil }
	if !dateTag.Valid() || !timeTag.Valid() {
		obs.FieldStates["timestamp"] = FieldPartial
		appendFinding(report, "GPS_TIMESTAMP_INCOMPLETE", "GPS_TIMESTAMP", SeverityWarning, errors.New("GPS date and time must both be present"))
		return nil
	}
	dateValue, err := dateTag.Text()
	if err != nil { return invalidGPSTimestamp(report, obs, "GPS_DATE_STAMP", err) }
	if timeTag.Type != exiflib.Rational || timeTag.Count != 3 {
		return invalidGPSTimestamp(report, obs, "GPS_TIME_STAMP", errors.New("GPS time must contain three rational values"))
	}
	var parts [3]int
	nanos := 0
	for i := range 3 {
		numerator, denominator, readErr := timeTag.Rat(i)
		if readErr != nil || denominator <= 0 || numerator < 0 {
			return invalidGPSTimestamp(report, obs, "GPS_TIME_STAMP", errOr(readErr, errors.New("invalid GPS time rational")))
		}
		value := float64(numerator) / float64(denominator)
		switch i {
		case 0:
			if value > 23 || math.Trunc(value) != value { return invalidGPSTimestamp(report, obs, "GPS_TIME_STAMP", errors.New("GPS hour is out of range")) }
			parts[i] = int(value)
		case 1:
			if value > 59 || math.Trunc(value) != value { return invalidGPSTimestamp(report, obs, "GPS_TIME_STAMP", errors.New("GPS minute is out of range")) }
			parts[i] = int(value)
		case 2:
			if value >= 60 { return invalidGPSTimestamp(report, obs, "GPS_TIME_STAMP", errors.New("GPS second is out of range")) }
			parts[i] = int(value)
			nanos = int(math.Round((value - math.Trunc(value)) * 1e9))
		}
	}
	date, ok := parseGPSDateParts(dateValue)
	if !ok { return invalidGPSTimestamp(report, obs, "GPS_DATE_STAMP", errors.New("GPS date stamp is invalid")) }
	parsed := time.Date(date.year, time.Month(date.month), date.day, parts[0], parts[1], parts[2], nanos, time.UTC)
	obs.FieldStates["timestamp"] = FieldPresent
	return &parsed
}

func invalidGPSTimestamp(report *MetadataReport, obs *GPSObservation, field string, err error) *time.Time {
	obs.FieldStates["timestamp"] = FieldInvalid
	appendFinding(report, "GPS_TIMESTAMP_INVALID", field, SeverityWarning, err)
	return nil
}

func readASCIIPointer(tag exiflib.Tag, field string, report *MetadataReport, obs *GPSObservation) *string {
	if !tag.Valid() { obs.FieldStates[field] = FieldAbsent; return nil }
	value, err := tag.Text()
	if err != nil {
		obs.FieldStates[field] = FieldInvalid
		appendFinding(report, "GPS_"+strings.ToUpper(field)+"_INVALID", field, SeverityWarning, err)
		return nil
	}
	value = strings.TrimSpace(value)
	obs.FieldStates[field] = FieldPresent
	return stringPointerIfNonEmpty(value)
}

func readRationalFloatPointer(tag exiflib.Tag, field string, report *MetadataReport, obs *GPSObservation) *float64 {
	if !tag.Valid() { obs.FieldStates[field] = FieldAbsent; return nil }
	value, err := rationalValue(tag, 0)
	if err != nil || value < 0 {
		obs.FieldStates[field] = FieldInvalid
		appendFinding(report, "GPS_"+strings.ToUpper(field)+"_INVALID", field, SeverityWarning, errOr(err, errors.New("value must not be negative")))
		return nil
	}
	obs.FieldStates[field] = FieldPresent
	return &value
}

func readMeasure(valueTag, refTag exiflib.Tag, field string, report *MetadataReport, obs *GPSObservation) *GPSMeasureObservation {
	if !valueTag.Valid() { obs.FieldStates[field] = FieldAbsent; return nil }
	value, err := rationalValue(valueTag, 0)
	if err != nil || value < 0 || ((field == "track" || field == "image_direction" || field == "destination_bearing") && value >= 360) {
		obs.FieldStates[field] = FieldInvalid
		appendFinding(report, "GPS_"+strings.ToUpper(field)+"_INVALID", field, SeverityWarning, errOr(err, errors.New("measurement is outside its valid range")))
		return nil
	}
	reference := ""
	if refTag.Valid() {
		refValue, refErr := refTag.Text()
		if refErr != nil {
			obs.FieldStates[field] = FieldPartial
			appendFinding(report, "GPS_"+strings.ToUpper(field)+"_REFERENCE_INVALID", field+"_reference", SeverityWarning, refErr)
			return &GPSMeasureObservation{Value: value}
		}
		reference = strings.ToUpper(strings.TrimSpace(refValue))
		if !validGPSReference(field, reference) {
			obs.FieldStates[field] = FieldPartial
			appendFinding(report, "GPS_"+strings.ToUpper(field)+"_REFERENCE_INVALID", field+"_reference", SeverityWarning, errors.New("measurement reference is not recognized"))
			return &GPSMeasureObservation{Value: value, Reference: reference}
		}
	}
	obs.FieldStates[field] = FieldPresent
	return &GPSMeasureObservation{Value: value, Reference: reference}
}

func validGPSReference(field, value string) bool {
	switch field {
	case "speed": return value == "K" || value == "M" || value == "N"
	case "track", "image_direction", "destination_bearing": return value == "T" || value == "M"
	case "destination_distance": return value == "K" || value == "M" || value == "N"
	default: return false
	}
}

func readDestinationCoordinate(valueTag, refTag exiflib.Tag, maximum float64, field string, report *MetadataReport, obs *GPSObservation) *float64 {
	value, state, err := readCoordinate(valueTag, refTag, maximum)
	obs.FieldStates[field] = state
	if err != nil { appendFinding(report, "GPS_"+strings.ToUpper(field)+"_INVALID", field, SeverityWarning, err) }
	return value
}

func readUndefinedTextPointer(tag exiflib.Tag, field string, report *MetadataReport, obs *GPSObservation) *string {
	if !tag.Valid() { obs.FieldStates[field] = FieldAbsent; return nil }
	value := decodeEXIFUserComment(tag.Bytes())
	if value == "" { obs.FieldStates[field] = FieldPartial; return nil }
	obs.FieldStates[field] = FieldPresent
	return &value
}

func decodeEXIFUserComment(raw []byte) string {
	if len(raw) > 8 {
		prefix, payload := string(raw[:8]), raw[8:]
		switch prefix {
		case "ASCII\x00\x00\x00", "JIS\x00\x00\x00\x00\x00":
			return strings.TrimSpace(strings.Trim(string(payload), "\x00 "))
		case "UNICODE\x00":
			return "utf16_hex:" + hex.EncodeToString(payload[:min(len(payload), maxRawTagBytes)])
		}
	}
	if utf8.Valid(raw) { return strings.TrimSpace(strings.Trim(string(raw), "\x00 ")) }
	return "binary_hex:" + hex.EncodeToString(raw[:min(len(raw), maxRawTagBytes)])
}

func readUint16Pointer(tag exiflib.Tag, field string, report *MetadataReport, obs *GPSObservation) *uint16 {
	if !tag.Valid() { obs.FieldStates[field] = FieldAbsent; return nil }
	value, err := tag.Int(0)
	if err != nil || value < 0 || value > math.MaxUint16 {
		obs.FieldStates[field] = FieldInvalid
		appendFinding(report, "GPS_"+strings.ToUpper(field)+"_INVALID", field, SeverityWarning, errOr(err, errors.New("value is outside uint16 range")))
		return nil
	}
	v := uint16(value)
	obs.FieldStates[field] = FieldPresent
	return &v
}

func byteVersionPointer(tag exiflib.Tag) *string {
	if !tag.Valid() || tag.Type != exiflib.Byte || tag.Count == 0 || tag.Count > 4 { return nil }
	values := make([]string, 0, tag.Count)
	for i := range int(tag.Count) {
		value, err := tag.Int(i)
		if err != nil { return nil }
		values = append(values, strconv.FormatInt(value, 10))
	}
	return stringPointer(strings.Join(values, "."))
}

func asciiTagPointer(tags map[uint16]exiflib.Tag, id uint16) *string {
	tag, ok := tags[id]
	if !ok { return nil }
	value, err := tag.Text()
	if err != nil { return nil }
	return stringPointer(value)
}

func stringPointerIfNonEmpty(value string) *string {
	if value == "" { return nil }
	return &value
}

func errOr(got, fallback error) error {
	if got != nil { return got }
	return fallback
}
