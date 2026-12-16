package metadata

import (
	in "github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage/intake"
	"errors"
	"math"
	"strings"
)

func EXIFWarningFinding(code, field string, err error) *MetadataFinding {
	return &MetadataFinding{
		Code:     code,
		Severity: SeverityWarning,
		Field:    field,
		Sources:  []MetadataSource{SourceEXIF},
		Message:  err.Error(),
	}
}

func isBlankDateTimeOriginal(s string) bool {
    return s == "    :  :     :  :  " ||
        s == ":  :     :  :"
}

func validateRational(r Rational) (float64, error) {
    if r.Denominator == 0 {
        return 0, in.ErrDenominatorZero
    }

    if math.IsNaN(r.Ratio) || math.IsInf(r.Ratio, 0) {
        return 0, in.ErrInvalidRational
    }

    return r.Ratio, nil
}

func coordinateInput(d DMS) (float64, error) {
    var max float64
    var coordinateErr error

    switch d.Reference{
    case "N", "S":
        max = 90
        coordinateErr = in.ErrInvalidLatCoordinate

    case "E", "W":
        max = 180
        coordinateErr = in.ErrInvalidLongCoordinate

    default:
        return 0, in.ErrReferenceInvalid
    }

    if math.IsNaN(d.Value) || math.IsInf(d.Value, 0) || d.Value < 0 || d.Value > max {
        return 0, coordinateErr
    }

    switch d.Reference{
    case "S", "W":
        return -d.Value, nil

    default:
        return d.Value, nil
    }
}

func (e EXIFGPSRaw) IsAbsent() bool {
    return e.Latitude == nil &&
        	e.LatitudeRef == nil &&
        	e.Longitude == nil &&
        	e.LongitudeRef == nil &&
        	e.PositioningError == nil &&
        	e.MapDatum == nil
}

func normalizeCoordinate (rational *Rational, reference *string, rules coordinateRules) (*float64, []MetadataFinding) {
    var findings []MetadataFinding

    if rational == nil && reference == nil {
        return nil, findings
    }

    var value float64
    valueValid := false

    if rational == nil { 
        findings = append(findings, *EXIFWarningFinding(rules.ValueMissingCode, rules.Field, in.ErrCoordinateMissing),
        )

    } else {
        normalized, err := validateRational(*rational)

        if err != nil {
            code := rules.RationalInvalidCode

            switch {
                case errors.Is(err, in.ErrDenominatorZero):
                    code = rules.DenominatorZeroCode

                case errors.Is(err, in.ErrInvalidRational):
                    code = rules.RationalNonFiniteCode
            }

            findings = append(findings, *EXIFWarningFinding(code, rules.Field, err))

        } else {
            value = normalized
            valueValid = true
        }
    }

    var ref string
    referenceValid := false

    if reference == nil {
        findings = append(findings, *EXIFWarningFinding(rules.ReferenceMissingCode, rules.Field, in.ErrReferenceInvalid))

    } else {
        ref = *reference

        switch ref {
            case rules.PositiveReference, rules.NegativeReference:
                referenceValid = true

            default:
                findings = append(findings, *EXIFWarningFinding(rules.ReferenceInvalidCode, rules.Field, in.ErrReferenceInvalid))
        }
    }

    if !valueValid || !referenceValid {
        return nil, findings
    }

    normalized, err := coordinateInput(DMS{
        Value:     value,
        Reference: ref,
    })

    if err != nil {
        code := rules.CoordinateInvalidCode

        if errors.Is(err, in.ErrReferenceInvalid) {
            code = rules.ReferenceInvalidCode
        }

        findings = append(
            findings,
            *EXIFWarningFinding(code, rules.Field, err),
        )

        return nil, findings
    }

    return &normalized, findings
}

func validatePosError(rational *Rational) (*Rational, *MetadataFinding) {
    field := "GPS_ERROR_POSISITION_METER"

    if rational == nil {
        return nil, nil
    }

    val, err := validateRational(*rational)

    if err != nil {
        code := codePosErrInvalid

        switch {
        case errors.Is(err, in.ErrDenominatorZero):
            code = codePosErrDenominatorZero

        case errors.Is(err, in.ErrInvalidRational):
            code = codePosErrNonFinite
        }

        return nil, EXIFWarningFinding(code, field, err)
    }
    
    return &Rational{
        Numerator:      rational.Numerator,
        Denominator:    rational.Denominator,
        Ratio:          val,
    }, nil

}

func validateMapDatum(mapDatum *string) *MetadataFinding {
    field := "GPS_MAP_DATUM"

    if mapDatum == nil {
        return nil
    }

    trim := strings.TrimSpace(*mapDatum)
    if trim == "" {
        return EXIFWarningFinding(codeMapDatumEmpty, field, in.ErrMapDatumEmpty)
    }

    return nil
}

func buildOffsetTimeObservation(spec offsetTimeObsSpec, findings *[]MetadataFinding) TimeObservation {
	obs := TimeObservation{
		Source:       SourceEXIF,
		Kind:         spec.kind,
		State:        FieldAbsent,
		Parsed:       nil,
		HasOffset:    false,
		NegativeSign: false,
	}

	parsed, hasOffset, negSign, itemFindings := spec.validate(spec.rawDT, spec.rawOffset)
	if len(itemFindings) > 0 {
		*findings = append(*findings, itemFindings...)
	}

	if parsed != nil {
		obs.Parsed = parsed
		obs.HasOffset = hasOffset
		obs.NegativeSign = hasOffset && negSign
		if len(itemFindings) > 0 {
			obs.State = FieldPartial
		} else {
			obs.State = FieldPresent
		}
		return obs
	}

	if len(itemFindings) == 0 {
		return obs
	}

	if spec.rawDT != nil && (*spec.rawDT == "" || !isBlankDateTimeOriginal(*spec.rawDT)) {
		obs.State = FieldInvalid
	} else {
		obs.State = FieldPartial
	}
	return obs
}

func isInvalidOrEmptyGPSComponent[T any](raw *string, parse func(string) (T, bool)) bool {
	if raw == nil {
		return false
	}
	if *raw == "" {
		return true
	}
	_, ok := parse(*raw)
	return !ok
}

func buildGPSTimeObservation( spec gpsTimeObsSpec, findings *[]MetadataFinding) TimeObservation {
	obs := TimeObservation{
		Source:       SourceEXIF,
		Kind:         TimeGPS,
		State:        FieldAbsent,
		Parsed:       nil,
		HasOffset:    false,
		NegativeSign: false,
	}

	parsed, itemFindings := validateGPSTime(spec.dateStamp, spec.timeStamp)
	if len(itemFindings) > 0 {
		*findings = append(*findings, itemFindings...)
	}

	if parsed != nil {
		obs.Parsed = parsed
		obs.HasOffset = true
		obs.NegativeSign = false
		obs.State = FieldPresent
		return obs
	}

	if len(itemFindings) == 0 {
		return obs
	}

	hasInvalidOrEmpty := isInvalidOrEmptyGPSComponent(spec.dateStamp, parseGPSDateParts) ||
		isInvalidOrEmptyGPSComponent(spec.timeStamp, parseGPSTimeParts)

	if hasInvalidOrEmpty {
		obs.State = FieldInvalid
	} else {
		obs.State = FieldPartial
	}
	return obs
}