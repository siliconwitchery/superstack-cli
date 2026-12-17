# Superstack CLI

`superstack` is the command line interface to Superstack: log in, create
fleets, manage devices, read their logs, and control who can reach them. It is
a single static binary for managing Superstack from a terminal.

## Install

- **macOS**, with [Homebrew](https://brew.sh):

    ```sh
    brew install --cask siliconwitchery/tap/superstack   # install
    brew upgrade --cask superstack                       # update
    ```

- **Windows**, with [Scoop](https://scoop.sh) and git:

    ```sh
    scoop bucket add siliconwitchery https://github.com/siliconwitchery/scoop-bucket
    scoop install superstack                             # install
    scoop update superstack                              # update
    ```

- **Arch Linux**, from the AUR:

    ```sh
    yay -S superstack-bin                                # install and update
    ```

- **NixOS**, with [Nix](https://nixos.org) `nix-command` and `flakes` enabled:

    ```sh
    nix profile install github:siliconwitchery/superstack-cli#superstack   # install
    nix profile upgrade superstack                                         # update
    ```

- **Any platform.** Download an archive from the
  [releases page](https://github.com/siliconwitchery/superstack-cli/releases),
  unpack it, and move `superstack` onto your `PATH`. Repeat to update.

Each archive's release also carries its SBOM, `<archive>.sbom.json`.

## Local development

1. Clone the repository:

    ```sh
    git clone https://github.com/siliconwitchery/superstack-cli.git ~/projects/superstack-cli
    cd ~/projects/superstack-cli
    ```

1. Install the toolchain:

    - **Any platform:** [Go](https://go.dev) 1.25 or newer.
    - **Nix:** `nix develop` from inside the clone, or `direnv allow` once with
      [direnv](https://direnv.net) hooked into your shell.

1. Build and run:

    ```sh
    CGO_ENABLED=0 go build -o superstack .
    ./superstack
    ```

1. Run the tests while you work. Go caches per package, so a change to one
   part leaves every other part cached:

    ```sh
    CGO_ENABLED=0 go test ./...
    ```

1. Run every check before opening a pull request:

    ```sh
    gofmt -l .
    go mod tidy
    git status --porcelain -- go.mod go.sum
    CGO_ENABLED=0 go vet ./...
    CGO_ENABLED=0 go test ./...
    ```
