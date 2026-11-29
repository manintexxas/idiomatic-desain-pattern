package intake

type (
	ImageFormat string
	Status uint8

	FormatList	= [2]ImageFormat
	Report		= map[string][]error
)

const (
	Metadata	= "Metadata Report"
	Sig			= "Signature Report"
	Dec			= "Decode Config Report"
)

const (
	FormatUnknown	ImageFormat = ""
	FormatJPEG		ImageFormat = "jpeg"
	FormatPNG		ImageFormat = "png"
	FormatWebP		ImageFormat = "webp"
)

const (
	PASS 	Status = 1 << iota
	FLAG
	REJECT
)

var ext = [4]string{"jpg", "jpeg", "png", "webp"}

