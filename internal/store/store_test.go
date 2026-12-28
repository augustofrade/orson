package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewHashId(t *testing.T) {
	id := newHashId()

	expected := 16

	if len(id) != expected {
		t.Errorf("Expected token with length of %d, got of %d", expected, len(id))
	}
}

func TestAddFile(t *testing.T) {
	s := NewStore()

	tempDir := filepath.Join(os.TempDir(), "files_test")
	f1 := filepath.Join(tempDir, "file_1")
	mkdir(tempDir, []string{"file_1"})

	files, err := Files(f1)
	os.RemoveAll(tempDir)
	if err != nil {
		t.Error(err)
	}

	s.AddFiles(files)
	if len(s.Files()) == 0 {
		t.Error("No files added in store.files property")
	}
}
