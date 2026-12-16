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
	Processing    *ProcessingReport `json:"processing,omitempty"`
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

type ProcessingReport struct {
	DecodeState       string `json:"decode_state"`
	OrientationValue  uint16 `json:"orientation_value"`
	OrientationState  string `json:"orientation_state"`
	ReencodeState     string `json:"reencode_state"`
	SanitizationState string `json:"sanitization_state"`
	VerificationState string `json:"verification_state"`
	OutputFormat      string `json:"output_format"`
	OutputWidth       int    `json:"output_width"`
	OutputHeight      int    `json:"output_height"`
	OutputSizeBytes   int64  `json:"output_size_bytes"`
	OutputSHA256      string `json:"output_sha256"`
}

type Options struct {
	ExtractGPS     bool
	IncludeRawTags bool
}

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

