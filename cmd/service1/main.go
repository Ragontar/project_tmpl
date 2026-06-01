package main

import (
	"github.com/Ragontar/project_tmpl/internal/service1/config"
	p1impl2 "github.com/Ragontar/project_tmpl/internal/service1/package1/impl2"
	p2impl1 "github.com/Ragontar/project_tmpl/internal/service1/package2/impl1"
)

func main() {
	cfg := &config.Config{}

	package1Dep, err := p1impl2.NewImpl2(cfg)
	if err != nil {
		panic(err)
	}

	package2Dep, err := p2impl1.NewImpl1(cfg)
	if err != nil {
		panic(err)
	}

	// todo inject as dependency, use, etc

	package1Dep.Method1()
	package2Dep.Method1()
}
