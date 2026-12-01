package services

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSplitIntoChunksPreservesUnicodeAndOverlap(t *testing.T) {
	chunks := splitIntoChunks("ab😀cd", 2, 3, 1)
	if len(chunks) != 2 {
		t.Fatalf("got %d chunks, want 2", len(chunks))
	}
	if chunks[0].Text != "ab😀" || chunks[1].Text != "😀cd" {
		t.Fatalf("unexpected chunks: %#v", chunks)
	}
	if chunks[0].Page != 2 || chunks[1].Page != 2 {
		t.Fatalf("expected page number to be retained: %#v", chunks)
	}
}

func TestExtractPDFChunks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample.pdf")
	if err := os.WriteFile(path, minimalPDF("PDF indexing sample"), 0o600); err != nil {
		t.Fatal(err)
	}

	chunks, err := extractChunks(path, 100, 10)
	if err != nil {
		t.Fatalf("extract PDF chunks: %v", err)
	}
	if len(chunks) != 1 {
		t.Fatalf("got %d chunks, want 1", len(chunks))
	}
	if !strings.Contains(chunks[0].Text, "PDF indexing sample") {
		t.Fatalf("extracted text does not contain sample content: %q", chunks[0].Text)
	}
	if chunks[0].Page != 1 {
		t.Fatalf("got page %d, want 1", chunks[0].Page)
	}
}

func minimalPDF(text string) []byte {
	stream := fmt.Sprintf("BT /F1 12 Tf 10 100 Td (%s) Tj ET\n", text)
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 144] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(stream), stream),
	}

	var document strings.Builder
	document.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects)+1)
	for i, object := range objects {
		offsets[i+1] = document.Len()
		fmt.Fprintf(&document, "%d 0 obj\n%s\nendobj\n", i+1, object)
	}
	xrefOffset := document.Len()
	fmt.Fprintf(&document, "xref\n0 %d\n", len(offsets))
	document.WriteString("0000000000 65535 f \n")
	for _, offset := range offsets[1:] {
		fmt.Fprintf(&document, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(
		&document,
		"trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n",
		len(offsets),
		xrefOffset,
	)
	return []byte(document.String())
}
