package mem

import "github.com/samber/do/v2"

func RegisterServices() func(do.Injector) {
	return do.Package(
		do.Lazy(ResolveMemStorage),
	)
}
