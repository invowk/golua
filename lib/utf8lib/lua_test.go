package utf8lib_test

import (
	"testing"

	"github.com/invowk/golua/lib"
	"github.com/invowk/golua/luatesting"
)

func TestUtf8Lib(t *testing.T) {
	luatesting.RunLuaTestsInDir(t, "lua", lib.LoadAll)
}
