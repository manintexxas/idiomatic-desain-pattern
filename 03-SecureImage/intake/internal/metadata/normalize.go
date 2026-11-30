package metadata

func normalizeGPS(e EXIFGPSRaw) (GPSObservation, []MetadataFinding) {
    observation := GPSObservation{
        Source: SourceEXIF,
        State:  FieldAbsent,
    }

    var findings []MetadataFinding

    if e.IsAbsent() {
        return observation, findings
    }

    latitude, latFinding := normalizeCoordinate(
        e.Latitude,
        e.LatitudeRef,
        coordinateRules{
            Field:                  "GPS_LATITUDE",
            RationalInvalidCode:    codeLatRationalInvalid,
            DenominatorZeroCode:    codeLatDenominatorZero,
            RationalNonFiniteCode:  codeLatRationalNonFinite,
            ValueMissingCode:       "GPS_LATITUDE_VALUE_MISSING",
            ReferenceMissingCode:   codeLatRefMissing,
            ReferenceInvalidCode:   codeLatRefInvalid,
            CoordinateInvalidCode:  codeLatCoordinateInvalid,
        },
    )

    longitude, lonFinding := normalizeCoordinate(
        e.Longitude,
        e.LongitudeRef,
        coordinateRules{
            Field:                  "GPS_LONGITUDE",
            RationalInvalidCode:    codeLonRationalInvalid,
            DenominatorZeroCode:    codeLonDenominatorZero,
            RationalNonFiniteCode:  codeLonRationalNonFinite,
            ValueMissingCode:       "GPS_LONGITUDE_VALUE_MISSING",
            ReferenceMissingCode:   codeLonRefMissing,
            ReferenceInvalidCode:   codeLonRefInvalid,
            CoordinateInvalidCode:  codeLonCoordinateInvalid,
        },
    )

    if latFinding != nil {
        findings = append(findings, *latFinding)
    }

    if lonFinding != nil {
        findings = append(findings, *lonFinding)
    }

    observation.Latitude = latitude
    observation.Longitude = longitude

    switch {
    case latFinding != nil || lonFinding != nil:
        observation.State = FieldInvalid

    case latitude != nil && longitude != nil:
        observation.State = FieldPresent

    case latitude != nil || longitude != nil:
        observation.State = FieldPartial

    default:
        observation.State = FieldAbsent
    }

    return observation, findings
}