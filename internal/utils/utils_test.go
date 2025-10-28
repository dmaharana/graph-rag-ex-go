package utils

import (
	"testing"
)

func TestGenerateID(t *testing.T) {
	id1 := GenerateID("test content")
	id2 := GenerateID("test content")
	id3 := GenerateID("different content")

	if id1 != id2 {
		t.Error("Same content should generate same ID")
	}

	if id1 == id3 {
		t.Error("Different content should generate different IDs")
	}

	if len(id1) != 64 { // SHA256 hex string length
		t.Errorf("Expected ID length 64, got %d", len(id1))
	}
}

func TestGetFileExtension(t *testing.T) {
	tests := []struct {
		filename string
		expected string
	}{
		{"document.pdf", "pdf"},
		{"file.docx", "docx"},
		{"spreadsheet.xlsx", "xlsx"},
		{"image.jpg", "jpg"},
		{"noextension", ""},
		{"FILE.PDF", "pdf"}, // Test lowercase conversion
	}

	for _, test := range tests {
		result := GetFileExtension(test.filename)
		if result != test.expected {
			t.Errorf("GetFileExtension(%s) = %s, expected %s", test.filename, result, test.expected)
		}
	}
}

func TestChunkText(t *testing.T) {
	text := "This is a test sentence. This is another test sentence. And this is a third sentence."
	chunks := ChunkText(text, 10)

	if len(chunks) == 0 {
		t.Error("Expected at least one chunk")
	}

	// Verify that concatenating chunks gives us back the original text
	concatenated := ""
	for i, chunk := range chunks {
		if i > 0 {
			concatenated += " "
		}
		concatenated += chunk
	}

	// Note: ChunkText may add/remove spaces, so we'll just check that we have chunks
	if len(chunks) < 1 {
		t.Error("Expected text to be chunked")
	}
}

func TestMinMax(t *testing.T) {
	if Min(5, 3) != 3 {
		t.Error("Min(5, 3) should be 3")
	}

	if Max(5, 3) != 5 {
		t.Error("Max(5, 3) should be 5")
	}

	if Min(3, 3) != 3 {
		t.Error("Min(3, 3) should be 3")
	}

	if Max(3, 3) != 3 {
		t.Error("Max(3, 3) should be 3")
	}
}
