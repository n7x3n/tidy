# Tidy

Small, zero-dependency Go CLI tool for normalizing filenames, sorting files into folders, archiving old files, finding duplicates, and cleaning up clutter.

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
| `rename` | Normalize filenames (lowercase, trim separators, strip diacritics & special Latin chars) or apply rename modifiers |
| `sort` | Sort files into folders (by category by default — 15 categories / 212 extensions) |
| `archive` | Archive files older than 4 months (by default) into `.zip`, `.tar`, or `.tar.gz` (skips existing archives) |
| `clean-empty` | Recursively prune empty directories (protects hidden dot-folders like `.git`) |
| `clean-junk` | Remove abandoned downloads (`.crdownload`, `.part`, `.opdownload`, `.download`), `.tmp` files (> 12h), and empty 0B files (> 1h) |
| `dedupe` | Find and remove exact duplicate files using parallel 3-stage SHA-256 hashing (size &rarr; 4 KiB &rarr; full hash) |
| `all` | Run `rename`, `archive`, and `sort` in order |
| `docs` | Show built-in terminal documentation |
| `update` | Update `tidy` to the latest GitHub release |

### Flags

#### Global & App
| Flag | Applies to | Description |
| --- | --- | --- |
| `--dir=PATH` | all actions | Target directory (default: `.`) |
| `--dry-run` | all actions | Preview changes without modifying or deleting anything |
| `--version` / `-v` | standalone | Show installed version and check for updates |

#### Rename Modifiers (`rename`, `all`)
| Flag | Description |
| --- | --- |
| `--style=MODE` | Normalization style: `kebab` (default), `snake`, or `camel` |
| `--replace="old:new"` | Replace text inside filename stems (leave `new` empty to strip) |
| `--add-prefix=TEXT` | Prepend prefix (auto-adds `-` unless ending in `-`, `_`, or space) |
| `--add-suffix=TEXT` | Append suffix before extension (auto-adds `-` unless starting with `-`, `_`, or space) |
| `--number` | Prepend zero-padded sequential numbers (`01-`, `02-`, ...) |
| `--date-prefix` | Prepend file modified date (`YYYY-MM-DD-`) |

#### Sort Modifiers (`sort`, `all`)
| Flag | Description |
| --- | --- |
| `--by-ext` | Sort by raw file extension (`jpg/`, `pdf/`, `other/`) |
| `--by-size` | Sort by file size (`tiny/`, `small/`, `medium/`, `large/`) |
| `--by-date` | Sort by modified month (`2026-12/`, `2025-03/`) |
| `--by-year` | Sort by modified year (`2026/`, `2025/`) |
| `--by-prefix` | Sort by shared filename prefix before `-`, `_`, or space (`mat/`, `fyz/`) |
| `--by-first-letter` | Sort by first character (`a/`, `b/`, ..., `0/`, `other/`) |

#### Archive Modifiers (`archive`, `all`)
| Flag | Description |
| --- | --- |
| `--format=FMT` | Archive format: `zip` (default), `tar`, or `tar.gz` |
| `--years=N` | Minimum age in years (stackable with `--months` and `--days`) |
| `--months=N` | Minimum age in months (default: `4` when no age flag is passed) |
| `--days=N` | Minimum age in days |
| `--keep` | Backup mode — keep original files after archiving |
| `--output=NAME` | Custom archive filename (extension appended automatically) |

#### Dedupe Modifiers (`dedupe`)
| Flag | Description |
| --- | --- |
| `--prefer=MODE` | Which duplicate copy to keep: `shortest` (default), `longest`, `oldest`, or `newest` |

### Examples

```bash
tidy rename --style=snake
tidy rename --date-prefix --number --dry-run
tidy sort --by-prefix --dry-run
tidy archive --format=tar.gz --days=30 --output=backup --keep
tidy dedupe --prefer=oldest --dry-run
tidy clean-empty --dir=./Downloads
tidy all --dir=./Downloads
```

## License

[MIT](LICENSE)
