# dedup

Coordinates candidate filtering, hash calculation, duplicate grouping, and retention rules.

## Files

- `engine.go`: Groups scanned files by size to skip unique sizes, hashes only colliding size groups using `hasher`, groups matching hashes into duplicate sets, sorts each group from oldest to newest (`ModTime`), keeps the oldest file (and protects reference files/directories), and outputs actionable duplicate groups.