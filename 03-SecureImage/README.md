# SecureImage

SecureImage is a local Go command-line tool for extracting source-image metadata and producing a re-encoded image with embedded metadata removed.

## Run

    go run ./cmd/secureimage -input ./photo.jpg

The command creates two files beside the source image:

    photo.sanitized.jpg
    photo.metadata.json

Use `-image-output` and `-output` to choose different destinations. Use `-output -` to write the JSON report to standard output. Use `-all-tags` to retain raw EXIF tags from all supported EXIF directories. GPS tags are always captured.

By default, existing output files are not overwritten. Use `-force` to replace them. The source image is never overwritten.

## Supported formats

- JPEG input produces JPEG output.
- PNG input produces PNG output.
- WebP input produces PNG output because the selected Go WebP package provides decoding but not encoding.

JPEG quality can be set with `-jpeg-quality` (1 through 100; default 90). PNG output is lossless.

## Source metadata report

The JSON report is extracted before image decoding and re-encoding. It retains the source file SHA-256, size and detected format; EXIF orientation; camera make/model; capture timestamps; and all recognized GPS IFD fields, including coordinates, altitude, GPS time, fix status, measurement mode, satellites, DOP, speed, track, camera image direction, destination data, map datum, processing method, area information, differential status, and horizontal positioning error where those tags exist.

Raw GPS tag values are kept separately from normalized values. Missing fields are reported as absent rather than inferred. GPS values are source-file evidence; a reverse-geocoded address is not part of the source metadata and is not yet implemented.

## Image processing and sanitization

The tool fully decodes the image, applies EXIF Orientation values 1 through 8 to the actual pixels, and re-encodes the pixels into a fresh image container. This avoids copying EXIF, GPS, XMP, IPTC, and other source metadata blocks into the output.

The output is decoded again and checked for expected format and dimensions. EXIF absence is verified before the command writes either output. The metadata JSON remains separate and preserves the extracted source evidence.

The CLI accepts regular files up to 32 MiB. Pixel dimensions and total pixel count are bounded during preflight. Output files are written through temporary files in their destination directories and created with private file permissions.

## Scope notes

Re-encoding JPEG is lossy; the default quality is 90. PNG remains lossless. Re-encoding does not preserve source ICC colour profiles, so wide-gamut images may render differently in colour-managed applications. The original image is never modified.
