package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"text/tabwriter"
)

// printResponse renders an API response according to --output. cols lists
// the preferred table columns; columns missing from the data are dropped.
func printResponse(data []byte, cols ...string) error {
	return render(os.Stdout, data, global.output, cols)
}

func render(w io.Writer, data []byte, format string, cols []string) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return nil
	}

	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		// not JSON, show it as is
		_, err = fmt.Fprintln(w, string(data))
		return err
	}

	if format == "json" {
		var buf bytes.Buffer
		if err := json.Indent(&buf, data, "", "  "); err != nil {
			return err
		}
		_, err := fmt.Fprintln(w, buf.String())
		return err
	}

	switch t := v.(type) {
	case []any:
		rows := make([]map[string]any, 0, len(t))
		for _, e := range t {
			if m, ok := e.(map[string]any); ok {
				rows = append(rows, m)
			}
		}
		return writeTable(w, rows, cols)
	case map[string]any:
		return writeObject(w, t)
	default:
		_, err := fmt.Fprintln(w, cell(v))
		return err
	}
}

// norm lets "first_name" match "FirstName" and "ID" match "id".
func norm(s string) string {
	return strings.ToLower(strings.ReplaceAll(s, "_", ""))
}

// lookup finds a key in m ignoring case and underscores.
func lookup(m map[string]any, key string) (any, bool) {
	if v, ok := m[key]; ok {
		return v, true
	}
	for k, v := range m {
		if norm(k) == norm(key) {
			return v, true
		}
	}
	return nil, false
}

// cell formats a value for a table. Nested objects show their name when
// they have one, otherwise compact JSON.
func cell(v any) string {
	switch t := v.(type) {
	case nil:
		return "-"
	case string:
		if t == "" {
			return "-"
		}
		return t
	case float64:
		return fmt.Sprintf("%g", t)
	case map[string]any:
		if n, ok := lookup(t, "name"); ok {
			return cell(n)
		}
	}

	b, _ := json.Marshal(v)
	return string(b)
}

func isScalar(v any) bool {
	switch v.(type) {
	case map[string]any, []any:
		return false
	}
	return true
}

// pickColumns keeps the preferred columns that exist in at least one row.
// If none do, it falls back to every scalar key.
func pickColumns(rows []map[string]any, cols []string) []string {
	var out []string
	for _, c := range cols {
		for _, r := range rows {
			if _, ok := lookup(r, c); ok {
				out = append(out, c)
				break
			}
		}
	}
	if len(out) > 0 {
		return out
	}

	seen := map[string]bool{}
	for _, r := range rows {
		for k, v := range r {
			if isScalar(v) && !seen[k] {
				seen[k] = true
				out = append(out, k)
			}
		}
	}
	sort.Strings(out)

	return out
}

func writeTable(w io.Writer, rows []map[string]any, cols []string) error {
	if len(rows) == 0 {
		_, err := fmt.Fprintln(w, "no results")
		return err
	}

	cols = pickColumns(rows, cols)

	tw := tabwriter.NewWriter(w, 0, 8, 2, ' ', 0)

	header := make([]string, len(cols))
	for i, c := range cols {
		header[i] = strings.ToUpper(c)
	}
	if _, err := fmt.Fprintln(tw, strings.Join(header, "\t")); err != nil {
		return err
	}

	for _, r := range rows {
		line := make([]string, len(cols))
		for i, c := range cols {
			v, _ := lookup(r, c)
			line[i] = cell(v)
		}
		if _, err := fmt.Fprintln(tw, strings.Join(line, "\t")); err != nil {
			return err
		}
	}

	return tw.Flush()
}

func writeObject(w io.Writer, m map[string]any) error {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	tw := tabwriter.NewWriter(w, 0, 8, 2, ' ', 0)
	for _, k := range keys {
		if _, err := fmt.Fprintf(tw, "%s:\t%s\n", k, cell(m[k])); err != nil {
			return err
		}
	}

	return tw.Flush()
}
