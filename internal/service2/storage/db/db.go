package db

import (
	"github.com/Ragontar/project_tmpl/internal/service2/config"
	"github.com/Ragontar/project_tmpl/internal/service2/storage"
	"github.com/samber/do/v2"
)

type db struct {
	cfg *config.Config
}

func ResolveDBStorage(injector do.Injector) (storage.Storage, error) {
	cfg := do.MustInvoke[*config.Config](injector)

	return NewDBStorage(cfg)
}

func NewDBStorage(cfg *config.Config) (storage.Storage, error) {
	return &db{
		cfg: cfg,
	}, nil
}

// Load implements [storage.Storage].
func (d *db) Load() ([]byte, error) {
	panic("unimplemented")
}

// Save implements [storage.Storage].
func (d *db) Save(b []byte) error {
	panic("unimplemented")
}
