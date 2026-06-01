package usecasesset1

import (
	"fmt"

	"github.com/Ragontar/project_tmpl/internal/service2/cases"
	"github.com/Ragontar/project_tmpl/internal/service2/config"
	"github.com/Ragontar/project_tmpl/internal/service2/storage"
	do "github.com/samber/do/v2"
)

type ucSet1 struct {
	cfg *config.Config
	st  storage.Storage
}

func ResolveExampleUsecasesSet1(injector do.Injector) (cases.ExampleUsecasesSet1, error) {
	cfg := do.MustInvokeAs[*config.Config](injector)
	st := do.MustInvokeAs[storage.Storage](injector)

	return NewExampleUsecasesSet1(cfg, st)
}

func NewExampleUsecasesSet1(cfg *config.Config, st storage.Storage) (cases.ExampleUsecasesSet1, error) {
	return &ucSet1{
		cfg: cfg,
		st:  st,
	}, nil
}

// MethodInSet1 implements [cases.ExampleUsecasesSet1].
func (u *ucSet1) MethodInSet1() error {
	line := "i'm MethodInSet1 from ucSet1 implementation"
	fmt.Println(line)

	return u.st.Save([]byte(line))
}
