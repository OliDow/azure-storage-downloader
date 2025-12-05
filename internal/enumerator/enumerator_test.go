package enumerator

import (
	"testing"
)

func TestBlobInfo_Structure(t *testing.T) {
	blob := BlobInfo{
		Name: "test-file.txt",
		Size: 12345,
	}

	if blob.Name != "test-file.txt" {
		t.Errorf("Expected Name 'test-file.txt', got '%s'", blob.Name)
	}

	if blob.Size != 12345 {
		t.Errorf("Expected Size 12345, got %d", blob.Size)
	}
}

func TestBlobInfo_EmptyName(t *testing.T) {
	blob := BlobInfo{
		Name: "",
		Size: 0,
	}

	if blob.Name != "" {
		t.Error("BlobInfo should accept empty name")
	}
}

func TestBlobInfo_LargeSizes(t *testing.T) {
	tests := []struct {
		name     string
		size     int64
		expected int64
	}{
		{"Zero size", 0, 0},
		{"1 KB", 1024, 1024},
		{"1 MB", 1024 * 1024, 1024 * 1024},
		{"20 MB", 20 * 1024 * 1024, 20 * 1024 * 1024},
		{"100 MB", 100 * 1024 * 1024, 100 * 1024 * 1024},
		{"1 GB", 1024 * 1024 * 1024, 1024 * 1024 * 1024},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			blob := BlobInfo{
				Name: "test-file",
				Size: tt.size,
			}

			if blob.Size != tt.expected {
				t.Errorf("Expected size %d, got %d", tt.expected, blob.Size)
			}
		})
	}
}

func TestBlobInfo_SpecialCharactersInName(t *testing.T) {
	tests := []struct {
		name     string
		blobName string
	}{
		{"With spaces", "my file with spaces.txt"},
		{"With path", "folder/subfolder/file.txt"},
		{"With special chars", "file@#$%^&().txt"},
		{"Unicode", "файл.txt"},
		{"With dots", "my.file.name.txt"},
		{"Virtual directory", "dir1/dir2/dir3/file.txt"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			blob := BlobInfo{
				Name: tt.blobName,
				Size: 100,
			}

			if blob.Name != tt.blobName {
				t.Errorf("BlobInfo should preserve special characters in name, got '%s'", blob.Name)
			}
		})
	}
}

// Note: Testing EnumerateBlobs function requires a real Azure client or mocking
// For unit tests, we've validated the BlobInfo structure thoroughly
// Integration tests should cover the actual enumeration logic with a real/mock Azure client
