package metadata

const (
	SourceEXIF MetadataSource = 1 << iota
	SourceXMP
	SourceIPTC
	SourceC2PA
)

const (
	TimeOriginal TimeKind = 1 << iota
	TimeGPS
	TimeCreated
	TimeModified
)

const (
	ExtractionCompleted ExtractionState = 1 << iota
	ExtractionAbsent
	ExtractionPartial
	ExtractionMalformed
	ExtractionUnsupported
	ExtractionSkipped
	ExtractionLimitExceeded
	ExtractionFailed
)

const (
	FieldPresent FieldState = 1 << iota
	FieldAbsent
	FieldPartial
	FieldInvalid
	FieldSkipped
	FieldUnsupported
)

const (
	SeverityInfo FindingSeverity = 1 << iota
	SeverityWarning
	SeverityError
)

const (
	codeLatRationalInvalid   = "GPS_LATITUDE_RATIONAL_INVALID"
	codeLatDenominatorZero   = "GPS_LATITUDE_DENOMINATOR_ZERO"
	codeLatRationalNonFinite = "GPS_LATITUDE_RATIONAL_NON_FINITE"
	codeLatCoordinateInvalid = "GPS_LATITUDE_COORDINATE_INVALID"
	codeLatRefMissing        = "GPS_LATITUDE_REFERENCE_MISSING"
	codeLatRefInvalid        = "GPS_LATITUDE_REFERENCE_INVALID"
	codeLatValueMissing      = "GPS_LATITUDE_VALUE_MISSING"

	codeLonRationalInvalid   = "GPS_LONGITUDE_RATIONAL_INVALID"
	codeLonDenominatorZero   = "GPS_LONGITUDE_DENOMINATOR_ZERO"
	codeLonRationalNonFinite = "GPS_LONGITUDE_RATIONAL_NON_FINITE"
	codeLonCoordinateInvalid = "GPS_LONGITUDE_COORDINATE_INVALID"
	codeLonRefMissing        = "GPS_LONGITUDE_REFERENCE_MISSING"
	codeLonRefInvalid        = "GPS_LONGITUDE_REFERENCE_INVALID"
	codeLonValueMissing      = "GPS_LONGITUDE_VALUE_MISSING"

	codePosErrDenominatorZero = "GPS_POSITIONING_ERROR_DENOMINATOR_ZERO"
	codePosErrNonFinite       = "GPS_POSITIONING_ERROR_NON_FINITE"
	codePosErrInvalid         = "GPS_POSITIONING_ERROR_INVALID"

	codeMapDatumInvalid = "GPS_MAP_DATUM_INVALID"
	codeMapDatumEmpty   = "GPS_MAP_DATUM_IS_EMPTY"
)

const (
	codeEXIFTagValueTypeUnsupported = "EXIF_TAG_VALUE_TYPE_UNSUPPORTED"

	codeTimeOriginalValueEmpty    = "TIME_ORIGINAL_VALUE_EMPTY"
	codeTimeOriginalValueInvalid  = "TIME_ORIGINAL_VALUE_INVALID"
	codeTimeOriginalOffsetEmpty   = "TIME_ORIGINAL_OFFSET_EMPTY"
	codeTimeOriginalOffsetInvalid = "TIME_ORIGINAL_OFFSET_INVALID"
	codeTimeOriginalDateMissing   = "TIME_ORIGINAL_DATE_MISSING"

	codeTimeDigitizedValueEmpty    = "TIME_DIGITIZED_VALUE_EMPTY"
	codeTimeDigitizedValueInvalid  = "TIME_DIGITIZED_VALUE_INVALID"
	codeTimeDigitizedOffsetEmpty   = "TIME_DIGITIZED_OFFSET_EMPTY"
	codeTimeDigitizedOffsetInvalid = "TIME_DIGITIZED_OFFSET_INVALID"
	codeTimeDigitizedDateMissing   = "TIME_DIGITIZED_DATE_MISSING"

	codeTimeModifiedValueEmpty    = "TIME_MODIFIED_VALUE_EMPTY"
	codeTimeModifiedValueInvalid  = "TIME_MODIFIED_VALUE_INVALID"
	codeTimeModifiedOffsetEmpty   = "TIME_MODIFIED_OFFSET_EMPTY"
	codeTimeModifiedOffsetInvalid = "TIME_MODIFIED_OFFSET_INVALID"
	codeTimeModifiedDateMissing   = "TIME_MODIFIED_DATE_MISSING"

	codeGPSTimestampDateEmpty   = "GPS_TIMESTAMP_DATE_EMPTY"
	codeGPSTimestampDateInvalid = "GPS_TIMESTAMP_DATE_INVALID"
	codeGPSTimestampDateMissing = "GPS_TIMESTAMP_DATE_MISSING"
	codeGPSTimestampTimeEmpty   = "GPS_TIMESTAMP_TIME_EMPTY"
	codeGPSTimestampTimeInvalid = "GPS_TIMESTAMP_TIME_INVALID"
	codeGPSTimestampTimeMissing = "GPS_TIMESTAMP_TIME_MISSING"
)
