package cleaner

import (
	"fmt"
	"os"

	"rmdp/src/dedup"
)

// Run prints the duplicate report and removes marked files when deleteEnabled is true.
func Run(groups []dedup.DuplicateGroup, deleteEnabled bool) error {
	if len(groups) == 0 {
		fmt.Println("No duplicate files found.")
		return nil
	}

	if deleteEnabled {
		fmt.Println("[DELETE] Removing duplicate files...")
	} else {
		fmt.Println("[DRY-RUN] No files will be deleted. Pass -d or --delete to remove duplicates.")
	}
	fmt.Println()

	totalRemoved := 0
	var reclaimedBytes int64

	for i, g := range groups {
		shortHash := g.Hash
		if len(shortHash) > 12 {
			shortHash = shortHash[:12]
		}

		fmt.Printf("Group %d (sha256: %s... | %d bytes)\n", i+1, shortHash, g.Size)
		fmt.Printf("  %-9s %s (%s)\n", "[KEEP]", g.Keep.Path, g.Keep.ModTime)

		for _, dup := range g.Remove {
			if deleteEnabled {
				if err := os.Remove(dup.Path); err != nil {
					fmt.Fprintf(os.Stderr, "  %-9s %s: %v\n", "[ERROR]", dup.Path, err)
					continue
				}
				fmt.Printf("  %-9s %s (%s)\n", "[DELETED]", dup.Path, dup.ModTime)
				totalRemoved++
				reclaimedBytes += dup.Size
			} else {
				fmt.Printf("  %-9s %s (%s)\n", "[REMOVE]", dup.Path, dup.ModTime)
				reclaimedBytes += dup.Size
			}
		}
		fmt.Println()
	}

	if deleteEnabled {
		fmt.Printf("Summary: %d file(s) deleted, %d bytes reclaimed.\n", totalRemoved, reclaimedBytes)
	} else {
		fmt.Printf("Summary: %d byte(s) would be reclaimed.\n", reclaimedBytes)
	}

	return nil
}
