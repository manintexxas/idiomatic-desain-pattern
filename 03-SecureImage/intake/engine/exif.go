package engine

import (
	in "03-SecureImage/intake"
	md "03-SecureImage/intake/internal/metadata"
)

// ExtractImageMetadata reads source metadata. It never modifies the supplied image bytes.
// GPS extraction is always enabled because location evidence is a core SecureImage output.
func ExtractImageMetadata(content []byte, format in.ImageFormat, includeRawTags bool) md.MetadataReport {
	return md.ExtractEXIF(content, string(format), md.Options{
		ExtractGPS: true,
		IncludeRawTags: includeRawTags,
	})
}
