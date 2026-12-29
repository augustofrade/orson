package store

import (
	"crypto/rand"
	"encoding/hex"
	"path/filepath"
)

const (
	FileKind = "file"
	DirKind  = "dir"
	TextKind = "text"
)

/*
 */
type File struct {
	Size int64 `json:"size"`
	// Name of the file + directories it is in relative to BasePath
	//
	// my-notes/note.txt
	//
	// file.txt
	RelativePath string `json:"relativePath,omitempty"`
	// Actual path of the file
	//
	// /home/user/Documents
	BasePath string `json:"-"`
}

func (f *File) FullPath() string {
	return filepath.Join(f.BasePath, f.RelativePath)
}

func (f *File) Name() string {
	return filepath.Base(f.RelativePath)
}

type Store struct {
	Text  string
	files map[string]*File
}

func NewStore() *Store {
	return &Store{
		files: map[string]*File{},
	}
}

// Adds files to the store and assigns ids for them
func (s *Store) AddFiles(files []*File) {
	for _, f := range files {
		s.files[newHashId()] = f
	}
}

func (s *Store) Files() map[string]*File {
	return s.files
}

func (s *Store) File(key string) (*File, bool) {
	f, ok := s.files[key]
	return f, ok
}

func newHashId() string {
	token := make([]byte, 8)
	rand.Read(token)

	return hex.EncodeToString(token)
}
