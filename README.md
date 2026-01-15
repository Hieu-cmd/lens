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
  - Optional annotation using an external tool (satty)
  - Copy image directly to clipboard with proper MIME types
  - Configurable output directory, filename pattern, and image format (png, jpeg)

- **S3-compatible storage integration**

  - Optional upload for screenshots (auto-upload configurable)
  - Support for AWS S3 and Cloudflare R2
  - Public URL generation using a configurable base URL
  - Presigned URL generation with configurable expiry if no direct public URL is available

- **Desktop notifications**

  - Notify when a screenshot is captured
  - Show file path and open/open-folder actions
  - Optional URL copy action when an upload URL is available

- **Configuration system**
  - YAML config loaded from `~/.config/lens/config.yaml`
  - Environment variable support via `LENS_*` variables
  - Centralized options for output paths, naming patterns, and storage

## Commands

### Global Flags

```
-c, --config string   Config file path
-o, --output string   Output directory (overrides config)
```

### Screenshot

```bash
lens screenshot [flags]
lens ss [flags]        # alias
lens snap [flags]      # alias
```

**Flags:**

| Flag              | Description                                     |
| ----------------- | ----------------------------------------------- |
| `-a, --area`      | Select area interactively                       |
| `-e, --annotate`  | Open annotation tool (satty) after capture      |
| `-C, --clipboard` | Copy screenshot to clipboard                    |
| `-u, --upload`    | Upload screenshot to configured storage         |
| `--no-upload`     | Disable upload (overrides `auto_upload` config) |
| `-f, --format`    | Image format: `png`, `jpeg` (default: `png`)    |
| `--no-notify`     | Disable desktop notification                    |

### Config

```bash
lens config init [flags]   # Create config file with example configuration
lens config show           # Display current configuration
```

**Flags for `config init`:**

| Flag          | Description                                              |
| ------------- | -------------------------------------------------------- |
| `-p, --path`  | Config file path (default: `~/.config/lens/config.yaml`) |
| `-f, --force` | Overwrite existing config file                           |

### Version

```bash
lens version   # Print version and commit hash
```

## Configuration

Config file location: `~/.config/lens/config.yaml`

```yaml
# Lens CLI Configuration
# https://github.com/Hieu-cmd/lens

# Output settings for captured screenshots
output:
  # Directory to save files (default: ~/Pictures/Lens)
  directory: ~/Pictures/Lens

  # Filename pattern with tokens:
  # %y=year, %mo=month, %d=day, %h=hour, %mi=minute, %s=second
  pattern: "%y-%mo/Lens_%y-%mo-%d_%h-%mi-%s"

  # Default image format: png, jpeg
  format: png

# Capture settings
capture:
  # Screenshot capture tool: grim
  provider: grim

  # Auto-upload screenshots to storage (requires storage.enabled: true)
  auto_upload: false

# Cloud storage (S3-compatible)
storage:
  # Enable storage integration
  enabled: false

  # Active provider: s3 | r2
  selected: s3

  # Key pattern for uploaded files (same tokens as output.pattern)
  key_pattern: "Lens/%y-%mo/Lens_%y-%mo-%d_%h-%mi-%s"

  # Provider-specific configuration
  provider:
    # AWS S3
    s3:
      region: us-east-1
      bucket: ""
      access_key_id: "" # or use LENS_STORAGE_PROVIDER_S3_ACCESS_KEY_ID
      secret_access_key: "" # or use LENS_STORAGE_PROVIDER_S3_SECRET_ACCESS_KEY
      # Optional: custom public URL base (auto-generated if empty)
      # public_url_base: https://my-bucket.s3.us-east-1.amazonaws.com

    # Cloudflare R2
    r2:
      account_id: ""
      bucket: ""
      access_key_id: "" # or use LENS_STORAGE_PROVIDER_R2_ACCESS_KEY_ID
      secret_access_key: "" # or use LENS_STORAGE_PROVIDER_R2_SECRET_ACCESS_KEY
      # R2 public bucket URL
      # public_url_base: https://pub-xxx.r2.dev

# Desktop notifications
notification:
  # Enable notifications after capture
  enabled: true

  # Show image preview in notification
  show_preview: true

  # Show action buttons (Open, Open Folder, Copy URL)
  actions: true
```

### Environment Variables

Credentials can be set via environment variables:

```bash
# AWS S3
export LENS_STORAGE_PROVIDER_S3_ACCESS_KEY_ID="your-access-key"
export LENS_STORAGE_PROVIDER_S3_SECRET_ACCESS_KEY="your-secret-key"

# Cloudflare R2
export LENS_STORAGE_PROVIDER_R2_ACCESS_KEY_ID="your-access-key"
export LENS_STORAGE_PROVIDER_R2_SECRET_ACCESS_KEY="your-secret-key"
```

## Installation

### Using Nix Flakes

```bash
nix profile install github:Hieu-cmd/lens
```

### Build from source

```bash
go build -o lens ./cmd/lens
```

## Dependencies

- [grim](https://sr.ht/~emersion/grim/) - Screenshot capture
- [slurp](https://github.com/emersion/slurp) - Area selection
- [satty](https://github.com/gabm/satty) - Annotation (optional)
- [wl-clipboard](https://github.com/bugaevc/wl-clipboard) - Clipboard support

## Quick Start

```bash
# Initialize config
lens config init

# Take a fullscreen screenshot
lens ss

# Take a screenshot of selected area
lens ss -a

# Take and annotate
lens ss -a -e

# Take and upload to S3
lens ss -u

# Copy to clipboard
lens ss -C
```
