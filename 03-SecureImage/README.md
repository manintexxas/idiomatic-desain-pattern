# SecureImage

SecureImage is a reusable Go module and local CLI for extracting source-image
metadata and producing a re-encoded image with embedded metadata removed.

## Use as a Go dependency

Install it from another Go module:

```sh
go get github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage@main
```

Import the public root package:

```go
import secureimage "github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage"
```

Process and sanitize an image:

```go
result, err := secureimage.ProcessImage(imageBytes, secureimage.Options{
    IncludeRawTags: true,
    JPEGQuality:    90,
})
if err != nil {
    // result.Report can still contain source metadata if processing
    // failed after metadata extraction.
    return err
}

sanitizedImage := result.Content
metadataReport := result.Report
```

Extract metadata without re-encoding:

```go
report, err := secureimage.ExtractMetadata(imageBytes, secureimage.MetadataOptions{
    IncludeRawTags: true,
})
if err != nil {
    return err
}
```

GPS extraction is always enabled. Additional non-GPS EXIF tags can be
included with `IncludeRawTags`. The API also offers `DetectFormat` and
`ProcessReader`. See [API.md](API.md) for the public API reference.

## Run the CLI

    go run ./cmd/secureimage -input ./photo.jpg

The command creates two files beside the source image:

    photo.sanitized.jpg
    photo.metadata.json

Use `-image-output` and `-output` to choose different destinations. Use
`-output -` to write the JSON report to standard output. Use `-all-tags`
to retain raw EXIF tags from all supported EXIF directories. GPS tags are
always captured.

By default, existing output files are not overwritten. Use `-force` to
replace them. The source image is never overwritten.

## Supported formats

- JPEG input produces JPEG output.
- PNG input produces PNG output.
- WebP input produces PNG output because the selected Go WebP package provides decoding but not encoding.

JPEG quality can be set with `-jpeg-quality` (1 through 100; default 90).
PNG output is lossless.

## Source metadata report

The JSON report is extracted before image decoding and re-encoding. It retains
the source file SHA-256, size and detected format; EXIF orientation; camera
make/model; capture timestamps; and recognized GPS IFD fields, including
coordinates, altitude, GPS time, fix status, measurement mode, satellites,
DOP, speed, track, camera image direction, destination data, map datum,
processing method, area information, differential status, and horizontal
positioning error where those tags exist.

Raw GPS tag values are kept separately from normalized values. Missing fields
are reported as absent rather than inferred. GPS values are source-file
evidence; a reverse-geocoded address is not part of the source metadata and
must remain separate from original EXIF evidence.

## Image processing and sanitization

The tool fully decodes the image, applies EXIF Orientation values 1 through 8
to the actual pixels, and re-encodes the pixels into a fresh image container.
This avoids copying EXIF, GPS, XMP, IPTC, and other source metadata blocks
into the output.

The output is decoded again and checked for expected format and dimensions.
EXIF absence is verified before the CLI writes either output. The metadata
JSON remains separate and preserves the extracted source evidence.

The CLI and public API accept regular image input up to 32 MiB. Pixel
dimensions and total pixel count are bounded during preflight. CLI output
files are written through temporary files in their destination directories
and created with private file permissions.

## Scope notes

Re-encoding JPEG is lossy; the default quality is 90. PNG remains lossless.
Re-encoding does not preserve source ICC colour profiles, so wide-gamut
images may render differently in colour-managed applications. The original
image is never modified.
