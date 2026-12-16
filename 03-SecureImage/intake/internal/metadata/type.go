package metadata

import (
	"encoding/json"
	"time"
)

type (
	MetadataSource uint8
	ExtractionState uint8
	FieldState uint8
	TimeKind uint8
	FindingSeverity uint8
)

type SourceResult struct {
	Source MetadataSource  `json:"source"`
	State  ExtractionState `json:"state"`
}

type MetadataReport struct {
	SchemaVersion uint16            `json:"schema_version"`
	Input         InputInfo         `json:"input"`
	Sources       []SourceResult    `json:"sources"`
	Metadata      ExtractedMetadata `json:"metadata"`
	RawTags       []RawTag          `json:"raw_tags,omitempty"`
	Findings      []MetadataFinding `json:"findings,omitempty"`
}

type ExtractedMetadata struct {
	GPS         []GPSObservation         `json:"gps,omitempty"`
	CaptureTime []TimeObservation        `json:"capture_time,omitempty"`
	Orientation []OrientationObservation `json:"orientation,omitempty"`
	Devices     []DeviceObservation      `json:"devices,omitempty"`
	Software    []StringObservation      `json:"software,omitempty"`
}

type GPSObservation struct {
	Source MetadataSource `json:"source"`
	State  FieldState     `json:"state"`

	PositionState FieldState `json:"position_state"`
	Latitude      *float64   `json:"latitude,omitempty"`
	Longitude     *float64   `json:"longitude,omitempty"`

	AltitudeMeters       *float64               `json:"altitude_meters,omitempty"`
	AltitudeReference    *string                `json:"altitude_reference,omitempty"`
	Timestamp            *time.Time             `json:"timestamp,omitempty"`
	Status               *string                `json:"status,omitempty"`
	MeasureMode          *string                `json:"measure_mode,omitempty"`
	Satellites           *string                `json:"satellites,omitempty"`
	DOP                  *float64               `json:"dop,omitempty"`
	Speed                *GPSMeasureObservation `json:"speed,omitempty"`
	Track                *GPSMeasureObservation `json:"track,omitempty"`
	ImageDirection       *GPSMeasureObservation `json:"image_direction,omitempty"`
	MapDatum             *string                `json:"map_datum,omitempty"`
	DestinationLatitude  *float64               `json:"destination_latitude,omitempty"`
	DestinationLongitude *float64               `json:"destination_longitude,omitempty"`
	DestinationBearing   *GPSMeasureObservation `json:"destination_bearing,omitempty"`
	DestinationDistance  *GPSMeasureObservation `json:"destination_distance,omitempty"`
	ProcessingMethod     *string                `json:"processing_method,omitempty"`
	AreaInformation      *string                `json:"area_information,omitempty"`
	Differential         *uint16                `json:"differential,omitempty"`
	PositioningError     *Rational              `json:"positioning_error,omitempty"`
	GPSVersion           *string                `json:"gps_version,omitempty"`
	FieldStates          map[string]FieldState `json:"field_states,omitempty"`
}

type GPSMeasureObservation struct {
	Value     float64 `json:"value"`
	Reference string  `json:"reference,omitempty"`
}

type TimeObservation struct {
	Source       MetadataSource `json:"source"`
	Kind         TimeKind       `json:"kind"`
	State        FieldState     `json:"state"`
	Parsed       *time.Time     `json:"parsed,omitempty"`
	HasOffset    bool           `json:"has_offset"`
	NegativeSign bool           `json:"negative_offset_sign,omitempty"`
}

type InputInfo struct {
	FileName       string `json:"file_name"`
	DetectedFormat string `json:"detected_format"`
	SizeBytes      int64  `json:"size_bytes"`
	SHA256         string `json:"sha256"`
}

type OrientationObservation struct {
	Source          MetadataSource `json:"source"`
	State           FieldState     `json:"state"`
	Value           *uint16        `json:"value,omitempty"`
	RotationDegrees int            `json:"rotation_degrees"`
	Mirrored        bool           `json:"mirrored"`
	Description     string         `json:"description,omitempty"`
}

type DeviceObservation struct {
	Source MetadataSource `json:"source"`
	State  FieldState     `json:"state"`
	Make   *string        `json:"make,omitempty"`
	Model  *string        `json:"model,omitempty"`
}

type StringObservation struct {
	Source MetadataSource `json:"source"`
	State  FieldState     `json:"state"`
	Name   string         `json:"name"`
	Value  *string        `json:"value,omitempty"`
}

