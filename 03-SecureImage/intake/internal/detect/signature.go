package detect

import (
    in "03-SecureImage/intake"
)

func SignatureCheck(b []byte) map[in.ImageFormat]Match {
    jpeg := signatureJPEG(b)
    png := signaturePNG(b)
    webp := signatureWEBP(b)

    return map[in.ImageFormat]Match{
        in.FormatJPEG: jpeg,
        in.FormatPNG:  png,
        in.FormatWebP: webp,
    }
}