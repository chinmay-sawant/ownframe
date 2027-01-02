package source

import "hash/maphash"

// hashSeed is drawn once per process, so every hash of one source agrees
// within a run and none is meaningful outside it.
//
//nolint:gochecknoglobals // reason: one process-wide seed keeps hashes from different pages and passes comparable.
var hashSeed = maphash.MakeSeed()

// Hash identifies an executed page source. The navigation history, the form
// sync, and the draw key share it, so one value computed for a body serves all
// of them. It reads the source in words instead of byte by byte, because a
// changed frame hashes the whole page. It allocates nothing.
func Hash(s string) uint64 { return maphash.String(hashSeed, s) }
