package core

import (
	"runtime"
	"sync"
)

type TuneProfile struct {
	Kernel  string
	Workers int
}

var tuneOnce sync.Once
var tuneProfile TuneProfile

func Tune() TuneProfile {
	tuneOnce.Do(func() {
		workers := runtime.GOMAXPROCS(0)
		if workers < 1 {
			workers = 1
		}
		if workers > 8 {
			workers = 8
		}
		tuneProfile = TuneProfile{Kernel: Kernel(), Workers: workers}
	})
	return tuneProfile
}
