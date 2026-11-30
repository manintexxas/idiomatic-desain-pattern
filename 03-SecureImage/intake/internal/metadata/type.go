package metadata

import "time"

type (
	MetadataSource  uint8
	ExtractionState uint8
	FieldState      uint8
	TimeKind        uint8
	FindingSeverity uint8
)

const (
	SourceEXIF MetadataSource  = 1 << iota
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
	ExtractionCompleted     ExtractionState = 1 << iota
	ExtractionAbsent
	ExtractionPartial
	ExtractionMalformed
	ExtractionUnsupported
	ExtractionSkipped
	ExtractionLimitExceeded
	ExtractionFailed
)

const (
	FieldPresent     FieldState = 1 << iota
	FieldAbsent
	FieldPartial
	FieldInvalid
	FieldSkipped
	FieldUnsupported
)

const (
    SeverityInfo    FindingSeverity = 1 << iota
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
)

type SourceResult struct {
	Source MetadataSource
	State  ExtractionState
}

type MetadataReport struct {
	SchemaVersion uint16

	Input    InputInfo
	Sources  []SourceResult
	Metadata ExtractedMetadata

	RawTags  []RawTag
	Findings []MetadataFinding
}

type ExtractedMetadata struct {
	GPS         []GPSObservation
	CaptureTime []TimeObservation
	Orientation []OrientationObservation
	Devices     []DeviceObservation
	Software    []StringObservation
}

type GPSObservation struct {
	Source MetadataSource
	State  FieldState

	Latitude  *float64
	Longitude *float64

	PositioningErrorMeters *float64
	MapDatum               *string
}

type TimeObservation struct {
	Source MetadataSource
	Kind   TimeKind
	State  FieldState

	Raw       string
	Parsed    *time.Time
	HasOffset bool
}

type RawTag struct {
	Source MetadataSource

	Group string
	ID    string
	Name  string
	Type  string

	Value     string
	Truncated bool
}

type InputInfo struct {
    DetectedFormat string
    SizeBytes      int64
    SHA256         string
}

type OrientationObservation struct {
    Source MetadataSource
    State  FieldState
    Value  *uint16
}

type DeviceObservation struct {
    Source MetadataSource
    State  FieldState

    Make  *string
    Model *string
}

type StringObservation struct {
    Source MetadataSource
    State  FieldState

    Name  string
    Value *string
}

type MetadataFinding struct {
    Code     string
    Severity FindingSeverity
    Field    string
    Sources  []MetadataSource
    Message  error
}

type Options struct {
    ExtractGPS    bool
    IncludeRawTags bool
}

type Rational struct {
    Numerator   uint32
    Denominator uint32
	Ratio		float64
}

type EXIFGPSRaw struct {
    Latitude    		*Rational
    LatitudeRef 		*string

    Longitude    		*Rational
    LongitudeRef 		*string

    PositioningError 	*Rational
    MapDatum          	*string
}


type DMS struct {
	Value		float64
	Reference	string
}

type coordinateRules struct {
    Field string

    RationalInvalidCode  string
    DenominatorZeroCode  string
    RationalNonFiniteCode string

    ValueMissingCode     string
    ReferenceMissingCode string
    ReferenceInvalidCode string
    CoordinateInvalidCode string
}