package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"slices"

	"github.com/briandowns/nelvana/cmd/nelvana-server/controllers"
	"github.com/briandowns/nelvana/config"
	"github.com/briandowns/nelvana/database"
	"go.uber.org/zap"
)

const usage = `version: %s, git: %s
Usage: %s [-vh]
Options:
	-h            help menu
	-v            show version
Examples:
	%[3]s -h
`

var (
	name    string
	version string
	gitSHA  string
)

func main() {
	signalsChan := make(chan os.Signal, 1)

	signal.Notify(signalsChan, os.Interrupt)
	go func() {
		for range signalsChan {
			signalsChan = nil
			os.Exit(1)
		}
	}()

	flag.Usage = func() {
		w := os.Stderr
		if slices.Contains(os.Args, "-h") {
			w = os.Stdout
		}
		_, _ = fmt.Fprintf(w, usage, version, gitSHA, name)
	}
	var vers bool
	flag.BoolVar(&vers, "v", false, "")
	flag.Parse()

	if vers {
		_, _ = fmt.Fprintf(os.Stdout, "version: %s - %s\n", version, gitSHA)
		return
	}

	rootCtx := context.Background()
	_ = rootCtx

	conf, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to load config: %v\n", err)
		return
	}

	logger, err := zap.NewProduction()
	if conf.LogLevel == "debug" {
		logger, err = zap.NewDevelopment()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	defer func() {
		if err := logger.Sync(); err != nil {
			fmt.Fprintln(os.Stderr, "error: failed to sync logger:", err)
		}
	}()

	logger.Info("config loaded successfully")

	logger.Info("connecting to database and running migrations")
	db, err := database.New(conf)
	if err != nil {
		logger.Error("err", zap.Error(err))
		return
	}

	opts := controllers.Opts{
		Logger: logger,
		DB:     db,
		Conf:   conf,
		Semver: version,
		GitSHA: gitSHA,
	}

	router, err := controllers.New(&opts)
	if err != nil {
		logger.Error("err", zap.Error(err))
		return
	}

	logger.Info("starting server")
	if err := http.ListenAndServe(":"+conf.HTTP.Port, router); err != nil {
		logger.Error("err", zap.Error(err))
	}
}
