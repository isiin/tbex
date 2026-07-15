# tbex

A small utility that brings `distrobox-export`-like functionality to Toolbx.  
This is a Proof of Concept (PoC) born from the ideas to realize [issue1018](https://github.com/containers/toolbox/issues/1018). While deeply respecting `distrobox-export`, this tool prioritizes architectural stability and simplicity, incorporating my own improvements.

- Implemented as an independent, small binary rather than a Toolbx subcommand.
- Runs inside the container, identical to how `distrobox-export` operates.
- Creates a clean, isolated export directory per Toolbx container to store exported desktop files and icons.
- Adheres to the XDG Base Directory Specification within the export directory, keeping original desktop files and icons as unmodified as possible.
- Designed to be used by adding the export directory to `$XDG_DATA_DIRS` manually (e.g., via `.bashrc`). Managing `$XDG_DATA_DIRS` is a chaotic territory in Linux where various tools fight over priority; attempting to automate this would overcomplicate the tool's design, so it is purposely left out of scope.

## Commands
### tbex export app BIN_NAME [flags]
Exports desktop and icon files of a GUI application from within a Toolbx container to the host.

#### BIN_NAME
The name of the target binary to export.  
e.g., `firefox`, `brave-browser`

#### flags
- `-e, --exclude <string>`: Exclude specific desktop file names. (e.g., `tbex export app brave-browser --exclude com.brave`)
- `--export-label <string>`: Label to add to the exported application name. Use "none" to disable. Defaults to `(on $container_name)`.
- `--extra-flags <string>`: Extra flags to add to the `Exec` command.

#### Desktop File Export Policy
- **Search Range**: `/usr/local/share/applications` and `/usr/share/applications`, prioritized in that order.
- **Targets**: All desktop files where `BIN_NAME` is contained within the `Exec` key value.
- **Destination**: `$XDG_DATA_HOME/tbex/CONTAINER_NAME/applications`
- **Filename**: Remains completely unchanged from the original.
- **Exec Key**: Modified to be wrapped with the `toolbox run` command.
- **Icon Key**: If it is an absolute path, it is changed to `[SHA256Sum of the path]-[original icon name (excluding extension)]`. Otherwise, it remains unchanged.
- **Name Key**: The localized `Name` key is appended with the label. Language-specific variants like `Name[*]` are left unmodified.
- **Keys Removed**: `TryExec` and `DBusActivatable` are stripped out.

#### Icon File Export Policy
- **Search Range**: `icons/hicolor` and `pixmaps` directories inside the `share` directory that contains the source desktop file.
- **Targets**: All files that start with the value of the target desktop file's `Icon` key.
- **Destination**: `$XDG_DATA_HOME/tbex/CONTAINER_NAME/icons` and `pixmaps`
- **Structure**: Placed into `icons` and `pixmaps` while preserving the original subdirectory tree structure.
- **Absolute Path Icons**: Icons specified with an absolute path are renamed to `[SHA256Sum of the path]-[original icon name]` and placed directly into `pixmaps`.

### tbex export bin BIN_PATH [flags]
Creates a wrapper script for a command inside a Toolbx container under the host's `$HOME/.local/bin`. 

#### BIN_PATH
The absolute path of the target binary inside the container to export.  
e.g., `/usr/bin/nvim`

#### flags
- `--export-path <string>`: The host path where the binary wrapper should be exported.
- `--extra-flags <string>`: Extra flags to add to the executed command.
- `--sudo`: Specify if the exported command should be run with `sudo`.

#### Wrapper Script Generation Policy
- **When run on the host**: Wrapped and executed via `toolbox run`.
- **When run inside another Toolbx container**: Wrapped and executed via `flatpak-spawn --host toolbox run`.
- **When run inside its own Toolbx container**: Executed directly via `BIN_PATH` without wrappers.

### tbex unexport BIN_NAME|BIN_PATH
Removes the files exported to the host.

#### BIN_NAME|BIN_PATH
The exact name or path specified at the time of export.

### tbex list [flags]
Lists all items currently exported to the host from the current container.

#### flags
- `-l, --long`: use a long listing format.

### tbex host list
A management command executed on the host. Lists exported items across all containers.

#### flags
- `-l, --long`: use a long listing format.

### tbex host clean CONTAINER_NAME [flags]
A management command executed on the host. Removes all exported files associated with the specified container.

#### CONTAINER_NAME
The name of the target container.

#### flags
- `-y, --yes`: Automatically answer yes to all confirmation prompts.

## Build
```shell
go build ./cmd/tbex
```
or 
```shell
make
```

## Usage

### Install
Place the binary in a directory within your `$PATH` under `$HOME` (e.g., `$HOME/.local/bin`).   
or
```shell
make install
```

### Enabling Exported .desktop Files

Add the export destination directories to $XDG_DATA_DIRS in your .bashrc (or equivalent), then log out and log back in.

e.g.
```shell
TBEX_DATA_DIRS=$HOME/.local/share/tbex/CONTAINER1:$HOME/.local/share/tbex/CONTAINER2
if ! [[ "$XDG_DATA_DIRS" =~ "$TBEX_DATA_DIRS" ]]
then
  export XDG_DATA_DIRS="$TBEX_DATA_DIRS:$XDG_DATA_DIRS"
fi
unset TBEX_DATA_DIRS
```

## Verification

Confirmed to work seamlessly in the following environments:

- Fedora Silverblue (GNOME)
- Fedora Kinoite (Plasma)
- Fedora Sway Atomic (Sway)
