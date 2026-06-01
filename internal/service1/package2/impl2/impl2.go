package impl2

import (
	"fmt"

	"github.com/Ragontar/project_tmpl/internal/service1/config"
	"github.com/Ragontar/project_tmpl/internal/service1/package2"
)

type exapmleImpl2 struct {
	cfg *config.Config
}

func NewImpl2(cfg *config.Config) (package2.Iface1, error) {
	return &exapmleImpl2{
		cfg: cfg,
	}, nil
}

// Method1 implements [package1.Iface1].
func (e *exapmleImpl2) Method1() error {
	fmt.Println("i'm implementation 2")

	return nil
}

// Method2 implements [package1.Iface1].
func (e *exapmleImpl2) Method2() (string, error) {
	return "implementation 2", nil
}
