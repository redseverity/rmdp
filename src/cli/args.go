package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

// Mode identifies how positional paths are interpreted.
type Mode int

const (
	// ModeSingleDir scans one directory recursively for internal duplicates.
	ModeSingleDir Mode = iota
	// ModeSingleFile searches for copies of one reference file in ".".
	ModeSingleFile
	// ModeFileAgainstDirs searches for copies of a reference file in target directories.
	ModeFileAgainstDirs
	// ModeDirAgainstDirs finds duplicates of reference directory files inside target directories.
	ModeDirAgainstDirs
)

// Config holds validated CLI options and resolved scan paths.
type Config struct {
	Mode       Mode
	Reference  string
	Targets    []string
	Delete     bool
	Excludes   []string
	ShowBanner bool
}

// Parse builds the Cobra command, parses flags and arguments, and returns Config.
// It returns (nil, nil) when Cobra handles --help or --version directly.
func Parse(args []string, version string) (*Config, error) {
	var deleteFlag bool
	var excludeRaw string
	var parsedCfg *Config
	var parseErr error

	rootCmd := &cobra.Command{
		Use:     "rmdp [flags] <path_1> [path_2 ...]",
		Short:   "Find and remove duplicate files by SHA-256 content hash",
		Version: version,
		Long: `rmdp finds duplicate files by SHA-256 content hash regardless of file name.
By default, it runs in dry-run mode and always keeps the oldest file (ModTime).

Path resolution rules:
  1. Single directory: scans recursively for internal duplicates.
  2. Single file: searches for matching copies in the current directory (.).
  3. Reference file + 1 or more directories: finds copies of the file in those directories.
  4. Reference directory + 1 or more directories: finds copies of reference files in target directories.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, posArgs []string) error {
			cfg, err := buildConfig(posArgs, deleteFlag, excludeRaw)
			if err != nil {
				return err
			}
			parsedCfg = &cfg
			return nil
		},
	}

	rootCmd.Flags().BoolVarP(&deleteFlag, "delete", "d", false, "permanently delete duplicate files (dry-run by default)")
	rootCmd.Flags().StringVarP(&excludeRaw, "exclude", "e", "", "comma-separated directory names or paths to exclude (e.g., .git,node_modules,tmp)")
	rootCmd.Flags().BoolP("help", "h", false, "help for rmdp")
	rootCmd.Flags().BoolP("version", "v", false, "version for rmdp")

	rootCmd.SetArgs(args)

	if err := rootCmd.Execute(); err != nil {
		parseErr = err
		return nil, parseErr
	}

	return parsedCfg, nil
}

func buildConfig(posArgs []string, deleteFlag bool, excludeRaw string) (Config, error) {
	if len(posArgs) == 0 {
		return Config{}, errors.New("at least one file or directory path is required")
	}

	firstPath := posArgs[0]
	info, err := os.Lstat(firstPath)
	if err != nil {
		return Config{}, fmt.Errorf("cannot inspect %q: %w", firstPath, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return Config{}, fmt.Errorf("symbolic links are not supported as reference path: %q", firstPath)
	}

	excludes := parseExcludes(excludeRaw)
	isDir := info.IsDir()

	// Case 1 & 2: single positional argument.
	if len(posArgs) == 1 {
		if isDir {
			return Config{
				Mode:     ModeSingleDir,
				Targets:  []string{firstPath},
				Delete:   deleteFlag,
				Excludes: excludes,
			}, nil
		}

		return Config{
			Mode:      ModeSingleFile,
			Reference: firstPath,
			Targets:   []string{"."},
			Delete:    deleteFlag,
			Excludes:  excludes,
		}, nil
	}

	// Case 3 & 4: reference path + one or more target directories.
	targets := posArgs[1:]
	for _, target := range targets {
		tInfo, err := os.Lstat(target)
		if err != nil {
			return Config{}, fmt.Errorf("cannot inspect target %q: %w", target, err)
		}
		if tInfo.Mode()&os.ModeSymlink != 0 {
			return Config{}, fmt.Errorf("symbolic links are not supported as target directory: %q", target)
		}
		if !tInfo.IsDir() {
			return Config{}, fmt.Errorf("target path must be a directory: %q", target)
		}
	}

	if isDir {
		return Config{
			Mode:      ModeDirAgainstDirs,
			Reference: firstPath,
			Targets:   targets,
			Delete:    deleteFlag,
			Excludes:  excludes,
		}, nil
	}

	return Config{
		Mode:      ModeFileAgainstDirs,
		Reference: firstPath,
		Targets:   targets,
		Delete:    deleteFlag,
		Excludes:  excludes,
	}, nil
}

func parseExcludes(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			out = append(out, filepath.Clean(trimmed))
		}
	}
	return out
}
