package metadata

type Rational struct {
	Numerator   uint32  `json:"numerator"`
	Denominator uint32  `json:"denominator"`
	Ratio       float64 `json:"ratio"`
}

type EXIFGPSRaw struct {
	Latitude    *Rational
	LatitudeRef *string
	Longitude    *Rational
	LongitudeRef *string
	PositioningError *Rational
	MapDatum *string
}

type RawTag struct {
	Source MetadataSource `json:"source"`
	Group string `json:"group"`
	ID string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
	Count uint32 `json:"count"`
	Value string `json:"value"`
	ValueEncoding string `json:"value_encoding"`
	Truncated bool `json:"truncated,omitempty"`
}

type EXIFExtendedTimeRaw struct {
	DateTimeOriginal *string
	OffsetTimeOriginal *string
	SubSecTimeOriginal *string
	CreateDate *string
	OffsetTimeDigitized *string
	ModifyDate *string
	OffsetTime *string
	GPSDateStamp *string
	GPSTimeStamp *string
}
