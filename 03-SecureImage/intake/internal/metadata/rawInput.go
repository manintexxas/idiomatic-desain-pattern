package metadata

type Rational struct {
	Numerator   uint32
	Denominator uint32
	Ratio       float64
}

type EXIFGPSRaw struct {
	Latitude    *Rational
	LatitudeRef *string

	Longitude    *Rational
	LongitudeRef *string

	PositioningError *Rational
	MapDatum         *string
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

type EXIFExtendedTimeRaw struct {
	DateTimeOriginal    *string
	OffsetTimeOriginal  *string
	SubSecTimeOriginal  *string

	CreateDate          *string
	OffsetTimeDigitized *string

	ModifyDate          *string
	OffsetTime          *string

	GPSDateStamp        *string
	GPSTimeStamp        *string
}

