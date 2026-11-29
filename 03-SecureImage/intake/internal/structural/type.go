package structural

const (
	MAX_WIDTH	= 4_096
	MAX_HEIGHT	= 4_096
	MAX_PIXEL	= 16_000_000
)

type ImageFacts	struct {
	Width	int
	Height	int
}

type DecodeConfig interface {
    Decode(content []byte) (ImageFacts, error)
}

type DecodeConfigFunc func(content []byte) (ImageFacts, error)
