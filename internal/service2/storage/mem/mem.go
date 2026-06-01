package mem

import (
	"github.com/Ragontar/project_tmpl/internal/service2/config"
	"github.com/Ragontar/project_tmpl/internal/service2/storage"
	"github.com/samber/do/v2"
)

type m struct {
	cfg *config.Config
}

func ResolveMemStorage(injector do.Injector) (storage.Storage, error) {
	cfg := do.MustInvoke[*config.Config](injector)

	return NewMemStorage(cfg)
}

func NewMemStorage(cfg *config.Config) (storage.Storage, error) {
	return &m{
		cfg: cfg,
	}, nil
}

// Load implements [storage.Storage].
func (d *m) Load() ([]byte, error) {
	panic("unimplemented")
}

// Save implements [storage.Storage].
func (d *m) Save(b []byte) error {
	panic("unimplemented")
}
