# updatevscode

A simple tool to install and update a portable VS Code tree to its latest version.

The `data` directory is the only directory kept. Before replacing files, the current install is archived as a `.zstd` file named `date-YYYY-MM-DD-HH-MM-SS.zstd`.

## Install
```bash
curl -fsSL https://github.com/earentir/updatevscode/releases/latest/download/updatevscode -o updatevscode && chmod +x updatevscode
```

## Usage
```
$ ./updatevscode

Usage: updatevscode [OPTIONS] COMMAND [arg...]

A simple VS Code installer and updater

Options:
  -v, --version   Show the version and exit
      --verbose   Enable verbose output

Commands:
  install         Install VS Code
  current         Show current VS Code version and verify installation
  test            Test install permissions (no download or changes)
  latest          Print the latest VS Code version available
  update          Update VS Code to the latest version
  config          Show or write the YAML configuration
  config backup   List, restore, or delete backups
  extensions      List or remove unused extensions and stale VSIX caches

Run 'updatevscode COMMAND --help' for more information on a command.
```

## Examples

### Set the portable install path
```bash
updatevscode config --path /path/to/portable/vscode
```

### Install current release
```bash
updatevscode install
```

### Update
```bash
updatevscode update
```

An update inspects the binaries in `install_dir` and downloads that same OS build. A fresh `install` into an empty directory downloads the native build for the machine running the tool.

## Configuration

After a successful `install` or `update`, updatevscode writes YAML to:

- Linux/macOS: `~/.config/updatevscode/config.yaml` (or `$XDG_CONFIG_HOME/updatevscode/config.yaml`)
- Windows: `%AppData%\updatevscode\config.yaml`

```yaml
install_dir: /path/to/portable/vscode
backup_dir: /path/to/vscode-backups
```

There is no default install path. If `install_dir` is unset, commands that need it exit with an error.

`backup_dir` is optional. When it is unset, backups are written into the install directory.

The `data` directory is always kept. Backup `.zstd` files are kept as well.

### Backup commands
```bash
updatevscode config backup list
updatevscode config backup switch date-YYYY-MM-DD-HH-MM-SS.zstd
updatevscode config backup delete date-YYYY-MM-DD-HH-MM-SS.zstd
```

### Unused extensions
```bash
updatevscode extensions list
updatevscode extensions nuke --all
updatevscode extensions nuke publisher.extension-1.2.3
```

`extensions list` reports leftover folders in `data/extensions` and stale files in `data/user-data/CachedExtensionVSIXs`. Installed extensions and the current cached VSIX for those extensions are left alone.


## Update flow

1. Download the latest archive for the existing install OS/architecture, or the host OS for a new install, and verify SHA256
2. Write `date-YYYY-MM-DD-HH-MM-SS.zstd` containing every file in the current install
3. Remove every file and directory except `data` and existing backups
4. Unpack the new VS Code tree into the install directory without overwriting `data`
5. Print how many backups remain

## Dependancies & Documentation
[![Go Mod](https://img.shields.io/github/go-mod/go-version/earentir/updatevscode)]()

[![Go Reference](https://pkg.go.dev/badge/github.com/earentir/updatevscode.svg)](https://pkg.go.dev/github.com/earentir/updatevscode)

## Contributing

Contributions are always welcome!
All contributions are required to follow the https://google.github.io/styleguide/go/

All code contributed must include its tests in (_test) and have a minimum of 80% coverage

## License

I will always follow the Linux Kernel License as primary, if you require any other OPEN license please let me know and I will try to accomodate it.

[![License](https://img.shields.io/github/license/earentir/gitearelease)](https://opensource.org/license/gpl-2-0)
