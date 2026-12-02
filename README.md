# rmdp

A fast Go CLI tool to find and remove duplicate files by SHA-256 content hash, keeping the oldest copy by default.

## Features

- **Content-based matching:** Detects duplicates by SHA-256 hash, so renamed copies are still caught.
- **Safe by default:** Runs in dry-run mode unless `--delete` is explicitly provided.
- **Oldest-first retention:** Always keeps the oldest file (`ModTime`) in each duplicate group and never deletes reference files or directories.
- **Flexible target modes:**
  - Single directory: scans recursively and finds internal duplicates.
  - Single file: searches for matching copies in the current directory (`.`).
  - Reference file + target directories: finds copies of the target file inside the specified directories.
  - Reference directory + target directories: finds duplicates of files from the reference directory inside the target directories.
- **Path exclusions:** Skips matching directories or patterns via `--exclude`.

## Installation

### Build from source

Requires Go installed on your machine:

```bash
git clone <repository-url>
cd rmdp
go build -o rmdp ./src

```

Optionally, move the binary into your `PATH` (for example, on Linux/macOS):

```bash
sudo mv rmdp /usr/local/bin/

```

### Install directly with `go install`

If the repository has a Go module configured pointing to its remote path:

```bash
go install <module-path>/src@latest

```

## Usage

```bash
rmdp [flags] <path_1> [path_2 ...]

```

### Flags

* `--delete`: Permanently remove duplicate files (`os.Remove`). Without this flag, `rmdp` only previews changes in dry-run mode.
* `--exclude <list>`: Comma-separated directory names or paths to skip during scanning (e.g., `.git,node_modules,tmp`).

### Examples

```bash
# Scan a single directory (dry-run by default)
rmdp ./my_folder

# Search for copies of a single file in the current directory (.)
rmdp ./report.pdf

# Search for copies of a reference file inside target directories
rmdp ./report.pdf ~/Documents /mnt/backup

# Find duplicates of a reference folder inside another folder
rmdp ./organized_photos ~/Downloads

# Exclude simple directory or file names
rmdp -e ".git,node_modules,tmp" ./projects

# Exclude files matching a regex pattern
rmdp -e '\.md$' ./teste

# Exclude directories or multiple targets using regex
rmdp -e '(^|/)(node_modules|\.git)(/|$)' ./projects

# Permanently delete duplicates with short flag (-d)
rmdp -d ./my_folder

# Combine simple exclusion and permanent deletion
rmdp --exclude "tmp,cache" --delete ./projects

# Show version or help
rmdp -v
rmdp -h
```

## Project Structure

```text
.
├── go.mod
├── README.md
└── src
    ├── cleaner
    │   ├── README.md
    │   └── remover.go
    ├── cli
    │   ├── README.md
    │   └── args.go
    ├── dedup
    │   ├── README.md
    │   └── engine.go
    ├── hasher
    │   ├── README.md
    │   └── sha256.go
    ├── main.go
    └── scanner
        ├── README.md
        └── walk.go

```