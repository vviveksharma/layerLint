package discover

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

var skipDirNames = map[string]struct{}{
	".git":         {},
	"node_modules": {},
	"vendor":       {},
}

// ResolveTargets expands CLI paths into Dockerfile paths.
// Files are kept as-is; directories are walked recursively.
func ResolveTargets(paths []string) ([]string, error) {
	if len(paths) == 0 {
		return nil, fmt.Errorf("no paths provided")
	}

	seen := make(map[string]struct{})
	var out []string

	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			return nil, fmt.Errorf("path %q: %w", p, err)
		}
		if info.IsDir() {
			found, err := FindInDir(p)
			if err != nil {
				return nil, err
			}
			for _, f := range found {
				if _, ok := seen[f]; ok {
					continue
				}
				seen[f] = struct{}{}
				out = append(out, f)
			}
			continue
		}
		clean := filepath.Clean(p)
		if _, ok := seen[clean]; ok {
			continue
		}
		seen[clean] = struct{}{}
		out = append(out, clean)
	}

	if len(out) == 0 {
		return nil, fmt.Errorf("no Dockerfiles found in %v", paths)
	}
	return out, nil
}

// FindInDir recursively finds Dockerfile, Dockerfile.*, and *.dockerfile.
func FindInDir(root string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if _, skip := skipDirNames[name]; skip && path != root {
				return fs.SkipDir
			}
			return nil
		}
		if IsDockerfileName(d.Name()) {
			out = append(out, filepath.Clean(path))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// IsDockerfileName reports whether a base name looks like a Dockerfile.
func IsDockerfileName(name string) bool {
	if name == "Dockerfile" {
		return true
	}
	if strings.HasPrefix(name, "Dockerfile.") {
		return true
	}
	if strings.HasSuffix(strings.ToLower(name), ".dockerfile") {
		return true
	}
	return false
}
