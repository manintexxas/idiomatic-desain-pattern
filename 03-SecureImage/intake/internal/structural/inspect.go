package structural

type ImageFacts	struct {
	Width				int
	Height				int
}

type DecodeConfig interface {
    Decode(content []byte) (ImageFacts, error)
}

type DecodeConfigFunc func(content []byte) (ImageFacts, error)
