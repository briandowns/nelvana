package cmd

// Role endpoints live under /api/v1/admin. Writes need the admin role.
var roleRes = resource{
	name:     "role",
	aliases:  []string{"roles"},
	ident:    "name",
	nameKey:  "name",
	path:     adminPath + "/role",
	listPath: adminPath + "/roles",
	cols:     []string{"id", "name", "description"},
}

func init() {
	rootCmd.AddCommand(roleRes.command())
}
