package cmd

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

// fileConfig is persisted by the configure command.
type fileConfig struct {
	Server string `json:"server,omitempty"`
	Token  string `json:"token,omitempty"`
	CACert string `json:"ca_cert,omitempty"`
}

func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, "nelvana", "config.json"), nil
}

// loadFileConfig returns an empty config if the file does not exist.
func loadFileConfig() (fileConfig, error) {
	var fc fileConfig

	path, err := configPath()
	if err != nil {
		return fc, nil
	}

	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return fc, nil
	}
	if err != nil {
		return fc, err
	}

	if err := json.Unmarshal(b, &fc); err != nil {
		return fc, fmt.Errorf("parsing %s: %w", path, err)
	}

	return fc, nil
}

func saveFileConfig(fc fileConfig) (string, error) {
	path, err := configPath()
	if err != nil {
		return "", err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}

	b, err := json.MarshalIndent(fc, "", "  ")
	if err != nil {
		return "", err
	}

	// the file holds a token, keep it private
	return path, os.WriteFile(path, append(b, '\n'), 0o600)
}

// resolveFlag applies precedence: flag, environment, config file, default.
func resolveFlag(cmd *cobra.Command, flag string, dst *string, env, file, def string) {
	if cmd.Flags().Changed(flag) {
		return
	}

	switch {
	case os.Getenv(env) != "":
		*dst = os.Getenv(env)
	case file != "":
		*dst = file
	default:
		*dst = def
	}
}

func resolveConfig(cmd *cobra.Command) error {
	fc, err := loadFileConfig()
	if err != nil {
		return err
	}

	resolveFlag(cmd, "server", &global.server,
		envServer, fc.Server, defaultServer)
	resolveFlag(cmd, "token", &global.token, envToken, fc.Token, "")
	resolveFlag(cmd, "ca-cert", &global.caCert, envCACert, fc.CACert, "")

	switch global.output {
	case "table", "json":
	default:
		return fmt.Errorf("invalid --output %q (table or json)",
			global.output)
	}

	return nil
}

func init() {
	var (
		server, token, caCert string
		show                  bool
	)

	cmd := &cobra.Command{
		Use:   "configure",
		Short: "Save server URL and token to the config file",
		Long: `Save connection settings so they do not need to be passed
to every command. The file is written with mode 0600.

Use --token - to read the token from stdin.`,
		Example: `  nelvanactl configure --server https://nelvana.example.com
  echo "$TOKEN" | nelvanactl configure --token -`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			fc, err := loadFileConfig()
			if err != nil {
				return err
			}

			if show {
				path, _ := configPath()
				fmt.Printf("file:   %s\n", path)
				fmt.Printf("server: %s\n", fc.Server)
				fmt.Printf("token:  %s\n", mask(fc.Token))
				fmt.Printf("ca:     %s\n", fc.CACert)
				return nil
			}

			if server != "" {
				fc.Server = strings.TrimRight(server, "/")
			}
			if caCert != "" {
				fc.CACert = caCert
			}
			if token == "-" {
				line, err := bufio.NewReader(os.Stdin).ReadString('\n')
				if err != nil && line == "" {
					return fmt.Errorf("reading token: %w", err)
				}
				token = strings.TrimSpace(line)
			}
			if token != "" {
				fc.Token = token
			}

			path, err := saveFileConfig(fc)
			if err != nil {
				return err
			}

			fmt.Println("saved", path)
			return nil
		},
	}

	f := cmd.Flags()
	f.StringVar(&server, "server", "", "API server URL")
	f.StringVar(&token, "token", "", "API token, or - for stdin")
	f.StringVar(&caCert, "ca-cert", "", "CA certificate (PEM) to trust")
	f.BoolVar(&show, "show", false, "print the saved config")

	rootCmd.AddCommand(cmd)
}

// mask hides all but the last four characters of a secret.
func mask(s string) string {
	if len(s) <= 4 {
		return strings.Repeat("*", len(s))
	}
	return strings.Repeat("*", len(s)-4) + s[len(s)-4:]
}
