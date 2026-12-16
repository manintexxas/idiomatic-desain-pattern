package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	"03-SecureImage/intake"
	"03-SecureImage/intake/engine"
	md "03-SecureImage/intake/internal/metadata"
	_ "golang.org/x/image/webp"
)

const maxInputBytes = 32 << 20

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "secureimage:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("secureimage", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)

	inputPath := flags.String("input", "", "path to the image to inspect")
	outputPath := flags.String("output", "", "metadata JSON output path; use - for stdout")
	allTags := flags.Bool("all-tags", false, "include raw tags from all EXIF directories")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *inputPath == "" {
		return errors.New("missing -input path")
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}

	file, err := os.Open(*inputPath)
	if err != nil {
		return fmt.Errorf("open input: %w", err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("stat input: %w", err)
	}
	if !info.Mode().IsRegular() {
		return errors.New("input must be a regular file")
	}
	if info.Size() <= 0 {
		return errors.New("input file is empty")
	}
	if info.Size() > maxInputBytes {
		return fmt.Errorf("input exceeds %d bytes", maxInputBytes)
	}

	content, err := io.ReadAll(io.LimitReader(file, maxInputBytes+1))
	if err != nil {
		return fmt.Errorf("read input: %w", err)
	}
	if len(content) > maxInputBytes {
		return fmt.Errorf("input exceeds %d bytes", maxInputBytes)
	}

	config, detected, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return fmt.Errorf("image preflight failed: %w", err)
	}
	format := intake.ImageFormat(detected)
	switch format {
	case intake.FormatJPEG, intake.FormatPNG, intake.FormatWebP:
	default:
		return fmt.Errorf("unsupported image format %q", detected)
	}

	_, status, findings, facts := engine.ValidatePreflight(content, format, intake.PASS, make(intake.Report))
	if status != intake.PASS {
		return fmt.Errorf("image preflight rejected: %v", findings)
	}
	if facts.Width != config.Width || facts.Height != config.Height {
		return errors.New("image preflight returned inconsistent dimensions")
	}

	report := engine.ExtractImageMetadata(content, format, md.Options{
		ExtractGPS: true, IncludeRawTags: *allTags,
	})
	report.Input.FileName = filepath.Base(*inputPath)

	if *outputPath == "" {
		*outputPath = strings.TrimSuffix(*inputPath, filepath.Ext(*inputPath)) + ".metadata.json"
	}
	var destination io.Writer = os.Stdout
	var outputFile *os.File
	if *outputPath != "-" {
		outputFile, err = os.Create(*outputPath)
		if err != nil {
			return fmt.Errorf("create metadata output: %w", err)
		}
		defer outputFile.Close()
		destination = outputFile
	}

	encoder := json.NewEncoder(destination)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(report); err != nil {
		return fmt.Errorf("write metadata JSON: %w", err)
	}
	if outputFile != nil {
		fmt.Fprintf(os.Stderr, "metadata written: %s\n", *outputPath)
	}
	return nil
}
