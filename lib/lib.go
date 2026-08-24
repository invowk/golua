package lib

import (
	"github.com/invowk/golua/lib/base"
	"github.com/invowk/golua/lib/coroutine"
	"github.com/invowk/golua/lib/debuglib"
	"github.com/invowk/golua/lib/golib"
	"github.com/invowk/golua/lib/iolib"
	"github.com/invowk/golua/lib/mathlib"
	"github.com/invowk/golua/lib/oslib"
	"github.com/invowk/golua/lib/packagelib"
	"github.com/invowk/golua/lib/runtimelib"
	"github.com/invowk/golua/lib/stringlib"
	"github.com/invowk/golua/lib/tablelib"
	"github.com/invowk/golua/lib/utf8lib"
	rt "github.com/invowk/golua/runtime"
)

func LoadLibs(r *rt.Runtime, loaders ...packagelib.Loader) func() {
	var cleanups []func()
	for _, loader := range loaders {
		cleanup := loader.Run(r)
		if cleanup != nil {
			cleanups = append(cleanups, cleanup)
		}
	}
	return func() {
		for i := len(cleanups) - 1; i >= 0; i-- {
			cleanups[i]()
		}
	}
}

func LoadAll(r *rt.Runtime) func() {
	return LoadLibs(
		r,
		base.LibLoader,
		packagelib.LibLoader,
		coroutine.LibLoader,
		stringlib.LibLoader,
		tablelib.LibLoader,
		mathlib.LibLoader,
		iolib.LibLoader,
		utf8lib.LibLoader,
		oslib.LibLoader,
		debuglib.LibLoader,
		golib.LibLoader,
		runtimelib.LibLoader,
	)
}
