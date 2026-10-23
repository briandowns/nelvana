package cmd

var containerRes = resource{
	name:     "container",
	aliases:  []string{"containers", "ctr"},
	ident:    "name",
	nameKey:  "name",
	path:     basePath + "/container",
	listPath: basePath + "/containers",
	cols:     []string{"id", "name", "image", "status", "created_at"},
}

func init() {
	rootCmd.AddCommand(containerRes.command())
}
