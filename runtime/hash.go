package runtime

import "hash/maphash"

// Previous versions obtained hash functions from the Go runtime via
// //go:linkname (first runtime.int64Hash/runtime.efaceHash, then their
// memhash64/nilinterhash fallbacks). Go 1.27 removed those symbols from the
// linkname allowlist, so linking fails for any program depending on them.
//
// hash/maphash.Comparable (Go 1.24+) is the supported public API for the same
// runtime hashing machinery: it hashes any comparable value with quality
// equivalent to the runtime's own map hash, and panics on unhashable values,
// matching the previous nilinterhash behaviour.
//
// Callers always passed a zero seed; a per-process random seed is used instead,
// which additionally provides hash-flooding resistance.

var hashSeed = maphash.MakeSeed()

func goRuntimeInt64Hash(i uint64, seed uintptr) uintptr {
	_ = seed // retained for call-site compatibility; always 0
	return uintptr(maphash.Comparable(hashSeed, i))
}

func goRuntimeEfaceHash(i interface{}, seed uintptr) uintptr {
	_ = seed // retained for call-site compatibility; always 0
	return uintptr(maphash.Comparable(hashSeed, i))
}
