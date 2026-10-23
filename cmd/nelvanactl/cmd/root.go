// Package cmd implements the nelvanactl command line interface.
package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// Set at build time:
//
//	P=github.com/briandowns/nelvana/cmd/nelvanactl/cmd
//	go build -ldflags "-X $P.version=1.0.0 -X $P.gitSHA=$(git rev-parse --short HEAD)"
var (
	version = "dev"
	gitSHA  = "unknown"
)

const (
	defaultServer = "http://localhost:8080"

	envServer = "NELVANA_SERVER"
	envToken  = "NELVANA_TOKEN"
	envCACert = "NELVANA_CA_CERT"
)

// global holds the values of the persistent flags.
var global struct {
	server   string
	token    string
	caCert   string
	output   string
	insecure bool
	timeout  time.Duration
}

var rootCmd = &cobra.Command{
	Use:           "nelvanactl",
	Short:         "Command line client for the nelvana API",
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
		return resolveConfig(cmd)
	},
}

// bodyOpts adds --set and --file to a command so any request body can be
// built without the CLI having to know every field of the resource.
type bodyOpts struct {
	sets []string
	file string
}

func (b *bodyOpts) register(cmd *cobra.Command) {
	cmd.Flags().StringArrayVar(&b.sets, "set", nil,
		"field=value (string) or field:=json (bool, number, ...); repeatable")
	cmd.Flags().StringVarP(&b.file, "file", "f", "",
		"read the JSON body from a file, or - for stdin")
}

// build merges the file body with any --set values. --set wins.
func (b *bodyOpts) build() (map[string]any, error) {
	body := map[string]any{}

	if b.file != "" {
		var (
			data []byte
			err  error
		)
		if b.file == "-" {
			data, err = io.ReadAll(os.Stdin)
		} else {
			data, err = os.ReadFile(b.file)
		}
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(data, &body); err != nil {
			return nil, fmt.Errorf("parsing body: %w", err)
		}
	}

	for _, kv := range b.sets {
		k, v, err := parseSet(kv)
		if err != nil {
			return nil, err
		}
		body[k] = v
	}

	return body, nil
}

// parseSet understands key=value and key:=json.
func parseSet(kv string) (string, any, error) {
	i := strings.Index(kv, "=")
	if i < 1 {
		return "", nil, fmt.Errorf("invalid --set %q: want field=value", kv)
	}

	if kv[i-1] != ':' {
		return kv[:i], kv[i+1:], nil
	}

	if i < 2 {
		return "", nil, fmt.Errorf("invalid --set %q", kv)
	}

	var v any
	if err := json.Unmarshal([]byte(kv[i+1:]), &v); err != nil {
		return "", nil, fmt.Errorf("invalid JSON in --set %q: %w", kv, err)
	}

	return kv[:i-1], v, nil
}

var errEmptyBody = errors.New("nothing to send: use --set or --file")

func init() {
	pf := rootCmd.PersistentFlags()
	pf.StringVarP(&global.server, "server", "s", "",
		"API server URL (env "+envServer+")")
	pf.StringVarP(&global.token, "token", "t", "",
		"API token (env "+envToken+")")
	pf.StringVar(&global.caCert, "ca-cert", "",
		"CA certificate (PEM) to trust (env "+envCACert+")")
	pf.BoolVarP(&global.insecure, "insecure", "k", false,
		"skip TLS certificate verification")
	pf.StringVarP(&global.output, "output", "o", "table",
		"output format: table or json")
	pf.DurationVar(&global.timeout, "timeout", 30*time.Second,
		"request timeout")
}

// Execute runs the root command and exits non-zero on failure.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
