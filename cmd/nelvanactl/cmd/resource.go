package cmd

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/spf13/cobra"
)

// resource describes a REST collection in the API and generates the
// get / list / add / update / delete subcommands for it.
type resource struct {
	name     string   // singular noun used for the command, "image"
	aliases  []string // alternative command names
	ident    string   // what identifies one item: name, username or id
	nameKey  string   // body field set from the add argument
	path     string   // item path, /api/v1/image
	listPath string   // collection path, /api/v1/images
	cols     []string // preferred table columns

	noList bool // the API has no collection endpoint
	noAdd  bool // a custom add command is provided
}

func (r resource) itemPath(id string) string {
	return r.path + "/" + url.PathEscape(id)
}

func (r resource) command() *cobra.Command {
	parent := &cobra.Command{
		Use:     r.name,
		Aliases: r.aliases,
		Short:   fmt.Sprintf("Manage %ss", r.name),
	}

	parent.AddCommand(r.getCmd())
	if !r.noList {
		parent.AddCommand(r.listCmd())
	}
	if !r.noAdd {
		parent.AddCommand(r.addCmd())
	}
	parent.AddCommand(r.updateCmd(), r.deleteCmd())

	return parent
}

func (r resource) getCmd() *cobra.Command {
	return &cobra.Command{
		Use:   fmt.Sprintf("get <%s>", r.ident),
		Short: fmt.Sprintf("Show a %s", r.name),
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient(true)
			if err != nil {
				return err
			}

			data, err := c.do(http.MethodGet, r.itemPath(args[0]), nil)
			if err != nil {
				return err
			}

			return printResponse(data, r.cols...)
		},
	}
}

func (r resource) listCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   fmt.Sprintf("List %ss", r.name),
		Args:    cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			c, err := newClient(true)
			if err != nil {
				return err
			}

			data, err := c.do(http.MethodGet, r.listPath, nil)
			if err != nil {
				return err
			}

			return printResponse(data, r.cols...)
		},
	}
}

func (r resource) addCmd() *cobra.Command {
	var b bodyOpts

	cmd := &cobra.Command{
		Use:     fmt.Sprintf("add [%s]", r.ident),
		Aliases: []string{"create"},
		Short:   fmt.Sprintf("Create a %s", r.name),
		Example: fmt.Sprintf("  nelvanactl %s add my-%s --set key=value\n"+
			"  nelvanactl %s add -f %s.json", r.name, r.name, r.name, r.name),
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			body, err := b.build()
			if err != nil {
				return err
			}

			if len(args) == 1 {
				if _, ok := body[r.nameKey]; !ok {
					body[r.nameKey] = args[0]
				}
			}

			if len(body) == 0 {
				return errEmptyBody
			}

			c, err := newClient(true)
			if err != nil {
				return err
			}

			data, err := c.do(http.MethodPost, r.path, body)
			if err != nil {
				return err
			}

			return printResponse(data, r.cols...)
		},
	}
	b.register(cmd)

	return cmd
}

func (r resource) updateCmd() *cobra.Command {
	var b bodyOpts

	cmd := &cobra.Command{
		Use:     fmt.Sprintf("update <%s>", r.ident),
		Aliases: []string{"patch"},
		Short:   fmt.Sprintf("Update a %s", r.name),
		Example: fmt.Sprintf("  nelvanactl %s update <%s> --set key=value",
			r.name, r.ident),
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			body, err := b.build()
			if err != nil {
				return err
			}
			if len(body) == 0 {
				return errEmptyBody
			}

			c, err := newClient(true)
			if err != nil {
				return err
			}

			data, err := c.do(http.MethodPatch, r.itemPath(args[0]), body)
			if err != nil {
				return err
			}

			return printResponse(data, r.cols...)
		},
	}
	b.register(cmd)

	return cmd
}

func (r resource) deleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:     fmt.Sprintf("delete <%s>", r.ident),
		Aliases: []string{"rm"},
		Short:   fmt.Sprintf("Delete a %s", r.name),
		Args:    cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient(true)
			if err != nil {
				return err
			}

			if _, err := c.do(http.MethodDelete,
				r.itemPath(args[0]), nil); err != nil {
				return err
			}

			fmt.Printf("deleted %s %s\n", r.name, args[0])
			return nil
		},
	}
}
