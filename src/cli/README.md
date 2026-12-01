# cli

Handles command-line flags, positional arguments, usage help, and execution mode resolution for `rmdp`.

## Files

- `args.go`: Parses `--delete` and `--exclude` flags, validates input paths, determines the operating mode (single directory scan, single file search in `.`, reference file against target directories, or reference directory against target directories), and builds the `Config` struct passed to the rest of the application.