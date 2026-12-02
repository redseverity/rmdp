package main

import (
	"fmt"
	"os"

	"rmdp/src/cleaner"
	"rmdp/src/cli"
	"rmdp/src/dedup"
)

const version = "0.1.0"

func main() {
	printBanner()

	cfg, err := cli.Parse(os.Args[1:], version)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Help or version was handled directly by Cobra.
	if cfg == nil {
		return
	}

	groups, err := dedup.FindDuplicates(*cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err := cleaner.Run(groups, cfg.Delete); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func printBanner() {
	fmt.Printf("rmdp v%s - Duplicate file finder & cleaner (SHA-256)\n\n", version)
}
