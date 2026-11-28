package engine

import (
	in "03-SecureImage/intake"
	de "03-SecureImage/intake/internal/detect"
	norm "03-SecureImage/intake/internal/normalize"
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


func ValidateSignature(signature []byte, formats in.FormatList, metadataStatus in.Status, report in.Report ) (in.FormatList, in.Status, in.Report) {
    if metadataStatus == in.REJECT {
        return in.FormatList{}, in.REJECT, report
    }

    state := de.SignatureCheck(signature)

    nextFormats, signatureStatus, signatureErr := de.CheckSignatureInfo(formats, state, metadataStatus)

    if signatureErr != nil {
        report[in.Sig] = append(report[in.Sig], signatureErr)
    }

    if signatureStatus == in.REJECT {
        return in.FormatList{}, in.REJECT, report
    }

    if metadataStatus == in.FLAG || signatureStatus == in.FLAG {
        return nextFormats, in.FLAG, report
    }

    if signatureStatus == in.PASS {
        return nextFormats, in.PASS, report
    }

    return in.FormatList{}, in.REJECT, report
}
