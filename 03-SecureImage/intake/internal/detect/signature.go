package detect

import (
    in "03-SecureImage/intake"
)

func SignatureCheck(b []byte) map[in.ImageFormat]Match {
    jpeg	:= signatureJPEG(b)
    png		:= signaturePNG(b)
    webp	:= signatureWEBP(b)

    results := map[in.ImageFormat]Match {
        in.FormatJPG:  jpeg,
        in.FormatPNG:  png,
        in.FormatWebP: webp,
    }

    if jpeg == MISSMATCH && png == MISSMATCH && webp == MISSMATCH { 
		results[in.FormatUnknown] = UNKNOWN
    }

    return results
}