package cmd

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh"
)

// The key endpoints are addressed by numeric ID and the API has no
// collection endpoint for keys.
var keyRes = resource{
	name:    "key",
	aliases: []string{"keys"},
	ident:   "id",
	nameKey: "id",
	path:    basePath + "/key",
	cols:    []string{"id", "fingerprint", "user_id", "public_key"},
	noList:  true,
	noAdd:   true,
}

// keyAddReq mirrors database.SSHKey. Adjust the json tags here if the
// model uses different ones.
type keyAddReq struct {
	PublicKey   string `json:"public_key"`
	Fingerprint string `json:"fingerprint"`
}

func keyAddCmd() *cobra.Command {
	var file, pub string

	cmd := &cobra.Command{
		Use:     "add",
		Aliases: []string{"create"},
		Short:   "Register an SSH public key",
		Long: `Register an SSH public key. The SHA256 fingerprint is
computed locally from the key.`,
		Example: `  nelvanactl key add --file ~/.ssh/id_ed25519.pub
  nelvanactl key add --public-key "ssh-ed25519 AAAA... me@host"`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			switch {
			case file != "" && pub != "":
				return errors.New("use only one of --file, --public-key")
			case file == "" && pub == "":
				return errors.New("one of --file, --public-key is required")
			case file != "":
				b, err := os.ReadFile(file)
				if err != nil {
					return err
				}
				pub = string(b)
			}

			pub = strings.TrimSpace(pub)

			k, _, _, _, err := ssh.ParseAuthorizedKey([]byte(pub))
			if err != nil {
				return fmt.Errorf("invalid public key: %w", err)
			}

			c, err := newClient(true)
			if err != nil {
				return err
			}

			data, err := c.do(http.MethodPost, keyRes.path, &keyAddReq{
				PublicKey:   pub,
				Fingerprint: ssh.FingerprintSHA256(k),
			})
			if err != nil {
				return err
			}

			return printResponse(data, keyRes.cols...)
		},
	}

	f := cmd.Flags()
	f.StringVarP(&file, "file", "f", "", "path to a .pub file")
	f.StringVar(&pub, "public-key", "", "public key in authorized_keys format")

	return cmd
}

func init() {
	cmd := keyRes.command()
	cmd.AddCommand(keyAddCmd())
	rootCmd.AddCommand(cmd)
}
