/*
Copyright © 2026 Silicon Labs
*/

package w_md

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Format identifies an input document type that w_md can convert.
type Format int

const (
	// FormatUnknown means the input type could not be determined.
	FormatUnknown Format = iota
	// FormatPDF is a Portable Document Format file.
	FormatPDF
	// FormatDOCX is an Office Open XML Word document (.docx).
	FormatDOCX
)

func (f Format) String() string {
	switch f {
	case FormatPDF:
		return "pdf"
	case FormatDOCX:
		return "docx"
	default:
		return "unknown"
	}
}

// DetectFormat inspects path (extension and, when needed, file content) and
// returns the document format. Unsupported or unreadable inputs yield an error.
func DetectFormat(path string) (Format, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".pdf":
		return FormatPDF, nil
	case ".docx":
		return FormatDOCX, nil
	case ".doc":
		return FormatUnknown, fmt.Errorf("legacy .doc is not supported; save as .docx and retry: %s", path)
	}

	f, err := os.Open(path)
	if err != nil {
		return FormatUnknown, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	var hdr [8]byte
	n, err := io.ReadFull(f, hdr[:])
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return FormatUnknown, fmt.Errorf("read %s: %w", path, err)
	}
	format := detectFormatFromHeader(hdr[:n])
	if format == FormatUnknown {
		return FormatUnknown, fmt.Errorf("unsupported document format for %s (supported: .pdf, .docx)", path)
	}
	if format == FormatDOCX {
		if ok, err := zipContainsWordDocument(path); err != nil {
			return FormatUnknown, err
		} else if !ok {
			return FormatUnknown, fmt.Errorf("zip archive is not a .docx (missing word/document.xml): %s", path)
		}
	}
	return format, nil
}

func detectFormatFromHeader(hdr []byte) Format {
	if len(hdr) >= 4 && bytes.HasPrefix(hdr, []byte("%PDF")) {
		return FormatPDF
	}
	// DOCX is a ZIP package (local file header magic).
	if len(hdr) >= 4 && hdr[0] == 'P' && hdr[1] == 'K' && hdr[2] == 3 && hdr[3] == 4 {
		return FormatDOCX
	}
	return FormatUnknown
}
