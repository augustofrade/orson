package filehttp

type FileServer struct {
	Port int
}

func NewFileServer(port int) *FileServer {
	return &FileServer{}
}
