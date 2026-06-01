package storage

type Storage interface {
	Save(b []byte) error
	Load() ([]byte, error)
}
