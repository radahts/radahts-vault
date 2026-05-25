package storage

// Backend définit l'abstraction du stockage cloud.
type Backend interface {
	Upload(name string, data []byte) error
	Download(name string) ([]byte, error)
	List() ([]FileInfo, error)
	Delete(name string) error
}

// FileInfo représente un fichier distant.
type FileInfo struct {
	Name string
	ID   string
	Size int64
}
