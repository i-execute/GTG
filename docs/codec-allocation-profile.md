# Typed codec borrowed allocation profile

This is the pre-optimization profile for the four retained hot fixtures. It was collected on Linux amd64 with Go 1.27.4 using `go test -run='^$' -bench='BenchmarkCodecBorrowed$' -benchtime=3s -memprofile`, followed by `go tool pprof` for `alloc_objects` and `alloc_space`, plus `go test -gcflags=-m` on `telegram/tltyped`.

| Fixture | Bytes/op | Allocs/op |
| --- | ---: | ---: |
| Message | 448 | 3 |
| Updates | 152 | 4 |
| updates.difference | 288 | 7 |
| messages history | 192 | 5 |

`alloc_objects` attributes 71.48% of sampled objects to `reflect.MakeSlice`. The remaining dominant object constructors are generated registry factories for Message, Updates, updates.difference, messages history, updates.state, and peerUser. `alloc_space` attributes 36.36% of bytes to `reflect.MakeSlice`; generated factory results account for most of the remainder.

Escape analysis identifies reflected scalar boxing, reflected fixed arrays, `reflect.MakeSlice`, pointer construction for optional fields, and factory-returned boxed values on the borrowed decode path. Borrowed byte and string slices themselves do not copy input bytes. The next implementation replaces the reflective factory and vector path for hot values with caller-owned decode targets and reusable vector storage.
