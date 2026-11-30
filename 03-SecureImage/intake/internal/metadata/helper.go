package metadata

import (
	in "03-SecureImage/intake"
	"math"
    "errors"
)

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

    switch d.Reference {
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

    switch d.Reference {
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

func normalizeCoordinate( rational *Rational, reference *string, rules coordinateRules) (*float64, *MetadataFinding) {

    newFinding := func(code string, err error) *MetadataFinding {
        return &MetadataFinding{
            Code:     code,
            Severity: SeverityWarning,
            Field:    rules.Field,
            Sources:  []MetadataSource{SourceEXIF},
            Message:  err,
        }
    }

    if rational == nil && reference == nil {
        return nil, nil
    }

    if rational == nil {
        return nil, newFinding(
            rules.ValueMissingCode,
            errors.New("coordinate value is missing"),
        )
    }

    value, err := validateRational(*rational)
    if err != nil {
        code := rules.RationalInvalidCode

        switch {
        case errors.Is(err, in.ErrDenominatorZero):
            code = rules.DenominatorZeroCode

        case errors.Is(err, in.ErrInvalidRational):
            code = rules.RationalNonFiniteCode
        }

        return nil, newFinding(code, err)
    }

    if reference == nil {
        return nil, newFinding(
            rules.ReferenceMissingCode,
            errors.New("coordinate reference is missing"),
        )
    }

    normalized, err := coordinateInput(DMS{
        Value:     value,
        Reference: *reference,
    })

    if err != nil {
        code := rules.CoordinateInvalidCode

        if errors.Is(err, in.ErrReferenceInvalid) {
            code = rules.ReferenceInvalidCode
        }

        return nil, newFinding(code, err)
    }

    return &normalized, nil
}
