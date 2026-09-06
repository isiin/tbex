# SPEC
This document details the precise behavior, flags, and file transformation policies of `tbex`.

---
# Command Details

## tbex app BIN_NAME [flags]
Exports desktop and icon files of a GUI application from within a Toolbx container to the host. Executes `update-desktop-database` upon success.

#### BIN_NAME
The name of the target executable binary to export.  
e.g., `firefox`, `brave-browser`

#### flags
- `-e, --exclude <string>`: Exclude specific desktop file names. (e.g., `tbex app brave-browser -e com.brave`)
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
- **Destination**: `$XDG_DATA_HOME/tbex/CONTAINER_NAME/icons`
- **Structure**:
  - Icons from `icons/hicolor` are placed into `icons/hicolor` preserving the original subdirectory tree structure.
  - Icons from `pixmaps` are placed directly into `icons/` (as unthemed fallback icons).
- **Absolute Path Icons**: Icons specified with an absolute path are renamed to `[SHA256Sum of the path]-[original icon name]` and placed directly into `icons/`.

## tbex bin BIN_PATH [flags]
Creates a wrapper script for a command inside a Toolbx container under the host's `$HOME/.local/bin`. 

#### BIN_PATH
The absolute path of the target executable binary inside the container to export.  
e.g., `/usr/bin/nvim`

#### flags
- `--export-path <string>`: The host path where the binary wrapper should be exported.
- `--extra-flags <string>`: Extra flags to add to the executed command.
- `--sudo`: Specify if the exported command should be run with `sudo`.

#### Wrapper Script Generation Policy
- **When run on the host**: Wrapped and executed via `toolbox run`.
- **When run inside another Toolbx container**: Wrapped and executed via `flatpak-spawn --host toolbox run`.
- **When run inside its own Toolbx container**: Executed directly via `BIN_PATH` without wrappers.

## tbex unexport BIN_NAME|BIN_PATH
Removes the files exported to the host, following manifest. Executes `update-desktop-database` upon success.

#### BIN_NAME|BIN_PATH
The exact name or path specified at the time of export.

## tbex list [flags]
Lists all items currently exported to the host from the current container, following manifest.

#### flags
- `-l, --long`: use a long listing format.

## tbex host list
A management command executed on the host. Lists exported items across all containers, following manifest.

#### flags
- `-l, --long`: use a long listing format.

## tbex host clean CONTAINER_NAME [flags]
A management command executed on the host. Removes all exported files associated with the specified container, following manifest. Executes `update-desktop-database` upon success.

#### CONTAINER_NAME
The name of the target container.

#### flags
- `-y, --yes`: Automatically answer yes to all confirmation prompts.

---
# Manifest
tbex manages a simple database mapping the toolbox containers to the exported applications, located at $XDG_DATA_HOME/tbex/manifest.json.  
e.g.
```json
{
  "toolboxes": {
    "fedora-toolbox-44": {
      "code": {
        "type": "app",
        "files": [
          "/home/user/.local/share/tbex/fedora-toolbox-44/applications/code-url-handler.desktop",
          "/home/user/.local/share/tbex/fedora-toolbox-44/applications/code.desktop",
          "/home/user/.local/share/tbex/fedora-toolbox-44/pixmaps/vscode.png"
        ]
      },
      "/usr/bin/nvim": {
        "type": "bin",
        "files": [
          "/home/user/.local/bin/nvim"
        ]
      }
    }
  }
}
```
---
# Verification

Confirmed to work seamlessly in the following environments:

- Fedora Silverblue (GNOME)
- Fedora Kinoite (Plasma)
- Fedora Sway Atomic (Sway)
