package cmd

var imageRes = resource{
	name:     "image",
	aliases:  []string{"images"},
	ident:    "name",
	nameKey:  "name",
	path:     basePath + "/image",
	listPath: basePath + "/images",
	cols:     []string{"id", "name", "tag", "created_at"},
}

func init() {
	rootCmd.AddCommand(imageRes.command())
}
