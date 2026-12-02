package dedup

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"rmdp/src/cli"
	"rmdp/src/hasher"
	"rmdp/src/scanner"
)

// CandidateFile represents a file entry with its computed hash and protection status.
type CandidateFile struct {
	Path        string
	Size        int64
	ModTime     string
	IsReference bool
	Removable   bool
}

// DuplicateGroup represents files sharing the same SHA-256 digest.
type DuplicateGroup struct {
	Hash   string
	Size   int64
	Keep   CandidateFile
	Remove []CandidateFile
}

// FindDuplicates locates duplicate files according to the configured CLI mode.
func FindDuplicates(cfg cli.Config) ([]DuplicateGroup, error) {
	switch cfg.Mode {
	case cli.ModeSingleDir:
		return scanSingleDirectory(cfg.Targets[0], cfg.Excludes)
	case cli.ModeSingleFile, cli.ModeFileAgainstDirs:
		return scanFileAgainstTargets(cfg.Reference, cfg.Targets, cfg.Excludes)
	case cli.ModeDirAgainstDirs:
		return scanDirAgainstTargets(cfg.Reference, cfg.Targets, cfg.Excludes)
	default:
		return nil, fmt.Errorf("unsupported mode: %v", cfg.Mode)
	}
}

func scanSingleDirectory(dir string, excludes []string) ([]DuplicateGroup, error) {
	files, err := scanner.WalkFiles(dir, excludes, false)
	if err != nil {
		return nil, err
	}

	candidates := filterAndHash(files)
	byHash := make(map[string][]scanner.FileRecord)
	for _, item := range candidates {
		byHash[item.hash] = append(byHash[item.hash], item.record)
	}

	var groups []DuplicateGroup
	for hash, items := range byHash {
		if len(items) < 2 {
			continue
		}

		// Always keep the oldest file (earliest ModTime); tie-break deterministically by path.
		sortOldestFirst(items)

		keep := toCandidate(items[0], false)
		var remove []CandidateFile
		for _, dup := range items[1:] {
			remove = append(remove, toCandidate(dup, true))
		}

		groups = append(groups, DuplicateGroup{
			Hash:   hash,
			Size:   items[0].Size,
			Keep:   keep,
			Remove: remove,
		})
	}

	sortGroupsByHash(groups)
	return groups, nil
}

