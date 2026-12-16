package metadata

import (
	in "github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage/intake"
	"strconv"
	"strings"
	"time"
)

func parseOffsetSignAndDuration(s string) (sign string, offset time.Duration, ok bool) {
	if len(s) != 6 {
		return "", 0, false
	}
	if s[0] != '+' && s[0] != '-' {
		return "", 0, false
	}
	if s[3] != ':' {
		return "", 0, false
	}
	for _, idx := range []int{1, 2, 4, 5} {
		if s[idx] < '0' || s[idx] > '9' {
			return "", 0, false
		}
	}

	hour, err := strconv.Atoi(s[1:3])
	if err != nil || hour < 0 || hour > 23 {
		return "", 0, false
	}
	minute, err := strconv.Atoi(s[4:6])
	if err != nil || minute < 0 || minute > 59 {
		return "", 0, false
	}

	sign = string(s[0])
	mag := time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute
	if sign == "-" {
		return "-", -mag, true
	}

	return "+", mag, true
}

func parseEXIFDateTime(raw string, offset *time.Duration) (time.Time, bool) {
	if len(raw) != 19 {
		return time.Time{}, false
	}

	if raw[4] != ':' || raw[7] != ':' || raw[10] != ' ' || raw[13] != ':' || raw[16] != ':' {
		return time.Time{}, false
	}

	digitIndices := [14]int{0, 1, 2, 3, 5, 6, 8, 9, 11, 12, 14, 15, 17, 18}
	for _, idx := range digitIndices {
		if raw[idx] < '0' || raw[idx] > '9' {
			return time.Time{}, false
		}
	}

	year, err := strconv.Atoi(raw[0:4])
	if err != nil || year < 1 {
		return time.Time{}, false
	}
	month, err := strconv.Atoi(raw[5:7])
	if err != nil || month < 1 || month > 12 {
		return time.Time{}, false
	}
	day, err := strconv.Atoi(raw[8:10])
	if err != nil || day < 1 || day > 31 {
		return time.Time{}, false
	}
	hour, err := strconv.Atoi(raw[11:13])
	if err != nil || hour < 0 || hour > 23 {
		return time.Time{}, false
	}
	minute, err := strconv.Atoi(raw[14:16])
	if err != nil || minute < 0 || minute > 59 {
		return time.Time{}, false
	}
	second, err := strconv.Atoi(raw[17:19])
	if err != nil || second < 0 || second > 59 {
		return time.Time{}, false
	}

	utcCheck := time.Date(year, time.Month(month), day, hour, minute, second, 0, time.UTC)
	if utcCheck.Year() != year ||
		utcCheck.Month() != time.Month(month) ||
		utcCheck.Day() != day ||
		utcCheck.Hour() != hour ||
		utcCheck.Minute() != minute ||
		utcCheck.Second() != second {
		return time.Time{}, false
	}

	loc := time.UTC
	if offset != nil {
		loc = time.FixedZone("", int(offset.Seconds()))
	}

	return time.Date(year, time.Month(month), day, hour, minute, second, 0, loc), true
}

func parseGPSDateParts(s string) (gpsDateParts, bool) {
	if len(s) != 10 || s[4] != ':' || s[7] != ':' {
		return gpsDateParts{}, false
	}
	for _, idx := range [8]int{0, 1, 2, 3, 5, 6, 8, 9} {
		if s[idx] < '0' || s[idx] > '9' {
			return gpsDateParts{}, false
		}
	}
	year, err := strconv.Atoi(s[0:4])
	if err != nil || year < 1 {
		return gpsDateParts{}, false
	}
	month, err := strconv.Atoi(s[5:7])
	if err != nil || month < 1 || month > 12 {
		return gpsDateParts{}, false
	}
	day, err := strconv.Atoi(s[8:10])
	if err != nil || day < 1 || day > 31 {
		return gpsDateParts{}, false
	}
	check := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if check.Year() != year || check.Month() != time.Month(month) || check.Day() != day {
		return gpsDateParts{}, false
	}
	return gpsDateParts{year: year, month: month, day: day}, true
}

