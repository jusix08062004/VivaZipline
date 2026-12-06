package main

import (
	"log"
	"runtime"

	"github.com/vivaui/viva/app"
)

func init() {
	if runtime.GOOS == "darwin" {
		runtime.LockOSThread()
	}
}

func main() {
	site := NewSiteModel()
	if err := app.Run(NewSiteConfig(site)); err != nil {
		log.Fatal(err)
	}
}
