package engine

import (
	in "03-SecureImage/intake"
	md "03-SecureImage/intake/internal/metadata"
)

// ExtractImageMetadata reads source metadata. It never modifies the supplied image bytes.
func ExtractImageMetadata(content []byte, format in.ImageFormat, options md.Options) md.MetadataReport {
	return md.ExtractEXIF(content, string(format), options)
}
