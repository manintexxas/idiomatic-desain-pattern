package engine

import (
	in "github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage/intake"
	de "github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage/intake/internal/detect"
	norm "github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage/intake/internal/normalize"
	st "github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage/intake/internal/structural"
)


func ValidateImageMetadata(mime, fileName string) (in.FormatList, in.Status, in.Report) {
	canonicalMIME, err := norm.NormalizeMIME(mime)
	report := make(in.Report)

	if err != nil {
		report[in.Metadata] = append(report[in.Metadata], err)
	}

	normalizedFileName, err := norm.NormalizeFileName(fileName)
	if err != nil {
		report[in.Metadata] = append(report[in.Metadata], err)
	}

	if len(report) > 0 {
		return [2]in.ImageFormat{}, in.REJECT, report
	}

	format, status, err := norm.ValidateMetadataConsistency(canonicalMIME, normalizedFileName)

	if err != nil {
		report[in.Metadata] = append(report[in.Metadata], err)
	}

	return format, status, report
}


func ValidateSignature(content []byte, formats in.FormatList, metadataStatus in.Status, report in.Report ) (in.ImageFormat, in.Status, in.Report) {
    if metadataStatus == in.REJECT {
        return in.FormatUnknown, in.REJECT, report
    }

    state := de.SignatureCheck(content)

    nextFormats, signatureStatus, signatureErr := de.CheckSignatureInfo(formats, state, metadataStatus)

    if signatureErr != nil {
        report[in.Sig] = append(report[in.Sig], signatureErr)
    }

    if signatureStatus == in.REJECT {
        return in.FormatUnknown, in.REJECT, report
    }

    if metadataStatus == in.FLAG || signatureStatus == in.FLAG {
        return nextFormats, in.FLAG, report
    }

    if signatureStatus == in.PASS {
        return nextFormats, in.PASS, report
    }

    return in.FormatUnknown, in.REJECT, report
}


func ValidatePreflight(content []byte, format in.ImageFormat, status in.Status, report in.Report) (in.ImageFormat, in.Status, in.Report, st.ImageFacts) {

    if status == in.REJECT {
        return in.FormatUnknown, in.REJECT, report, st.ImageFacts{}
    }

    if report == nil {
        report = make(in.Report)
    }

    var de st.DecodeConfig

    switch format {
    case in.FormatJPEG:
        de = st.DecodeConfigFunc(st.DecodeJPEG)

    case in.FormatPNG:
        de = st.DecodeConfigFunc(st.DecodePNG)

    case in.FormatWebP:
        de = st.DecodeConfigFunc(st.DecodeWebP)

    default:
        report[in.Dec] = append(report[in.Dec], in.ErrUnsupportedFormat)
        return format, in.REJECT, report, st.ImageFacts{}
    }

    fact, err := de.Decode(content)
    if err != nil {
        report[in.Dec] = append(report[in.Dec], in.ErrBinaryCorrupt)
        return format, in.REJECT, report, st.ImageFacts{}
    }

    pixelReport := st.PixelCheck(fact.Width, fact.Height)

    for key, findings := range pixelReport {
        report[key] = append(report[key], findings...)
    }

    if len(pixelReport) > 0 {
        return format, in.REJECT, report, st.ImageFacts{}
    }

    return format, in.PASS, report, fact
}
