# scanner

Walks directories and collects metadata for regular files while respecting exclusion rules and skipping symbolic links.

## Files

- `walk.go`: Traverses paths using `filepath.WalkDir`, filters out excluded names/paths from `--exclude`, ignores symlinks (`os.ModeSymlink`), marks reference entries when applicable, and returns file records (`Path`, `Size`, `ModTime`, `IsReference`).