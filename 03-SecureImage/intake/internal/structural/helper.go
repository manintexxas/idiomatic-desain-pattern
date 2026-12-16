package structural

import in "github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage/intake"

func PixelCheck(width, height int) in.Report {
	report := in.Report{}

	if width <= 0 {
		report[in.Dec] = append(report[in.Dec], in.ErrWidthUnderFlow)
	}

	if height <= 0 {
		report[in.Dec] = append(report[in.Dec], in.ErrHeigthUnderFlow)
	}

	if width > MAX_WIDTH {
		report[in.Dec] = append(report[in.Dec], in.ErrWIdthOverFlow)
	}

	if height > MAX_HEIGHT {
		report[in.Dec] = append(report[in.Dec], in.ErrHeightOverFlow)
	}

	if width > 0 && height > 0 && width > MAX_PIXEL/height {
		report[in.Dec] = append(report[in.Dec], in.ErrPixelOverFlow)
	}

	return report
}