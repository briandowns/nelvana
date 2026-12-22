package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/briandowns/nelvana/config"
	"github.com/briandowns/nelvana/database"
)

// validFingerprint checks if the provided fingerprint is valid. It must start
// with "SHA256:" and be followed by a base64-encoded string.
func validFingerprint(fp string) bool {
	rest, ok := strings.CutPrefix(fp, "SHA256:")
	if !ok || len(fp) > 64 || rest == "" {
		return false
	}

	for _, c := range rest {
		if !(c >= 'a' && c <= 'z' ||
			c >= 'A' && c <= 'Z' ||
			c >= '0' && c <= '9' ||
			c == '+' || c == '/') {
			return false
		}
	}

	return true
}

// validKeyType checks if the provided key type is valid. It must start with
// "ssh-", "ecdsa-", or "sk-".
func validKeyType(k string) bool {
	return strings.HasPrefix(k, "ssh-") ||
		strings.HasPrefix(k, "ecdsa-") ||
		strings.HasPrefix(k, "sk-")
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "error: missing argument")
		os.Exit(1)
	}

	fingerprint := os.Args[1]

	if !validFingerprint(fingerprint) {
		fmt.Fprintln(os.Stderr, "error: invalid fingerprint")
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

	key, err := db.SSHKeyByFingerprint(fingerprint)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: retrieving SSH key: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("restrict,pty,command=\"/usr/local/libexec/nelvana-exec %d\" %s\n", key.ID, key.PublicKey)

	os.Exit(0)
}
