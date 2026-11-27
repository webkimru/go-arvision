package main

import (
	"log"
	"runtime"

	"github.com/webkimru/go-web-starter/internal/app"
	"github.com/webkimru/go-web-starter/internal/app/config"
)

const appName = "GoWebStarter"

// Build metadata injected at compile time via -ldflags to identify the running binary in logs.
var (
	buildVersion = "N/A"
	buildDate    = "N/A"
	buildCommit  = "N/A"
)

func main() {
	log.Printf("******************************************")
	log.Printf("** %s%s%s built in %s", "\033[31m", appName, "\033[0m", runtime.Version())
	log.Printf("**----------------------------------------")
	log.Printf("** Running with %d Processors", runtime.NumCPU())
	log.Printf("** Running on %s", runtime.GOOS)
	log.Printf("** Build version: %s", buildVersion)
	log.Printf("** Build date: %s", buildDate)
	log.Printf("** Build commit: %s", buildCommit)
	log.Printf("******************************************")

	cfg, err := config.New()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}
	cfg.App.BuildName = appName
	cfg.App.BuildVersion = buildVersion
	cfg.App.BuildCommit = buildCommit
	cfg.App.BuildDate = buildDate

	app.Run(cfg)
}