func scanFileAgainstTargets(refFile string, targets []string, excludes []string) ([]DuplicateGroup, error) {
	info, err := os.Lstat(refFile)
	if err != nil {
		return nil, fmt.Errorf("failed to stat reference file %q: %w", refFile, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("reference path is not a regular file: %q", refFile)
	}

	refHash, err := hasher.FileSHA256(refFile)
	if err != nil {
		return nil, err
	}

	refAbs, _ := filepath.Abs(refFile)

	var targetFiles []scanner.FileRecord
	for _, dir := range targets {
		found, err := scanner.WalkFiles(dir, excludes, false)
		if err != nil {
			return nil, err
		}
		for _, f := range found {
			fAbs, _ := filepath.Abs(f.Path)
			if fAbs == refAbs {
				continue
			}
			if f.Size == info.Size() {
				targetFiles = append(targetFiles, f)
			}
		}
	}

	var matches []scanner.FileRecord
	for _, f := range targetFiles {
		h, err := hasher.FileSHA256(f.Path)
		if err != nil {
			return nil, err
		}
		if h == refHash {
			matches = append(matches, f)
		}
	}

	if len(matches) == 0 {
		return nil, nil
	}

	refRecord := scanner.FileRecord{
		Path:        refFile,
		Size:        info.Size(),
		ModTime:     info.ModTime(),
		IsReference: true,
	}

	sortOldestFirst(matches)

	// Keep the reference file and mark matching copies in targets for removal.
	keep := toCandidate(refRecord, false)
	var remove []CandidateFile
	for _, m := range matches {
		remove = append(remove, toCandidate(m, true))
	}

	return []DuplicateGroup{
		{
			Hash:   refHash,
			Size:   info.Size(),
			Keep:   keep,
			Remove: remove,
		},
	}, nil
}

func scanDirAgainstTargets(refDir string, targets []string, excludes []string) ([]DuplicateGroup, error) {
	refFiles, err := scanner.WalkFiles(refDir, excludes, true)
	if err != nil {
		return nil, err
	}

	refByHash := make(map[string][]scanner.FileRecord)
	for _, rf := range refFiles {
		h, err := hasher.FileSHA256(rf.Path)
		if err != nil {
			return nil, err
		}
		refByHash[h] = append(refByHash[h], rf)
	}

	if len(refByHash) == 0 {
		return nil, nil
	}

	refAbsDir, _ := filepath.Abs(refDir)
	var targetFiles []scanner.FileRecord
	for _, dir := range targets {
		found, err := scanner.WalkFiles(dir, excludes, false)
		if err != nil {
			return nil, err
		}
		for _, tf := range found {
			tfAbs, _ := filepath.Abs(tf.Path)
			if tfAbs == refAbsDir || (len(tfAbs) > len(refAbsDir) && tfAbs[:len(refAbsDir)+1] == refAbsDir+string(filepath.Separator)) {
				continue
			}
			targetFiles = append(targetFiles, tf)
		}
	}

	targetCandidates := filterAndHash(targetFiles)
	matchesByHash := make(map[string][]scanner.FileRecord)
	for _, tc := range targetCandidates {
		if _, exists := refByHash[tc.hash]; exists {
			matchesByHash[tc.hash] = append(matchesByHash[tc.hash], tc.record)
		}
	}

	var groups []DuplicateGroup
	for hash, refItems := range refByHash {
		foundTargets := matchesByHash[hash]
		if len(foundTargets) == 0 {
			continue
		}

		// Keep the oldest file in the reference directory; mark matches in targets for removal.
		sortOldestFirst(refItems)
		sortOldestFirst(foundTargets)

		keep := toCandidate(refItems[0], false)
		var remove []CandidateFile
		for _, t := range foundTargets {
			remove = append(remove, toCandidate(t, true))
		}

		groups = append(groups, DuplicateGroup{
			Hash:   hash,
			Size:   keep.Size,
			Keep:   keep,
			Remove: remove,
		})
	}

	sortGroupsByHash(groups)
	return groups, nil
}

type hashedFile struct {
	hash   string
	record scanner.FileRecord
}

func filterAndHash(files []scanner.FileRecord) []hashedFile {
	bySize := make(map[int64][]scanner.FileRecord)
	for _, f := range files {
		bySize[f.Size] = append(bySize[f.Size], f)
	}

	var out []hashedFile
	for _, group := range bySize {
		if len(group) < 2 {
			continue
		}
		for _, f := range group {
			h, err := hasher.FileSHA256(f.Path)
			if err != nil {
				continue
			}
			out = append(out, hashedFile{hash: h, record: f})
		}
	}
	return out
}

func sortOldestFirst(items []scanner.FileRecord) {
	sort.Slice(items, func(i, j int) bool {
		if !items[i].ModTime.Equal(items[j].ModTime) {
			return items[i].ModTime.Before(items[j].ModTime)
		}
		return items[i].Path < items[j].Path
	})
}

func toCandidate(rec scanner.FileRecord, removable bool) CandidateFile {
	return CandidateFile{
		Path:        rec.Path,
		Size:        rec.Size,
		ModTime:     rec.ModTime.Format("2006-01-02 15:04:05"),
		IsReference: rec.IsReference,
		Removable:   removable,
	}
}

func sortGroupsByHash(groups []DuplicateGroup) {
	sort.Slice(groups, func(i, j int) bool {
		return groups[i].Hash < groups[j].Hash
	})
}
