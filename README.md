# Tidy

Small CLI tool for normalizing filenames, archiving old files, sorting files into folders, and cleaning up clutter.

## Install

Download the binary for your OS from [Releases](https://github.com/n7x3n/tidy/releases), rename it to `tidy` (or `tidy.exe`), and add it to your `PATH` (`chmod +x tidy` on Linux/macOS).

Or build from source:
```bash
git clone https://github.com/n7x3n/tidy.git && cd tidy && go build -o tidy .
```

## Usage

Run `tidy <command> [flags]` inside any folder (or target one with `--dir`). Symlinks, dotfiles, and the `tidy` executable itself are skipped automatically.

### Commands

| Command | Description |
| --- | --- |
| `rename` | Lowercase names, replace spaces with `-`, remove diacritics (including `ł`, `ß`, `ø`, `æ`, ...) |
| `sort` | Sort files into folders (by category by default — 15 categories / 212 extensions) |
| `archive` | Zip files older than 4 months (skips existing archives) and remove originals |
| `clean-empty` | Recursively remove empty directories |
| `clean-junk` | Remove abandoned downloads (`.crdownload`, `.part`, etc. > 12h) and empty 0B files (> 1h) |
| `all` | Run `rename`, `archive`, and `sort` in order |
| `docs` | Show built-in help |
| `update` | Update `tidy` to the latest GitHub release |

### Flags

| Flag | Applies to | Description |
| --- | --- | --- |
| `--dir=PATH` | all actions | Target directory (default: `.`) |
| `--dry-run` | all actions | Preview changes without modifying or deleting anything |
| `--by-ext` | `sort`, `all` | Sort by raw file extension (`jpg/`, `pdf/`, `other/`) |
| `--by-date` | `sort`, `all` | Sort by modified month (`2026-12/`, `2025-03/`) |
| `--by-size` | `sort`, `all` | Sort by file size (`tiny/`, `small/`, `medium/`, `large/`) |
| `--by-prefix` | `sort`, `all` | Sort by shared filename prefix before `-`, `_`, or space (`mat/`, `fyz/`) |
| `--months=N` | `archive`, `all` | Custom age threshold in months (default: `4`) |
| `--keep` | `archive`, `all` | Keep original files after zipping |
| `--version` / `-v` | standalone | Show installed version and check for updates |

### Examples

```bash
tidy rename
tidy sort --by-prefix --dry-run
tidy archive --months=6 --keep
tidy clean-empty --dir=./Downloads
tidy all --dir=./Downloads
```

## License

[MIT](LICENSE)
