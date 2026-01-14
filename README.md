# Lens CLI

Lens is a CLI tool for capturing screenshots on Wayland compositors.

## Documentation

- **[Project Overview & Requirements](docs/project-overview-pdr.md)** - Project purpose, features, technical requirements, and PDR
- **[System Architecture](docs/system-architecture.md)** - Architecture layers, component interactions, and data flow
- **[Codebase Summary](docs/codebase-summary.md)** - Directory structure, file organization, and key entry points
- **[Code Standards](docs/code-standards.md)** - Architecture patterns, naming conventions, and best practices

## Features

- **Screenshot capture**

  - Full screen or interactive area selection
  - Optional annotation using an external tool
  - Copy image directly to clipboard with proper MIME types
  - Configurable output directory, filename pattern, and image format (e.g. png, jpeg)

- **S3-compatible storage integration**

  - Optional upload for screenshots (auto-upload configurable)
  - Support for S3-compatible backends (custom endpoint, region, path-style)
  - Public URL generation using a configurable base URL
  - Presigned URL generation with configurable expiry if no direct public URL is available

- **Desktop notifications**

  - Notify when a screenshot is captured
  - Show file path and open/open-folder actions
  - Optional URL copy action when an upload URL is available

- **Configuration system**
  - YAML config loaded from `~/.config/lens` or current directory
  - Environment variable support via `LENS_*` variables
  - Centralized options for output paths, naming patterns, and storage

## Commands and Flags

- **Global**

  - `lens`
    - **Persistent flags**
      - `-c, --config string`: config file path
      - `-o, --output string`: output directory (overrides config `output.directory`)

- **Screenshot**

  - `lens screenshot` (aliases: `ss`, `snap`)
    - **Flags**
      - `-a, --area`: select area interactively
      - `-e, --annotate`: open annotation tool after capture
      - `-C, --clipboard`: copy screenshot to clipboard
      - `-u, --upload`: upload screenshot to configured storage
      - `--no-upload`: disable upload (overrides `auto_upload` in config)
      - `-f, --format string`: image format (default `png`, supports e.g. `jpeg`)
      - `--notify`: show desktop notification (default `true`)
      - `--no-notify`: disable notification

- **Version**
  - `lens version`
    - Prints version and commit hash in the form `lens <version> (<commit>)`
