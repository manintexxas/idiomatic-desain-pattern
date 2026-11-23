package detect

func signaturePNG(b []byte) Match {
	for i := 0; i < len(b) && i < len(SIG); i++ {
		if b[i] != SIG[i] {
			return MISSMATCH
		}
	}

	if len(b) < len(SIG) {
		return INSUFFIENCET
	}

	return MATCH
}
