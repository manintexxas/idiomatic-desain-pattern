package detect

import (
	in "03-SecureImage/intake"
)


func CheckSignatureInfo( format in.FormatList, state map[in.ImageFormat]Match, metadataStatus in.Status,) (in.FormatList, in.Status, error) {
    expected1 := format[0]
    var expected2 in.ImageFormat

    if metadataStatus == in.FLAG {
        expected2 = format[1]
    }

    supportedFormats := [...]in.ImageFormat{
        in.FormatJPEG,
        in.FormatPNG,
        in.FormatWebP,
    }

    insufficientCount := 0

    insufficientFormats := in.FormatList{}
    matchedFormat := in.FormatUnknown
    matchedExpected := false
    allMismatch := true

    for _, detected := range supportedFormats {
        result, exists := state[detected]

        if !exists {
            allMismatch = false
            continue
        }

        if result != MISSMATCH {
            allMismatch = false
        }

        switch result {
        case MATCH:
            matchedFormat = detected

            matchedExpected = detected == expected1 || (expected2 != in.FormatUnknown && detected == expected2)

        case INSUFFIENCET:
            insufficientCount++

            if insufficientCount == len(supportedFormats) {
                return format, in.FLAG, in.ErrTooMuchInsuffienct

            }

            insufficientFormats[insufficientCount-1] = detected

        }
    }

    if matchedFormat != in.FormatUnknown {
        match := in.FormatList{matchedFormat}

        if matchedExpected {
            return match, in.PASS, nil
        }

        return match, in.FLAG, in.ErrMatchButDifFormat
    }

    if allMismatch {
        return in.FormatList{}, in.REJECT, in.ErrSignatureUnknown
    }

    if insufficientCount > 0 {
    return insufficientFormats, in.FLAG, in.ErrTooMuchInsuffienct
    }

    return format, in.FLAG, in.ErrSignatureFallback
}