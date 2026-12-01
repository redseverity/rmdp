# hasher

Computes content hashes in streaming mode to identify files with identical byte contents regardless of file name.

## Files

- `sha256.go`: Opens a file, reads its contents through a reusable buffer via `io.CopyBuffer` to keep memory usage low on large files, and returns its hexadecimal SHA-256 digest.