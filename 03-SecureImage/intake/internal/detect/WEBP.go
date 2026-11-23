package detect

func signatureWEBP(b []byte) Match {
	const webpOffset = 8
	const headerLength = webpOffset + len(WEBP)

	for i := 0; i < len(b) && i < headerLength; i++ {
		if i < len(RIF) {
			if b[i] != RIF[i] {
				return MISSMATCH
			}

		} else if i < webpOffset {
			continue

		} else if b[i] != WEBP[i-webpOffset] {
			return MISSMATCH
		}
	}

	if len(b) < headerLength {
		return INSUFFIENCET
	}

	return MATCH
}
