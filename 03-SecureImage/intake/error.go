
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

    ErrUnsupportedFormat 				= errors.New("Unsupported format")
    ErrFileTooLarge 					= errors.New("File exceeds maximum size")
    ErrHeaderTooShort 					= errors.New("Signature is too short")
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
    ErrWidthUnderFlow                   = errors.New("Width must greater than 0")
    ErrHeigthUnderFlow                  = errors.New("Heigth must greater than 0")
    ErrWIdthOverFlow                    = errors.New("Width maximum exceed")
    ErrHeightOverFlow                   = errors.New("Heigth maximum exceed")
    ErrPixelOverFlow                    = errors.New("Pixel maximum exceed")
)

var (
    ErrDenominatorZero                  = errors.New("Invalid rational denominator")
    ErrInvalidRational                  = errors.New("Invalid retional value")
    
    ErrCoordinateMissing                = errors.New("Coordinate value is missing")
    ErrCoordinateInvalid                = errors.New("Raw coordinate value below zero")
    ErrInvalidLongCoordinate            = errors.New("Longitude coordinate limit exceed")
    ErrInvalidLatCoordinate             = errors.New("Latitude coordinate limit exceed")
    ErrInvalidLong                      = errors.New("Longitude contains nil value")
    ErrInvalidLat                       = errors.New("Latitude contains nil value")
    ErrReferenceInvalid                 = errors.New("Reference invalid")

    ErrDMSFallback                      = errors.New("Unexpected error")

    ErrErrPosMetInvalid                 = errors.New("Error posisition metter is nil")

    ErrMapDatumInvalid                  = errors.New("Map datum not available")
    ErrMapDatumEmpty                    = errors.New("Map datum cannot be empty")
)

var (
	ErrEXIFTagValueTypeUnsupported      = errors.New("EXIF tag value type is unsupported")

	ErrTimeOriginalValueEmpty           = errors.New("EXIF DateTimeOriginal is empty")
	ErrTimeOriginalValueInvalid         = errors.New("EXIF DateTimeOriginal has an invalid value")
	ErrTimeOriginalDateMissing          = errors.New("EXIF OffsetTimeOriginal exists without a usable DateTimeOriginal")

	ErrTimeOriginalOffsetEmpty          = errors.New("EXIF OffsetTimeOriginal is empty")
	ErrTimeOriginalOffsetInvalid        = errors.New("EXIF OffsetTimeOriginal has an invalid value")

	ErrTimeDigitizedValueEmpty          = errors.New("EXIF CreateDate is empty")
	ErrTimeDigitizedValueInvalid        = errors.New("EXIF CreateDate has an invalid value")
	ErrTimeDigitizedOffsetEmpty         = errors.New("EXIF OffsetTimeDigitized is empty")
	ErrTimeDigitizedOffsetInvalid       = errors.New("EXIF OffsetTimeDigitized has an invalid value")
	ErrTimeDigitizedDateMissing         = errors.New("EXIF OffsetTimeDigitized exists without a usable CreateDate")

	ErrTimeModifiedValueEmpty           = errors.New("EXIF ModifyDate is empty")
	ErrTimeModifiedValueInvalid         = errors.New("EXIF ModifyDate has an invalid value")
	ErrTimeModifiedOffsetEmpty          = errors.New("EXIF OffsetTime is empty")
	ErrTimeModifiedOffsetInvalid        = errors.New("EXIF OffsetTime has an invalid value")
	ErrTimeModifiedDateMissing          = errors.New("EXIF OffsetTime exists without a usable ModifyDate")

	ErrGPSTimestampDateEmpty            = errors.New("EXIF GPSDateStamp is empty")
	ErrGPSTimestampDateInvalid          = errors.New("EXIF GPSDateStamp has an invalid value")
	ErrGPSTimestampDateMissing          = errors.New("EXIF GPSTimeStamp exists without a usable GPSDateStamp")
	ErrGPSTimestampTimeEmpty            = errors.New("EXIF GPSTimeStamp is empty")
	ErrGPSTimestampTimeInvalid          = errors.New("EXIF GPSTimeStamp has an invalid value")
	ErrGPSTimestampTimeMissing          = errors.New("EXIF GPSDateStamp exists without a usable GPSTimeStamp")
)