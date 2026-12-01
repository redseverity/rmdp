# cleaner

Formats execution output and performs file deletion only when explicitly enabled.

## Files

- `remover.go`: Prints dry-run or deletion reports clearly showing kept and duplicate files, and removes marked duplicates via `os.Remove` only when `--delete` is active.