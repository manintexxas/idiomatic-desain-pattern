package intake

type ImageUpload struct {
	FileName     string
	DeclaredMIME string
	Content      []byte
}

type AcceptedImage struct {
	Reason		Report

	File		string
	MIME		string
	Detected	string

	Flags		Flag
	ImageIdx	uint8
}

type RejectedImage struct {
	Reason		Report

	File		string
	MIME		string
	Detected	string

	Flags		Flag
	ImageIdx	uint8
}

type BatchReport struct {
	Accepted []AcceptedImage
	Rejected []RejectedImage
	Batches  [][]AcceptedImage
}

type BatchSummary struct {
	TotalInput    int
	AcceptedCount int
	RejectedCount int
	AcceptedBytes int64
	BatchCount    int
}
