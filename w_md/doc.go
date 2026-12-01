/*
Copyright © 2026 Silicon Labs
*/

// Package w_md converts documents into Markdown for tooling that needs a
// text-friendly representation.
//
// The initial focus is PDF → Markdown using a pure-Go PDF reader (no CGO).
// Extracted text is plain content arranged as Markdown pages; complex layout,
// tables, and scanned/OCR PDFs are out of scope for this simple converter.
package w_md
