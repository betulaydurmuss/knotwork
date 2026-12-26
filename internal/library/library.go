// Package library holds patterns that were checked, with their tests.
package library

import (
	_ "embed"
	"slices"
	"sync"

	"github.com/betulaydurmuss/knotwork/internal/suite"
)

//go:embed library.json
var data []byte

// All returns the patterns. They are written as tests, which are run with
// the tests of this package.
var All = sync.OnceValue(func() []suite.Test {
	f, err := suite.Read(data)
	if err != nil {
		panic(err)
	}
	return f.Tests
})

// Find returns the pattern with a name.
func Find(name string) (suite.Test, bool) {
	i := slices.IndexFunc(All(), func(t suite.Test) bool { return t.Name == name })
	if i < 0 {
		return suite.Test{}, false
	}
	return All()[i], true
}
