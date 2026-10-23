package cmd

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(&cobra.Command{
		Use:   "health",
		Short: "Show server health and version (no token needed)",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			c, err := newClient(false)
			if err != nil {
				return err
			}

			data, err := c.do(http.MethodGet, healthURI, nil)
			if err != nil {
				return err
			}

			return printResponse(data)
		},
	})

	rootCmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Show the nelvanactl version",
		Args:  cobra.NoArgs,
		Run: func(_ *cobra.Command, _ []string) {
			fmt.Printf("nelvanactl %s (%s)\n", version, gitSHA)
		},
	})
}
