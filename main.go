package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
)

// report is the document printed by the CLI in either output mode.
type report struct {
	Files []Stats `json:"files"`
	Total Stats   `json:"total"`
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "tokcount:", err)
		os.Exit(1)
	}
}

// run parses the command line, walks every input path and writes one report.
func run(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("tokcount", flag.ContinueOnError)
	flags.SetOutput(stderr)
	asJSON := flags.Bool("json", false, "emit the report as JSON")
	top := flags.Int("top", 0, "keep only the N heaviest files")
	if err := flags.Parse(args); err != nil {
		return err
	}
	paths := flags.Args()
	if len(paths) == 0 {
		return fmt.Errorf("no input paths")
	}
	files, err := collect(paths)
	if err != nil {
		return err
	}
	sort.Slice(files, func(i, j int) bool {
		if files[i].Tokens != files[j].Tokens {
			return files[i].Tokens > files[j].Tokens
		}
		return files[i].Path < files[j].Path
	})
	total := Total(files)
	if *top > 0 && len(files) > *top {
		files = files[:*top]
	}
	rep := report{Files: files, Total: total}
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(rep)
	}
	writeTable(stdout, rep)
	return nil
}

// collect expands the given paths into per-file stats. Directories are walked
// recursively and the .git tree is skipped.
func collect(paths []string) ([]Stats, error) {
	var out []Stats
	for _, root := range paths {
		info, err := os.Stat(root)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			data, err := os.ReadFile(root)
			if err != nil {
				return nil, err
			}
			out = append(out, Count(root, data))
			continue
		}
		walkErr := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == ".git" {
					return filepath.SkipDir
				}
				return nil
			}
			data, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			out = append(out, Count(path, data))
			return nil
		})
		if walkErr != nil {
			return nil, walkErr
		}
	}
	return out, nil
}

// writeTable prints the fixed-width text report.
func writeTable(w io.Writer, rep report) {
	fmt.Fprintf(w, "%-40s %8s %8s %8s\n", "PATH", "BYTES", "LINES", "TOKENS")
	for _, f := range rep.Files {
		fmt.Fprintf(w, "%-40s %8d %8d %8d\n", trimPath(f.Path), f.Bytes, f.Lines, f.Tokens)
	}
	fmt.Fprintf(w, "%-40s %8d %8d %8d\n", "total", rep.Total.Bytes, rep.Total.Lines, rep.Total.Tokens)
}

// trimPath keeps the tail of long paths so the table stays aligned.
func trimPath(p string) string {
	const limit = 40
	if len(p) <= limit {
		return p
	}
	return "..." + p[len(p)-limit+3:]
}
