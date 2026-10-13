package main

import (
	"fmt"
	"os"

	"github.com/briandowns/nelvana/config"
	"github.com/briandowns/nelvana/database"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "error: missing argument")
		os.Exit(1)
	}

	config, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: loading configuration: %v\n", err)
		os.Exit(1)
	}

	db, err := database.New(config)
	if err != nil {
		return
	}

	key, err := db.SSHKeyByFingerprint(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: retrieving SSH key: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("restrict,pty,command=\"/usr/local/libexec/nelvana-exec %d %s\n", key.UserID, key.PublicKey)

	os.Exit(0)
}
