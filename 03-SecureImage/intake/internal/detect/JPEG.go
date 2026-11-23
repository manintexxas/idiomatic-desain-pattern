package detect

func signatureJPEG(b []byte) Match {
    for i := 0; i < len(b) && i < len(SOI); i++ {
        if b[i] != SOI[i] {
            return MISSMATCH
        }
    }

    if len(b) < len(SOI) {
        return INSUFFIENCET
    }

    return MATCH
}