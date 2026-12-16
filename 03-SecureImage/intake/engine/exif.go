package engine

import (
	in "github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage/intake"
	de "github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage/intake/internal/detect"
	md "github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage/intake/internal/metadata"
)

// ExtractImageMetadata reads source metadata. It never modifies the supplied image bytes.
// GPS extraction is always enabled because location evidence is a core SecureImage output.
func ExtractImageMetadata(content []byte, format in.ImageFormat, includeRawTags bool) md.MetadataReport {
	return md.ExtractEXIF(content, string(format), md.Options{
		ExtractGPS: true,
		IncludeRawTags: includeRawTags,
	})
}


// DetectImageFormat detects a supported format from its binary signature.
// It does not replace structural validation or full image decoding.
func DetectImageFormat(content []byte) in.ImageFormat {
	matches := de.SignatureCheck(content)
	var detected in.ImageFormat
	for _, candidate := range []in.ImageFormat{
		in.FormatJPEG,
		in.FormatPNG,
		in.FormatWebP,
	} {
		if matches[candidate] != de.MATCH {
			continue
		}
		if detected != in.FormatUnknown {
			return in.FormatUnknown
		}
		detected = candidate
	}
	return detected
}
