package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

func IsIndexNameValid(index string) bool {
	return !strings.HasPrefix(index, ".") && !strings.Contains(index, "connector")

}

func Reverse[T any](v []T) []T {

	for i, j := 0, len(v)-1; i < j; i, j = i+1, j-1 {

		v[i], v[j] = v[j], v[i]
	}
	return v

}

// ReadIndicesFromStdin reads index names, one per line, from stdin and joins them with commas.
// Indices are only accepted via stdin: positional args are rejected so that a name typed on the
// command line is never silently ignored. It returns an empty string (and no error) when stdin
// is an interactive terminal or empty.
func ReadIndicesFromStdin(cmd *cobra.Command, args []string) (string, error) {
	if len(args) > 0 {
		return "", fmt.Errorf("indices are read from stdin, positional args are not supported: %v", args)
	}

	in := cmd.InOrStdin()

	if f, ok := in.(*os.File); ok {
		stat, err := f.Stat()
		if err != nil {
			return "", fmt.Errorf("at checking stdin: %w", err)
		}

		// interactive terminal, nothing piped
		if (stat.Mode() & os.ModeCharDevice) != 0 {
			return "", nil
		}
	}

	var indexList []string
	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		if line := strings.TrimSpace(scanner.Text()); line != "" {
			indexList = append(indexList, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("at reading names from stdin: %w", err)
	}

	return strings.Join(indexList, ","), nil
}

func GetName(fileInfo os.FileInfo) string {

	if !fileInfo.IsDir() {
		return strings.TrimSuffix(filepath.Base(fileInfo.Name()), filepath.Ext(fileInfo.Name()))
	}

	return fileInfo.Name()

}
