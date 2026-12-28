package store

import (
	"io/fs"
	"os"
	"path/filepath"
)

// Return *store.File objects for the provided paths
//
// If a path is of a directory, its tree is walked and each file is read.
// Therefore, this function returns only file information.
//
// store.Files("file_1.txt", "subdir") returns *store.File objects with the following as RelativePath:
//
// file_1.txt
//
// subdir/file_2.txt
//
// subdir/file_3.txt
func Files(paths ...string) ([]*File, error) {
	files := []*File{}

	for _, p := range paths {
		abs, err := filepath.Abs(p)
		if err != nil {
			return nil, err
		}

		stat, err := os.Stat(p)
		if err != nil {
			return nil, err
		}

		basePath := filepath.Dir(abs)

		if !stat.IsDir() {
			files = append(files, &File{
				Size:         stat.Size(),
				RelativePath: filepath.Base(abs),
				BasePath:     basePath,
			})
			continue
		}

		err = filepath.WalkDir(abs, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			relPath, err := filepath.Rel(basePath, path)
			if err != nil {
				return err
			}

			info, _ := d.Info()
			if info.IsDir() {
				return nil
			}

			files = append(files, &File{
				Size:         info.Size(),
				RelativePath: relPath,
				BasePath:     basePath,
			})

			return nil
		})

		if err != nil {
			return nil, err
		}
	}

	return files, nil
}
