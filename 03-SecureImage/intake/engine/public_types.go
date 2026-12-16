package engine

import md "github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage/intake/internal/metadata"

// Public aliases keep metadata report types stable at the engine boundary.
type (
	MetadataSource          = md.MetadataSource
	ExtractionState         = md.ExtractionState
	FieldState              = md.FieldState
	TimeKind                = md.TimeKind
	FindingSeverity         = md.FindingSeverity
	SourceResult            = md.SourceResult
	MetadataReport          = md.MetadataReport
	ExtractedMetadata       = md.ExtractedMetadata
	GPSObservation          = md.GPSObservation
	GPSMeasureObservation   = md.GPSMeasureObservation
	TimeObservation         = md.TimeObservation
	InputInfo               = md.InputInfo
	OrientationObservation  = md.OrientationObservation
	DeviceObservation       = md.DeviceObservation
	StringObservation      = md.StringObservation
	MetadataFinding         = md.MetadataFinding
	ProcessingReport        = md.ProcessingReport
	RawTag                  = md.RawTag
	Rational                = md.Rational
)

const (
	SourceEXIF = md.SourceEXIF
	SourceXMP  = md.SourceXMP
	SourceIPTC = md.SourceIPTC
	SourceC2PA = md.SourceC2PA
)

const (
	TimeOriginal = md.TimeOriginal
	TimeGPS      = md.TimeGPS
	TimeCreated  = md.TimeCreated
	TimeModified = md.TimeModified
)

const (
	ExtractionCompleted     = md.ExtractionCompleted
	ExtractionAbsent        = md.ExtractionAbsent
	ExtractionPartial       = md.ExtractionPartial
	ExtractionMalformed     = md.ExtractionMalformed
	ExtractionUnsupported   = md.ExtractionUnsupported
	ExtractionSkipped       = md.ExtractionSkipped
	ExtractionLimitExceeded = md.ExtractionLimitExceeded
	ExtractionFailed        = md.ExtractionFailed
)

const (
	FieldPresent     = md.FieldPresent
	FieldAbsent      = md.FieldAbsent
	FieldPartial     = md.FieldPartial
	FieldInvalid     = md.FieldInvalid
	FieldSkipped     = md.FieldSkipped
	FieldUnsupported = md.FieldUnsupported
)

const (
	SeverityInfo    = md.SeverityInfo
	SeverityWarning = md.SeverityWarning
	SeverityError   = md.SeverityError
)