func parseGPSTimeParts(s string) (gpsTimeParts, bool) {
	if len(s) < 8 || s[2] != ':' || s[5] != ':' {
		return gpsTimeParts{}, false
	}
	for _, idx := range [6]int{0, 1, 3, 4, 6, 7} {
		if s[idx] < '0' || s[idx] > '9' {
			return gpsTimeParts{}, false
		}
	}
	hour, err := strconv.Atoi(s[0:2])
	if err != nil || hour < 0 || hour > 23 {
		return gpsTimeParts{}, false
	}
	minute, err := strconv.Atoi(s[3:5])
	if err != nil || minute < 0 || minute > 59 {
		return gpsTimeParts{}, false
	}
	sec, err := strconv.Atoi(s[6:8])
	if err != nil || sec < 0 || sec > 59 {
		return gpsTimeParts{}, false
	}
	if len(s) == 8 {
		return gpsTimeParts{hour: hour, minute: minute, sec: sec, nsec: 0}, true
	}
	if s[8] != '.' || len(s) == 9 {
		return gpsTimeParts{}, false
	}
	frac := s[9:]
	for i := 0; i < len(frac); i++ {
		if frac[i] < '0' || frac[i] > '9' {
			return gpsTimeParts{}, false
		}
	}
	if len(frac) > 9 {
		frac = frac[:9]
	}
	padded := frac + strings.Repeat("0", 9-len(frac))
	nsec, err := strconv.Atoi(padded)
	if err != nil {
		return gpsTimeParts{}, false
	}
	return gpsTimeParts{hour: hour, minute: minute, sec: sec, nsec: nsec}, true
}

func validateEXIFDateTimeWithOffset(spec exifDateTimeSpec) (*time.Time, bool, bool, []MetadataFinding) {
	var findings []MetadataFinding
	var validOffset *time.Duration
	var negativeSign bool

	if spec.rawOffset != nil {
		if *spec.rawOffset == "" {
			findings = append(findings, *EXIFWarningFinding(spec.emptyOffCode, spec.offsetField, spec.emptyOffErr))

		} else if sign, dur, ok := parseOffsetSignAndDuration(*spec.rawOffset); ok {
			d := dur
			validOffset = &d
			negativeSign = sign == "-"

		} else {
			findings = append(findings, *EXIFWarningFinding(spec.invalidOffCode, spec.offsetField, spec.invalidOffErr))
		}
	}

	if spec.rawDT == nil {
		if spec.rawOffset != nil {
			findings = append(findings, *EXIFWarningFinding(spec.missingDTCode, spec.dtField, spec.missingDTErr))
		}

		return nil, false, false, findings
	}

	if *spec.rawDT == "" {
		findings = append(findings, *EXIFWarningFinding(spec.emptyDTCode, spec.dtField, spec.emptyDTErr))
		return nil, false, false, findings
	}

	if isBlankDateTimeOriginal(*spec.rawDT) {
		if spec.rawOffset != nil {
			findings = append(findings, *EXIFWarningFinding(spec.missingDTCode, spec.dtField, spec.missingDTErr))
		}

		return nil, false, false, findings
	}

	parsed, ok := parseEXIFDateTime(*spec.rawDT, validOffset)
	if !ok {
		findings = append(findings, *EXIFWarningFinding(spec.invalidDTCode, spec.dtField, spec.invalidDTErr))
		return nil, false, false, findings
	}

	hasOffset := validOffset != nil
	return &parsed, hasOffset, hasOffset && negativeSign, findings
}

func validateOriginalTime(dateTimeOriginal *string, offsetTimeOriginal *string) (*time.Time, bool, bool, []MetadataFinding) {
	return validateEXIFDateTimeWithOffset(exifDateTimeSpec{
		rawDT:          dateTimeOriginal,
		rawOffset:      offsetTimeOriginal,
		dtField:        "DATETIME_ORIGINAL",
		offsetField:    "OFFSET_TIME_ORIGINAL",
		emptyDTCode:    codeTimeOriginalValueEmpty,
		invalidDTCode:  codeTimeOriginalValueInvalid,
		missingDTCode:  codeTimeOriginalDateMissing,
		emptyOffCode:   codeTimeOriginalOffsetEmpty,
		invalidOffCode: codeTimeOriginalOffsetInvalid,
		emptyDTErr:     in.ErrTimeOriginalValueEmpty,
		invalidDTErr:   in.ErrTimeOriginalValueInvalid,
		missingDTErr:   in.ErrTimeOriginalDateMissing,
		emptyOffErr:    in.ErrTimeOriginalOffsetEmpty,
		invalidOffErr:  in.ErrTimeOriginalOffsetInvalid,
	})
}

