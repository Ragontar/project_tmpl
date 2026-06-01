package file

import (
	"github.com/Ragontar/project_tmpl/internal/service2/config"
	"github.com/Ragontar/project_tmpl/internal/service2/storage"
	"github.com/samber/do/v2"
)

type f struct {
	cfg *config.Config
}

func ResolveFileStorage(injector do.Injector) (storage.Storage, error) {
	cfg := do.MustInvoke[*config.Config](injector)

	return NewFileStorage(cfg)
}

func NewFileStorage(cfg *config.Config) (storage.Storage, error) {
	return &f{
		cfg: cfg,
	}, nil
}

// Load implements [storage.Storage].
func (d *f) Load() ([]byte, error) {
	panic("unimplemented")
}

// Save implements [storage.Storage].
func (d *f) Save(b []byte) error {
	panic("unimplemented")
}
