package detect

import (
	in "github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage/intake"
)

func CheckSignatureInfo(format in.FormatList, state map[in.ImageFormat]Match, metadataStatus in.Status) (in.ImageFormat, in.Status, error) {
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

        case MISSMATCH:

        default:
            return in.FormatUnknown, in.REJECT, in.ErrUnsupportedFormat
		}
	}

	if matchedFormat != in.FormatUnknown {
		if matchedExpected {
			return matchedFormat, in.PASS, nil
		}

		return matchedFormat, in.FLAG, in.ErrMatchButDifFormat
	}

    if insufficientCount > 0 {
        return in.FormatUnknown, in.REJECT, in.ErrSignatureTooShort
    }

	if allMismatch {
		return in.FormatUnknown, in.REJECT, in.ErrSignatureUnknown
	}

	return in.FormatUnknown, in.REJECT, in.ErrSignatureFallback
}
