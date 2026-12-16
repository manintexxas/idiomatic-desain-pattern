# SecureImage

SecureImage is a local Go command-line tool for inspecting image metadata before image processing.

## Inspect an image

    go run ./cmd/secureimage -input ./photo.jpg

The command writes a separate JSON report beside the source image:

    photo.metadata.json

Use `-output -` to write JSON to standard output. Use `-all-tags` to include raw EXIF tags from every supported EXIF directory. All GPS tags are retained in the report whether or not `-all-tags` is enabled.

Supported image formats: JPEG, PNG and WebP.

## Metadata extraction

The report preserves the source file's SHA-256, size and detected format; EXIF orientation; camera make/model; capture timestamps; and GPS metadata including coordinates, altitude, GPS time, status, measurement mode, satellites, DOP, speed, track, image direction, destination coordinates/bearing/distance, map datum, processing method, area information, differential status, and horizontal positioning error when those EXIF fields exist.

GPS source tags are retained separately from normalized values. Missing fields remain absent; they are not inferred.

## Processing pipeline status

This is the metadata-intake stage. It does not yet produce a re-encoded sanitized image. Full pixel decoding, orientation normalization, re-encoding, metadata stripping and output verification are subsequent implementation stages.

The source image is never overwritten. The CLI reads only regular files up to 32 MiB.
