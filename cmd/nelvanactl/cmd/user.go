package cmd

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/spf13/cobra"
)

var userRes = resource{
	name:     "user",
	aliases:  []string{"users"},
	ident:    "username",
	nameKey:  "username",
	path:     basePath + "/user",
	listPath: basePath + "/users",
	cols:     []string{"id", "username", "email", "role", "status"},
	noAdd:    true,
}

// userAddReq mirrors the server's request type.
type userAddReq struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	Status   string `json:"status,omitempty"`
	Token    string `json:"token"`
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil
}

func userAddCmd() *cobra.Command {
	var role, status, token string

	cmd := &cobra.Command{
		Use:     "add <username>",
		Aliases: []string{"create"},
		Short:   "Create a user",
		Long: `Create a user. The server requires an API token for the new
user; if --user-token is not given a random one is generated and printed to
stderr. It cannot be retrieved later, so store it.`,
		Example: `  nelvanactl user add alice --role admin
  nelvanactl user add bob --role user --user-token "$BOB_TOKEN"`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if role == "" {
				return errors.New("--role is required")
			}

			generated := false
			if token == "" {
				t, err := newToken()
				if err != nil {
					return err
				}
				token, generated = t, true
			}

			c, err := newClient(true)
			if err != nil {
				return err
			}

			data, err := c.do(http.MethodPost, userRes.path, &userAddReq{
				Username: args[0],
				Role:     role,
				Status:   status,
				Token:    token,
			})
			if err != nil {
				return err
			}

			if err := printResponse(data, userRes.cols...); err != nil {
				return err
			}

			if generated {
				fmt.Fprintf(os.Stderr, "generated token: %s\n", token)
			}

			return nil
		},
	}

	f := cmd.Flags()
	f.StringVar(&role, "role", "", "role name (required)")
	f.StringVar(&status, "status", "", "user status")
	f.StringVar(&token, "user-token", "", "API token for the new user")

	return cmd
}

func init() {
	cmd := userRes.command()
	cmd.AddCommand(userAddCmd())
	rootCmd.AddCommand(cmd)
}
