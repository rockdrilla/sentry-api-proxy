package main

import (
	"log"
)

const (
	appName    = "sentry-api-proxy"
	appVersion = "0.0.1"

	httpAgent = appName + "/" + appVersion
)

func main() {
	log.SetFlags(log.Flags() | log.Lmicroseconds)
	log.Printf("%s: starting\n", appName)

	quirkGomaxprocs()
	flagsToConfig()

	initTokenProvider()
	initHttpClient()
	s := initHttpServer()
	log.Fatal(s.ListenAndServe())
}
