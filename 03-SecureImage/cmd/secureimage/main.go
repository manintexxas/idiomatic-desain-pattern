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

	"github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage/intake"
	"github.com/manintexxas/idiomatic-desain-pattern/03-SecureImage/intake/engine"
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

	inputPath := flags.String("input", "", "path to the image to inspect and sanitize")
	metadataPath := flags.String("output", "", "metadata JSON output path; use - for stdout")
	imagePath := flags.String("image-output", "", "sanitized image output path")
	allTags := flags.Bool("all-tags", false, "include raw tags from all EXIF directories")
	jpegQuality := flags.Int("jpeg-quality", 90, "JPEG output quality (1-100)")
	force := flags.Bool("force", false, "allow replacing existing output files")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *inputPath == "" {
		return errors.New("missing -input path")
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	if *jpegQuality < 1 || *jpegQuality > 100 {
		return errors.New("JPEG quality must be between 1 and 100")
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

	_, detected, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return fmt.Errorf("image preflight failed: %w", err)
	}
	format := intake.ImageFormat(detected)
	switch format {
	case intake.FormatJPEG, intake.FormatPNG, intake.FormatWebP:
	default:
		return fmt.Errorf("unsupported image format %q", detected)
	}
	// ProcessImage repeats the bounded preflight before full decoding.

	processed, err := engine.ProcessImage(content, format, engine.ProcessOptions{
		IncludeRawTags: *allTags,
		JPEGQuality: *jpegQuality,
	})
	if err != nil {
		return fmt.Errorf("image processing failed: %w", err)
	}
	processed.Report.Input.FileName = filepath.Base(*inputPath)

	if *imagePath == "" {
		*imagePath = strings.TrimSuffix(*inputPath, filepath.Ext(*inputPath)) + ".sanitized" + processed.Extension
	}
	if *metadataPath == "" {
		*metadataPath = strings.TrimSuffix(*inputPath, filepath.Ext(*inputPath)) + ".metadata.json"
	}

	if err := validateOutputPaths(*inputPath, *imagePath, *metadataPath); err != nil {
		return err
	}

	reportBytes, err := marshalReport(processed.Report)
	if err != nil {
		return fmt.Errorf("encode metadata report: %w", err)
	}

	if err := writeOutputAtomic(*imagePath, processed.Content, *force); err != nil {
		return fmt.Errorf("write sanitized image: %w", err)
	}
	if *metadataPath == "-" {
		if _, err := os.Stdout.Write(reportBytes); err != nil {
			if !*force {
				_ = os.Remove(*imagePath)
			}
			return fmt.Errorf("write metadata report to stdout: %w", err)
		}
	} else if err := writeOutputAtomic(*metadataPath, reportBytes, *force); err != nil {
		if !*force {
			_ = os.Remove(*imagePath)
		}
		return fmt.Errorf("write metadata report: %w", err)
	}

	fmt.Fprintf(os.Stderr, "sanitized image: %s\n", *imagePath)
	if *metadataPath != "-" {
		fmt.Fprintf(os.Stderr, "metadata report: %s\n", *metadataPath)
	}
	return nil
}

func marshalReport(report any) ([]byte, error) {
	var output bytes.Buffer
	encoder := json.NewEncoder(&output)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(report); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func validateOutputPaths(inputPath, imagePath, metadataPath string) error {
	inputAbs, err := filepath.Abs(inputPath)
	if err != nil {
		return fmt.Errorf("resolve input path: %w", err)
	}
	imageAbs, err := filepath.Abs(imagePath)
	if err != nil {
		return fmt.Errorf("resolve image output path: %w", err)
	}
	if samePath(inputAbs, imageAbs) || sameExistingFile(inputPath, imagePath) {
		return errors.New("sanitized image output must not overwrite or alias the source image")
	}
	if metadataPath == "-" {
		return nil
	}
	metadataAbs, err := filepath.Abs(metadataPath)
	if err != nil {
		return fmt.Errorf("resolve metadata output path: %w", err)
	}
	if samePath(inputAbs, metadataAbs) || sameExistingFile(inputPath, metadataPath) {
		return errors.New("metadata output must not overwrite or alias the source image")
	}
	if samePath(imageAbs, metadataAbs) || sameExistingFile(imagePath, metadataPath) {
		return errors.New("image and metadata outputs must use different files")
	}
	return nil
}

func samePath(left, right string) bool {
	return filepath.Clean(left) == filepath.Clean(right)
}

func sameExistingFile(left, right string) bool {
	leftInfo, leftErr := os.Stat(left)
	rightInfo, rightErr := os.Stat(right)
	return leftErr == nil && rightErr == nil && os.SameFile(leftInfo, rightInfo)
}

func writeOutputAtomic(path string, content []byte, overwrite bool) error {
	directory := filepath.Dir(path)
	temporary, err := os.CreateTemp(directory, ".secureimage-*")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)

	if err := temporary.Chmod(0o600); err != nil {
		_ = temporary.Close()
		return err
	}
	if _, err := temporary.Write(content); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}

	if overwrite {
		if err := os.Rename(temporaryPath, path); err == nil {
			return nil
		}
		// Windows does not replace an existing destination with Rename. Move the
		// previous file aside first and restore it if publishing the new file fails.
		if info, statErr := os.Lstat(path); statErr == nil {
			if info.IsDir() {
				return errors.New("output path is a directory")
			}
			backup, backupErr := os.CreateTemp(directory, ".secureimage-backup-*")
			if backupErr != nil {
				return backupErr
			}
			backupPath := backup.Name()
			if closeErr := backup.Close(); closeErr != nil {
				_ = os.Remove(backupPath)
				return closeErr
			}
			if removeErr := os.Remove(backupPath); removeErr != nil {
				return removeErr
			}
			if moveErr := os.Rename(path, backupPath); moveErr != nil {
				return moveErr
			}
			if publishErr := os.Rename(temporaryPath, path); publishErr != nil {
				if restoreErr := os.Rename(backupPath, path); restoreErr != nil {
					return fmt.Errorf("publish failed: %v; restoring previous output failed: %w", publishErr, restoreErr)
				}
				return publishErr
			}
			return os.Remove(backupPath)
		} else if !errors.Is(statErr, os.ErrNotExist) {
			return statErr
		}
		return os.Rename(temporaryPath, path)
	}
	// Linking a same-directory temporary file publishes atomically without replacing
	// an existing path, avoiding an overwrite race between Stat and Rename.
	if err := os.Link(temporaryPath, path); err != nil {
		return err
	}
	return os.Remove(temporaryPath)
}
