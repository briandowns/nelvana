package cmd

import (
	"net/http"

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

func userAddCmd() *cobra.Command {
	var role string

	cmd := &cobra.Command{
		Use:     "add <username>",
		Aliases: []string{"create"},
		Short:   "Create a user",
		Long: `Create a user. The server requires an API token for the new
user; if --user-token is not given a random one is generated and printed to
stderr. It cannot be retrieved later, so store it.`,
		Example: `  nelvanactl user add alice --role admin
  nelvanactl user add bob --role user --user-token "$NELVANA_TOKEN"`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient(true)
			if err != nil {
				return err
			}

			uar := userAddReq{
				Username: args[0],
				Role:     role,
			}
			data, err := c.do(http.MethodPost, userRes.path, &uar)
			if err != nil {
				return err
			}

			if err := printResponse(data, userRes.cols...); err != nil {
				return err
			}

			return nil
		},
	}

	f := cmd.Flags()
	f.StringVarP(&role, "role", "r", "", "role name (required)")
	_ = cmd.MarkFlagRequired("role")

	return cmd
}

func init() {
	cmd := userRes.command()
	cmd.AddCommand(userAddCmd())
	rootCmd.AddCommand(cmd)
}
