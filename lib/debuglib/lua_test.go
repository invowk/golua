package debuglib_test

import (
	"testing"

	"github.com/invowk/golua/lib"
	"github.com/invowk/golua/luatesting"
)

func TestDebugLib(t *testing.T) {
	luatesting.RunLuaTestsInDir(t, "lua", lib.LoadAll)
}
