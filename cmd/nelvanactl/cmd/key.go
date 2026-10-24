package cmd

import (
	"net/http"
	"os"
	"strings"

	"github.com/spf13/cobra"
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
	var fingerprint string
	var keyPath string

	cmd := &cobra.Command{
		Use:     "add",
		Aliases: []string{"create"},
		Short:   "Register an SSH public key",
		Long:    `Register an SSH public key.`,
		Example: `  nelvanactl key add --path ~/.ssh/id_ed25519.pub --fingerprint SHA256:...`,
		Args:    cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			b, err := os.ReadFile(keyPath)
			if err != nil {
				return err
			}

			c, err := newClient(true)
			if err != nil {
				return err
			}

			kar := keyAddReq{
				PublicKey:   strings.TrimSpace(string(b)),
				Fingerprint: fingerprint,
			}
			if _, err := c.do(http.MethodPost, keyRes.path, &kar); err != nil {
				return err
			}

			return nil
		},
	}

	f := cmd.Flags()
	f.StringVarP(&fingerprint, "fingerprint", "f", "", "key fingerprint (SHA256)")
	f.StringVarP(&keyPath, "path", "p", "", "public key path")
	_ = cmd.MarkFlagRequired("fingerprint")
	_ = cmd.MarkFlagRequired("path")

	return cmd
}

func init() {
	cmd := keyRes.command()
	cmd.AddCommand(keyAddCmd())
	rootCmd.AddCommand(cmd)
}
