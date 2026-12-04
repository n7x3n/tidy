# Tidy

Small CLI tool for normalizing filenames and sorting files into folders by extension.

## Install

Download the binary for your OS from [Releases](https://github.com/n7x3n/tidy/releases), rename it to `tidy` (or `tidy.exe`), and add it to your `PATH` (`chmod +x tidy` on Linux/macOS).

Or build from source:
```bash
git clone https://github.com/n7x3n/tidy.git && cd tidy && go build -o tidy .
```

## Usage

Run `tidy` inside the folder you want to organize. Subdirectories, symlinks, dotfiles, and the `tidy` executable itself are skipped automatically.

| Flag | Description |
| --- | --- |
| `--rename` | Lowercase names, replace spaces with `-`, remove diacritics |
| `--sort` | Move files into extension folders (`pdf/`, `jpg/`, `other/`, ...) |
| `--docs` | Show built-in help |
| `--version` | Show version and check for updates |
| `--update` | Update to the latest release |

```bash
tidy --rename
tidy --sort
tidy --rename --sort
```

## License

[MIT](LICENSE)
