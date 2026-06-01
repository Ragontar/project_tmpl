package impl1

import (
	"fmt"

	"github.com/Ragontar/project_tmpl/internal/service1/config"
	"github.com/Ragontar/project_tmpl/internal/service1/package1"
)

type exapmleImpl1 struct {
	cfg *config.Config
}

func NewImpl1(cfg *config.Config) (package1.Iface1, error) {
	return &exapmleImpl1{
		cfg: cfg,
	}, nil
}

// Method1 implements [package1.Iface1].
func (e *exapmleImpl1) Method1() error {
	fmt.Println("i'm implementation 1")

	return nil
}

// Method2 implements [package1.Iface1].
func (e *exapmleImpl1) Method2() (string, error) {
	return "implementation 1", nil
}
