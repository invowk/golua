//go:build !noquotas
// +build !noquotas

package runtimelib_test

import (
	"testing"

	"github.com/invowk/golua/lib"
	"github.com/invowk/golua/luatesting"
)

func TestRuntimeLib(t *testing.T) {
	luatesting.RunLuaTestsInDir(t, "lua", lib.LoadAll)
}
