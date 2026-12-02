package scanner

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// FileRecord holds metadata for a regular file discovered during traversal.
type FileRecord struct {
	Path        string
	Size        int64
	ModTime     time.Time
	IsReference bool
}

type compiledExclude struct {
	raw   string
	clean string
	re    *regexp.Regexp
}

func compileExcludes(excludes []string) ([]compiledExclude, error) {
	var out []compiledExclude
	for _, raw := range excludes {
		pattern := strings.TrimSpace(raw)
		if pattern == "" {
			continue
		}
		re, err := regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("invalid exclude regex %q: %w", pattern, err)
		}
		out = append(out, compiledExclude{
			raw:   pattern,
			clean: filepath.Clean(pattern),
			re:    re,
		})
	}
	return out, nil
}

func isExcluded(path string, name string, exList []compiledExclude) bool {
	cleanPath := filepath.Clean(path)
	cleanName := filepath.Clean(name)

	for _, ex := range exList {
		if cleanName == ex.clean || cleanPath == ex.clean || strings.HasSuffix(cleanPath, string(filepath.Separator)+ex.clean) {
			return true
		}
		if ex.re.MatchString(cleanName) || ex.re.MatchString(cleanPath) {
			return true
		}
	}
	return false
}

// WalkFiles traverses root recursively, skipping symlinks and excluded paths/patterns.
func WalkFiles(root string, excludes []string, markAsRef bool) ([]FileRecord, error) {
	exList, err := compileExcludes(excludes)
	if err != nil {
		return nil, err
	}

	var records []FileRecord

	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		// Skip symlinks to avoid cycles and unintended traversal.
		if d.Type()&os.ModeSymlink != 0 {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		name := d.Name()
		if isExcluded(path, name, exList) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if d.IsDir() {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}

		records = append(records, FileRecord{
			Path:        path,
			Size:        info.Size(),
			ModTime:     info.ModTime(),
			IsReference: markAsRef,
		})
		return nil
	})

	if err != nil {
		return nil, err
	}

	return records, nil
}
