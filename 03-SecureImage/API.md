# SecureImage Public Go API

SecureImage is a Go module and CLI for extracting source-image metadata and
producing a re-encoded image with embedded metadata removed.

## Install

From another Go module:

```sh
go get github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage@main
```

## Import

```go
import secureimage "github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage"
```

## Process and sanitize an image

```go
result, err := secureimage.ProcessImage(imageBytes, secureimage.Options{
    IncludeRawTags: true,
    JPEGQuality:    90,
})
if err != nil {
    // result.Report may contain source metadata extracted before
    // a later validation, decode, or processing failure.
    return err
}

sanitizedBytes := result.Content
outputExtension := result.Extension
sourceReport := result.Report
```

## Extract metadata without re-encoding

```go
report, err := secureimage.ExtractMetadata(imageBytes, secureimage.MetadataOptions{
    IncludeRawTags: true,
})
if err != nil {
    return err
}
```

GPS extraction is always enabled. The report includes coordinates, altitude,
GPS timestamp and status, measurement mode, satellites, DOP, speed, track,
camera image direction, destination information, datum, processing method,
area information, differential status, and positioning error where those
tags exist in the source.

Missing or invalid fields are represented by their field states and findings.
The API does not infer missing source GPS values.

## Process an io.Reader

```go
result, err := secureimage.ProcessReader(file, secureimage.Options{})
```

The public API limits input to 32 MiB. The engine performs structural
preflight, dimension and pixel checks, full decode, EXIF orientation
normalization, re-encoding, and output verification.

## Output formats

- JPEG input produces JPEG output.
- PNG input produces PNG output.
- WebP input produces PNG output.

The original input bytes are not modified. The source metadata report is
separate from the sanitized image. Reverse geocoding is not performed by this
package; any derived address should be stored separately from original EXIF
evidence.
