package structural

import (
    "bytes"
    "image/jpeg"
    "image/png"

    "golang.org/x/image/webp"
)

func (d DecodeConfigFunc) Decode(content []byte) (ImageFacts, error) {
    return d(content)
}

func DecodeJPEG(content []byte) (ImageFacts, error) {
    config, err := jpeg.DecodeConfig(bytes.NewReader(content))
    if err != nil {
        return ImageFacts{}, err
    }

    if err := pixelCheck(config.Height, config.Width); err != nil{
        return ImageFacts{}, err
    }

    return ImageFacts{
        Width:  config.Width,
        Height: config.Height,
    }, nil
}

func DecodePNG(content []byte) (ImageFacts, error) {
    config, err := png.DecodeConfig(bytes.NewReader(content))
    if err != nil {
        return ImageFacts{}, err
    }

    if err := pixelCheck(config.Height, config.Width); err != nil{
        return ImageFacts{}, err
    }

    return ImageFacts{
        Width:  config.Width,
        Height: config.Height,
    }, nil
}

func DecodeWebP(content []byte) (ImageFacts, error) {
    config, err := webp.DecodeConfig(bytes.NewReader(content))
    if err != nil {
        return ImageFacts{}, err
    }

    if err := pixelCheck(config.Height, config.Width); err != nil{
        return ImageFacts{}, err
    }

    return ImageFacts{
        Width:  config.Width,
        Height: config.Height,
    }, nil
}