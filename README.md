# Lens CLI

Lens is a CLI tool for capturing screenshots and screen recordings on Wayland compositors.

## Features

- **Screenshot capture**

  - Full screen or interactive area selection
  - Optional annotation using an external tool
  - Copy image directly to clipboard with proper MIME types
  - Configurable output directory, filename pattern, and image format (e.g. png, jpeg)

- **Screen recording**

  - Start/stop/toggle recording from the CLI
  - Optional audio capture
  - Support for multiple video formats and codecs (e.g. mp4, mkv, webm; h264, hevc, vp9)
  - Recording state persisted via a lock file so status survives process restarts

- **S3-compatible storage integration**

  - Optional upload for screenshots (auto-upload configurable)
  - Support for S3-compatible backends (custom endpoint, region, path-style)
  - Public URL generation using a configurable base URL
  - Presigned URL generation with configurable expiry if no direct public URL is available

- **Desktop notifications**

  - Notify when a screenshot is captured or a recording is saved
  - Show file path, duration (for recordings), and open/open-folder actions
  - Optional URL copy action when an upload URL is available

- **Configuration system**
  - YAML config loaded from `~/.config/lens` or current directory
  - Environment variable support via `LENS_*` variables
  - Centralized options for output paths, naming patterns, recording defaults, and storage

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

- **Recording**

  - `lens record` (alias: `rec`) – toggle: start if not recording, stop if recording
  - `lens record start` – explicitly start recording
  - `lens record stop` – explicitly stop recording
  - `lens record status` – show current recording status
    - **Flags for `record` and `record start`**
      - `-a, --area`: select area interactively
      - `-A, --audio`: include audio
      - `-f, --format string`: video format (e.g. `mp4`, `mkv`, `webm`)
      - `--codec string`: video codec (e.g. `h264`, `hevc`, `vp9`)
      - `--no-notify`: disable notification
    - **Flags for `record stop`**
      - `-u, --upload`: upload recording to storage (currently not implemented; prints warning)
      - `--no-notify`: disable notification

- **Version**
  - `lens version`
    - Prints version and commit hash in the form `lens <version> (<commit>)`
