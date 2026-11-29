
package intake

import "errors"

var (
    ErrEmptyMetadata					= errors.New("Metadata cannot be empty")
	ErrMalformedMetadata				= errors.New("Malformed metadata detect")
	ErrExtDoesntMatch					= errors.New("Extension doesn't match")

	ErrFileNameTooShort					= errors.New("Filename too short")
    ErrForbiddenCharacter				= errors.New("Contains forbidden character")
    ErrInvalidFileName					= errors.New("Invalid file name")
    ErrFileNameContainsInvalidSymbol 	= errors.New("Filename contains invalid symbol")
    ErrFileNameTooLong 					= errors.New("Filename exceeds maximum length")

	ErrMIMETooShort						= errors.New("MIME too short")
    ErrInvalidMIME 						= errors.New("Invalid MIME")
    ErrMIMETooLong 						= errors.New("MIME exceeds maximum length")
    ErrMIMEContainsInvalidToken 		= errors.New("MIME contains invalid token")
    ErrMIMEParameterNotAllowed 			= errors.New("MIME parameter is not allowed")

    ErrMIMEMismatchFileName 			= errors.New("MIME and filename extension do not match")
    ErrMIMEMismatchSignature 			= errors.New("MIME and signature do not match")

    ErrInvalidConfig 					= errors.New("Configuration is invalid")

    ErrEmptyPayload 					= errors.New("Payload is empty")
    ErrUnsupportedFormat 				= errors.New("Unsupported format")
    ErrFileTooLarge 					= errors.New("File exceeds maximum size")
    ErrHeaderTooShort 					= errors.New("Signature is too short")
    ErrImagePixelLimitExceeded 			= errors.New("Image pixel limit exceeded")
    ErrDecodeFailed 					= errors.New("Image decoding failed")

    ErrBatchLimitExceeded 				= errors.New("Batch exceeds maximum file count")

	ErrUnnecessaryDot					= errors.New("Unneccessary dot char detect")
)

var (
    ErrSignatureTooShort                = errors.New("Signature too short")
    ErrMismatchSignature                = errors.New("Signature format mismatch")
    ErrSignatureUnknown                 = errors.New("Signature not match any format")

    ErrMatchButDifFormat                = errors.New("Match but different formats")
    ErrEmptySignature                   = errors.New("Signature is empty")
    ErrContains2Format                  = errors.New("Signature contains 2 format")

    ErrUnexpectedMatchedFormat          = errors.New("Unexpected matched format")
    ErrSignatureFallback                = errors.New("Unexpected output")
)

var (
    ErrBinaryCorrupt                    = errors.New("Unsupported binary")
)
