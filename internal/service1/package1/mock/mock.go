package mock

import (
	"fmt"

	"github.com/Ragontar/project_tmpl/internal/service1/config"
	"github.com/Ragontar/project_tmpl/internal/service1/package1"
)

type exapmleMock struct {
	cfg *config.Config
}

func NewMock(cfg *config.Config) (package1.Iface1, error) {
	return &exapmleMock{
		cfg: cfg,
	}, nil
}

// Method1 implements [package1.Iface1].
func (e *exapmleMock) Method1() error {
	fmt.Println("i'm mock")

	return nil
}

// Method2 implements [package1.Iface1].
func (e *exapmleMock) Method2() (string, error) {
	return "mock", nil
}
