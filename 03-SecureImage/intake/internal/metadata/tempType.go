package metadata

import "time"

type DMS struct {
	Value     float64
	Reference string
}

type coordinateRules struct {
	Field string

	RationalInvalidCode   string
	DenominatorZeroCode   string
	RationalNonFiniteCode string

	ValueMissingCode      string
	ReferenceMissingCode  string
	ReferenceInvalidCode  string
	CoordinateInvalidCode string

	PositiveReference string
	NegativeReference string
}

type exifDateTimeSpec struct {
	rawDT     *string
	rawOffset *string

	dtField     string
	offsetField string

	emptyDTCode    string
	invalidDTCode  string
	missingDTCode  string
	emptyOffCode   string
	invalidOffCode string

	emptyDTErr    error
	invalidDTErr  error
	missingDTErr  error
	emptyOffErr   error
	invalidOffErr error
}

type gpsDateParts struct {
	year, month, day int
}

type gpsTimeParts struct {
	hour, minute, sec, nsec int
}

type gpsRawFieldSpec[T any] struct {
	raw         *string
	field       string
	emptyCode   string
	emptyErr    error
	invalidCode string
	invalidErr  error
	parse       func(string) (T, bool)
}

type offsetTimeObsSpec struct {
	kind      TimeKind
	rawDT     *string
	rawOffset *string
	validate  func(*string, *string) (*time.Time, bool, bool, []MetadataFinding)
}

type gpsTimeObsSpec struct {
	dateStamp *string
	timeStamp *string
}