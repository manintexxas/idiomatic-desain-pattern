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

	latitude, latFindings := normalizeCoordinate(
		e.Latitude,
		e.LatitudeRef,
		coordinateRules{
			Field:                 "GPS_LATITUDE",
			RationalInvalidCode:   codeLatRationalInvalid,
			DenominatorZeroCode:   codeLatDenominatorZero,
			RationalNonFiniteCode: codeLatRationalNonFinite,
			ValueMissingCode:      codeLatValueMissing,
			ReferenceMissingCode:  codeLatRefMissing,
			ReferenceInvalidCode:  codeLatRefInvalid,
			CoordinateInvalidCode: codeLatCoordinateInvalid,
			PositiveReference:     "N",
			NegativeReference:     "S",
		},
	)

	longitude, lonFindings := normalizeCoordinate(
		e.Longitude,
		e.LongitudeRef,
		coordinateRules{
			Field:                 "GPS_LONGITUDE",
			RationalInvalidCode:   codeLonRationalInvalid,
			DenominatorZeroCode:   codeLonDenominatorZero,
			RationalNonFiniteCode: codeLonRationalNonFinite,
			ValueMissingCode:      codeLonValueMissing,
			ReferenceMissingCode:  codeLonRefMissing,
			ReferenceInvalidCode:  codeLonRefInvalid,
			CoordinateInvalidCode: codeLonCoordinateInvalid,
			PositiveReference:     "E",
			NegativeReference:     "W",
		},
	)

	findings = append(findings, latFindings...)
	findings = append(findings, lonFindings...)

	observation.Latitude = latitude
	observation.Longitude = longitude

	switch {
	case len(latFindings) > 0 || len(lonFindings) > 0:

		observation.State = FieldInvalid

	case latitude != nil && longitude != nil:

		observation.State = FieldPresent

	case latitude != nil || longitude != nil:

		observation.State = FieldPartial

	default:

		observation.State = FieldAbsent

	}
	val, errPos := validatePosError(e.PositioningError)

	if errPos != nil {
		findings = append(findings, *errPos)
	}

	observation.PositioningError = val

	errMap := validateMapDatum(e.MapDatum)

	if errMap != nil {
		findings = append(findings, *errMap)

	} else {
		observation.MapDatum = e.MapDatum
	}

	return observation, findings
}

func nomalizeTime(e EXIFExtendedTimeRaw) ([]TimeObservation, []MetadataFinding) {
	obs := make([]TimeObservation, 0, 4)
	var findings []MetadataFinding

	obs = append(obs,
		buildOffsetTimeObservation(offsetTimeObsSpec{
			kind:      TimeOriginal,
			rawDT:     e.DateTimeOriginal,
			rawOffset: e.OffsetTimeOriginal,
			validate:  validateOriginalTime,
		}, &findings),

		buildOffsetTimeObservation(offsetTimeObsSpec{
			kind:      TimeCreated,
			rawDT:     e.CreateDate,
			rawOffset: e.OffsetTimeDigitized,
			validate:  validateDigitizedTime,
		}, &findings),

		buildOffsetTimeObservation(offsetTimeObsSpec{
			kind:      TimeModified,
			rawDT:     e.ModifyDate,
			rawOffset: e.OffsetTime,
			validate:  validateModifiedTime,
		}, &findings),
		
		buildGPSTimeObservation(gpsTimeObsSpec{
			dateStamp: e.GPSDateStamp,
			timeStamp: e.GPSTimeStamp,
		}, &findings),
	)

	return obs, findings
}