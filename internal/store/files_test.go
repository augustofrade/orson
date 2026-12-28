package store

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestFiles(t *testing.T) {
	tempDir := filepath.Join(os.TempDir(), "files_test")

	f1 := filepath.Join(tempDir, "file_1")
	mkdir(tempDir, []string{"file_1"})

	sd := filepath.Join(tempDir, "subdir")
	mkdir(sd, []string{"file_2", "file_3"})

	files, err := Files(f1, sd)
	os.RemoveAll(tempDir)

	if err != nil {
		t.Error(err)
	}

	valid := []string{
		"file_1",
		filepath.Join("subdir", "file_2"),
		filepath.Join("subdir", "file_3"),
	}

	if len(files) != len(valid) {
		t.Errorf("Expected %d files, found %d", len(valid), len(files))
	}

	for _, v := range files {
		if !slices.Contains(valid, v.RelativePath) {
			t.Errorf("Expected '%s' path in results list", v.RelativePath)
		}
	}
}

func mkdir(path string, files []string) {
	os.Mkdir(path, 0755)
	for _, f := range files {
		os.WriteFile(filepath.Join(path, f), nil, 0755)
	}
}
