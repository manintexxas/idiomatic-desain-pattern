package structural

import in "03-SecureImage/intake"

func pixelCheck(width, height int) error {
	if width < 0 {
		return in.ErrWidthUnderFlow
	}

	if height < 0 {
		return in.ErrHeigthUnderFlow
	}

	if width > MAX_WIDTH {
		return in.ErrWIdthOverFlow
	}

	if height > MAX_HEIGHT {
		return in.ErrHeightOverFlow
	}

	if width * height > MAX_PIXEL {
		return in.ErrPixelOverFlow
	}

	return nil
}