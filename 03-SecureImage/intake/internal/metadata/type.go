package metadata

import "time"

type (
	MetadataSource  uint8
	ExtractionState uint8
	FieldState      uint8
	TimeKind        uint8
	FindingSeverity uint8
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

	PositioningError	*Rational
	MapDatum			*string
}

type TimeObservation struct {
	Source MetadataSource
	Kind   TimeKind
	State  FieldState

	Parsed			*time.Time
	HasOffset 		bool
	NegativeSign 	bool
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