package main

import "runtime"

const (
	minimumGoMaxProcs = 8
	maximumGoMaxProcs = 16
)

func quirkGomaxprocs() {
	gmp := runtime.GOMAXPROCS(0)
	if gmp < minimumGoMaxProcs {
		runtime.GOMAXPROCS(minimumGoMaxProcs)
	} else if gmp > maximumGoMaxProcs {
		runtime.GOMAXPROCS(maximumGoMaxProcs)
	}
}