func validateDigitizedTime(createDate *string, offsetTimeDigitized *string) (*time.Time, bool, bool, []MetadataFinding) {
	return validateEXIFDateTimeWithOffset(exifDateTimeSpec{
		rawDT:          createDate,
		rawOffset:      offsetTimeDigitized,
		dtField:        "DATETIME_DIGITIZED",
		offsetField:    "OFFSET_TIME_DIGITIZED",
		emptyDTCode:    codeTimeDigitizedValueEmpty,
		invalidDTCode:  codeTimeDigitizedValueInvalid,
		missingDTCode:  codeTimeDigitizedDateMissing,
		emptyOffCode:   codeTimeDigitizedOffsetEmpty,
		invalidOffCode: codeTimeDigitizedOffsetInvalid,
		emptyDTErr:     in.ErrTimeDigitizedValueEmpty,
		invalidDTErr:   in.ErrTimeDigitizedValueInvalid,
		missingDTErr:   in.ErrTimeDigitizedDateMissing,
		emptyOffErr:    in.ErrTimeDigitizedOffsetEmpty,
		invalidOffErr:  in.ErrTimeDigitizedOffsetInvalid,
	})
}

func validateModifiedTime(modifyDate *string, offsetTime *string) (*time.Time, bool, bool, []MetadataFinding) {
	return validateEXIFDateTimeWithOffset(exifDateTimeSpec{
		rawDT:          modifyDate,
		rawOffset:      offsetTime,
		dtField:        "DATETIME_MODIFIED",
		offsetField:    "OFFSET_TIME",
		emptyDTCode:    codeTimeModifiedValueEmpty,
		invalidDTCode:  codeTimeModifiedValueInvalid,
		missingDTCode:  codeTimeModifiedDateMissing,
		emptyOffCode:   codeTimeModifiedOffsetEmpty,
		invalidOffCode: codeTimeModifiedOffsetInvalid,
		emptyDTErr:     in.ErrTimeModifiedValueEmpty,
		invalidDTErr:   in.ErrTimeModifiedValueInvalid,
		missingDTErr:   in.ErrTimeModifiedDateMissing,
		emptyOffErr:    in.ErrTimeModifiedOffsetEmpty,
		invalidOffErr:  in.ErrTimeModifiedOffsetInvalid,
	})
}

func validateGPSRawField[T any](spec gpsRawFieldSpec[T], findings *[]MetadataFinding) (T, bool) {
	var zero T
	if spec.raw == nil {
		return zero, false
	}
	if *spec.raw == "" {
		*findings = append(*findings, *EXIFWarningFinding(spec.emptyCode, spec.field, spec.emptyErr))
		return zero, false
	}
	val, ok := spec.parse(*spec.raw)
	if !ok {
		*findings = append(*findings, *EXIFWarningFinding(spec.invalidCode, spec.field, spec.invalidErr))
		return zero, false
	}
	return val, true
}

func validateGPSTime(dateStamp *string, timeStamp *string) (*time.Time, []MetadataFinding) {
	var findings []MetadataFinding

	d, dateOK := validateGPSRawField(gpsRawFieldSpec[gpsDateParts]{
					raw:         dateStamp,
					field:       "GPS_DATE_STAMP",
					emptyCode:   codeGPSTimestampDateEmpty,
					emptyErr:    in.ErrGPSTimestampDateEmpty,
					invalidCode: codeGPSTimestampDateInvalid,
					invalidErr:  in.ErrGPSTimestampDateInvalid,
					parse:       parseGPSDateParts,
				}, &findings)

	t, timeOK := validateGPSRawField(gpsRawFieldSpec[gpsTimeParts]{
					raw:         timeStamp,
					field:       "GPS_TIME_STAMP",
					emptyCode:   codeGPSTimestampTimeEmpty,
					emptyErr:    in.ErrGPSTimestampTimeEmpty,
					invalidCode: codeGPSTimestampTimeInvalid,
					invalidErr:  in.ErrGPSTimestampTimeInvalid,
					parse:       parseGPSTimeParts,
				}, &findings)

	if dateStamp == nil && timeStamp != nil {
		findings = append(findings, *EXIFWarningFinding(codeGPSTimestampDateMissing, "GPS_DATE_STAMP", in.ErrGPSTimestampDateMissing))
	}
	if timeStamp == nil && dateStamp != nil {
		findings = append(findings, *EXIFWarningFinding(codeGPSTimestampTimeMissing, "GPS_TIME_STAMP", in.ErrGPSTimestampTimeMissing))
	}

	if !dateOK || !timeOK {
		return nil, findings
	}

	parsed := time.Date(d.year, time.Month(d.month), d.day, t.hour, t.minute, t.sec, t.nsec, time.UTC)
	return &parsed, findings
}