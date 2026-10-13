package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"strconv"

	"github.com/briandowns/nelvana/config"
	"github.com/briandowns/nelvana/database"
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
		fmt.Fprintf(w, usage, version, gitSHA, name)
	}
	var vers bool
	flag.BoolVar(&vers, "v", false, "")
	flag.Parse()

	if vers {
		fmt.Printf("version: %s - %s\n", version, gitSHA)
		return
	}

	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "error: user id required")
		os.Exit(1)
	}

	config, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to load config: %v\n", err)
		os.Exit(1)
	}

	db, err := database.New(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to initialize database: %v\n", err)
		os.Exit(1)
	}

	id, err := strconv.ParseUint(os.Args[1], 10, 64)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error: ", err)
		os.Exit(1)
	}

	container, err := db.ContainerByUserID(uint(id))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to get container for user id %d: %v\n", id, err)
		os.Exit(1)
	}

	args := []string{
		"/usr/local/bin/sudo", "/usr/local/bin/podman", "run",
		"--rm", "--interactive", "--tty",
		//"--name", container->name, // this will be necessary when reattach is implemented
		container.Image, "/bin/sh",
	}

	cmd := exec.Command("/usr/local/bin/sudo", args...)
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to run container: %v\n", err)
	}

	os.Exit(0)
}