type MetadataFinding struct {
	Code     string           `json:"code"`
	Severity FindingSeverity  `json:"severity"`
	Field    string           `json:"field"`
	Sources  []MetadataSource `json:"sources,omitempty"`
	Message  string           `json:"message"`
}

type Options struct {
	ExtractGPS     bool
	IncludeRawTags bool
}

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

func (s MetadataSource) String() string {
	switch s {
	case SourceEXIF: return "EXIF"
	case SourceXMP: return "XMP"
	case SourceIPTC: return "IPTC"
	case SourceC2PA: return "C2PA"
	default: return "UNKNOWN"
	}
}
func (s MetadataSource) MarshalJSON() ([]byte, error) { return json.Marshal(s.String()) }

func (s ExtractionState) String() string {
	switch s {
	case ExtractionCompleted: return "completed"
	case ExtractionAbsent: return "absent"
	case ExtractionPartial: return "partial"
	case ExtractionMalformed: return "malformed"
	case ExtractionUnsupported: return "unsupported"
	case ExtractionSkipped: return "skipped"
	case ExtractionLimitExceeded: return "limit_exceeded"
	case ExtractionFailed: return "failed"
	default: return "unknown"
	}
}
func (s ExtractionState) MarshalJSON() ([]byte, error) { return json.Marshal(s.String()) }

func (s FieldState) String() string {
	switch s {
	case FieldPresent: return "present"
	case FieldAbsent: return "absent"
	case FieldPartial: return "partial"
	case FieldInvalid: return "invalid"
	case FieldSkipped: return "skipped"
	case FieldUnsupported: return "unsupported"
	default: return "unknown"
	}
}
func (s FieldState) MarshalJSON() ([]byte, error) { return json.Marshal(s.String()) }

func (s TimeKind) String() string {
	switch s {
	case TimeOriginal: return "original"
	case TimeGPS: return "gps"
	case TimeCreated: return "created"
	case TimeModified: return "modified"
	default: return "unknown"
	}
}
func (s TimeKind) MarshalJSON() ([]byte, error) { return json.Marshal(s.String()) }

func (s FindingSeverity) String() string {
	switch s {
	case SeverityInfo: return "info"
	case SeverityWarning: return "warning"
	case SeverityError: return "error"
	default: return "unknown"
	}
}
func (s FindingSeverity) MarshalJSON() ([]byte, error) { return json.Marshal(s.String()) }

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
	codeTimeOriginalValueEmpty = "TIME_ORIGINAL_VALUE_EMPTY"
	codeTimeOriginalValueInvalid = "TIME_ORIGINAL_VALUE_INVALID"
	codeTimeOriginalOffsetEmpty = "TIME_ORIGINAL_OFFSET_EMPTY"
	codeTimeOriginalOffsetInvalid = "TIME_ORIGINAL_OFFSET_INVALID"
	codeTimeOriginalDateMissing = "TIME_ORIGINAL_DATE_MISSING"
	codeTimeDigitizedValueEmpty = "TIME_DIGITIZED_VALUE_EMPTY"
	codeTimeDigitizedValueInvalid = "TIME_DIGITIZED_VALUE_INVALID"
	codeTimeDigitizedOffsetEmpty = "TIME_DIGITIZED_OFFSET_EMPTY"
	codeTimeDigitizedOffsetInvalid = "TIME_DIGITIZED_OFFSET_INVALID"
	codeTimeDigitizedDateMissing = "TIME_DIGITIZED_DATE_MISSING"
	codeTimeModifiedValueEmpty = "TIME_MODIFIED_VALUE_EMPTY"
	codeTimeModifiedValueInvalid = "TIME_MODIFIED_VALUE_INVALID"
	codeTimeModifiedOffsetEmpty = "TIME_MODIFIED_OFFSET_EMPTY"
	codeTimeModifiedOffsetInvalid = "TIME_MODIFIED_OFFSET_INVALID"
	codeTimeModifiedDateMissing = "TIME_MODIFIED_DATE_MISSING"
	codeGPSTimestampDateEmpty = "GPS_TIMESTAMP_DATE_EMPTY"
	codeGPSTimestampDateInvalid = "GPS_TIMESTAMP_DATE_INVALID"
	codeGPSTimestampDateMissing = "GPS_TIMESTAMP_DATE_MISSING"
	codeGPSTimestampTimeEmpty = "GPS_TIMESTAMP_TIME_EMPTY"
	codeGPSTimestampTimeInvalid = "GPS_TIMESTAMP_TIME_INVALID"
	codeGPSTimestampTimeMissing = "GPS_TIMESTAMP_TIME_MISSING"
)
