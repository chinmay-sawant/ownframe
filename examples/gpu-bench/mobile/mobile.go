// Package mobile is the Android entry for the gpu-bench example.
//
// Desktop builds use examples/gpu-bench. A phone build binds this package with
// ebitenmobile. Do not call ownframe.Run from this package.
package mobile

// Dummy exists so ebitenmobile bind will compile this package.
// The bind tool skips a package that exports nothing.
func Dummy() {}

func init() {
	if err := start(); err != nil {
		panic(err)
	}
}
