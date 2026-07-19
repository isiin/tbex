# tbex

A small utility that brings `distrobox-export`-like capabilities to Toolbx.
This is a Proof of Concept (PoC) born from the ideas to realize [issue1018](https://github.com/containers/toolbox/issues/1018). While deeply respecting `distrobox-export`, this tool prioritizes architectural stability and simplicity, incorporating my own improvements.

- Implemented as an independent, small binary rather than a Toolbx subcommand.
- Runs inside the container, identical to how `distrobox-export` operates.
- Creates a clean, isolated export directory per Toolbx container to store exported desktop files and icons.
- Adheres to the XDG Base Directory Specification within the export directory, keeping original desktop files and icons as unmodified as possible.
- Designed to be used by adding the export directory to `$XDG_DATA_DIRS` manually (e.g., via `.bashrc`). Managing `$XDG_DATA_DIRS` is a chaotic territory in Linux where various tools fight over priority; attempting to automate this would overcomplicate the tool's design, so it is purposely left out of scope.

## Installation
1. Go to the [Releases](https://github.com/isiin/tbex/releases) page and download.

2. Place the downloaded binary in a directory within your `$PATH` under `$HOME`    
(e.g., `$HOME/.local/bin/tbex`).
3. Add executable permission to the binary:
   ```shell
   chmod +x $HOME/.local/bin/tbex
   ```

### Building from source
1. Clone this repository.
2. and build:
    ```shell
    make
    ```
3. Then install:
    ```shell
    make install
    ```

## Usage
Execute these commands inside your Toolbx container:
```shell
# Export a GUI application (e.g., VSCode)
tbex app code

# Export a CLI tool as a host wrapper script (e.g., Neovim)
tbex bin /usr/bin/nvim

# List all exported items from the current container
tbex list

# Remove an exported application or wrapper script
tbex unexport code
tbex unexport /usr/bin/nvim
```

Execute these commands on the host:
```shell
# List all exported items accross all containers
tbex host list

# Remove all exported files of the specified container
tbex host clean fedora-toolbox-44
```

### Enabling Exported .desktop Files
Add the export destination directories to $XDG_DATA_DIRS in your .bashrc (or equivalent), then log out and log back in.

e.g.
```shell
TBEX_DATA_DIRS=$HOME/.local/share/tbex/fedora-toolbox-44
if ! [[ "$XDG_DATA_DIRS" =~ "$TBEX_DATA_DIRS" ]]
then
  export XDG_DATA_DIRS="$TBEX_DATA_DIRS:$XDG_DATA_DIRS"
fi
unset TBEX_DATA_DIRS
```
### Shell Completion

Shell completion is powered by Cobra. To enable it, run the help command for your shell and follow the instructions:
```shell
tbex completion --help
```

## For more details
For details, inner behaviors, and file export policies, please refer to the specification document:  
[SPEC.md](./SPEC.md)
