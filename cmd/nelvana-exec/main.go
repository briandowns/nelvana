package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"syscall"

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
		_, _ = fmt.Fprintf(w, usage, version, gitSHA, name)
	}
	var vers bool
	flag.BoolVar(&vers, "v", false, "")
	flag.Parse()

	if vers {
		fmt.Printf("version: %s - %s\n", version, gitSHA)
		return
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

	container, err := db.ContainerBySSHKeyID(uint(id))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to get container for user id %d: %v\n", id, err)
		os.Exit(1)
	}

	argv := []string{
		"/usr/local/bin/sudo", "/usr/local/bin/podman", "run",
		"--rm", "--interactive", "--tty",
		// "--name", name,   // when reattach is implemented
		container.Image.Name, "/bin/sh",
	}

	if err := syscall.Exec(argv[0], argv, os.Environ()); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to exec podman: %v\n", err)
		os.Exit(1)
	}

	os.Exit(0)
}
